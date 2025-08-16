package paymentmanager

import (
	"context"
	"engine/server/controller"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/synchan/synctopic"
	pb "proto/platform/go"
	"strings"
	"time"

	"gorm.io/gorm"
)

var allStatus = []pb.BalanceChangeStatus{
	pb.BalanceChangeStatus_BALANCE_CHANGE_EXECUTED,
	pb.BalanceChangeStatus_BALANCE_CHANGE_REVIEW,
	pb.BalanceChangeStatus_BALANCE_CHANGE_REJECT,
}

// BalanceChangeReviewList implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (Server) BalanceChangeReviewList(_ context.Context, req *pb.LogicAdminBalanceChangeReviewListReq) (
	*pb.AdminBalanceChangeReviewListResp, error) {
	resp := &pb.AdminBalanceChangeReviewListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminBalanceChangeReviewListResp_BalanceChange, 0),
	}

	query := dbutil.DB.Table(general.BalanceChangeLog{}.TableName() + " lbc").
		Select(
			`lbc.id,
			dma.account,
			dma.steam_id,
			lbc.amount,
			lbc.reason,
			lbc.status,
			daa.account as applicant,
			daa2.account as reviewer,
			EXTRACT(EPOCH FROM lbc.created_at)::bigint AS at,
			GREATEST(EXTRACT(EPOCH FROM lbc.reviewed_at)::bigint, 0) AS reviewed_at`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dma ON dma.id = lbc.member_id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS daa ON daa.id = lbc.admin_id", general.AdminMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS daa2 ON daa2.id = lbc.review_id", general.AdminMemberAuth{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		key := "%" + req.Req.GetSearchKeyword() + "%"
		query.Where(
			"dma.account LIKE ? OR dma.steam_id LIKE ? OR dma.number LIKE ? OR lbc.reason LIKE ?",
			key, key, key, key)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminBalanceChangeReviewListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lbc.created_at >= ? AND lbc.created_at <= ?", start, end)
	}

	if req.Req.GetStatus() == pb.BalanceChangeStatus_BALANCE_CHANGE_STATUS_ZERO {
		query.Where("lbc.status IN (?)", allStatus)
	} else {
		query.Where("lbc.status = ?", req.Req.GetStatus())
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("lbc.id").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// BalanceChangeReviewAction implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (Server) BalanceChangeReviewAction(_ context.Context, req *pb.LogicAdminBalanceChangeReviewActionReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Id", "ActionType")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 取得可以審核的帳變紀錄
	var balanceChange general.BalanceChangeLog

	if err := getCanUpdateOrCancelBalanceChange(req.Req.Id, &balanceChange); err != nil {
		if strings.Contains(err.Error(), "Balance change id") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
					ErrorMessage: err.Error(),
				},
			}, nil
		}
		return nil, err
	}

	// 通過審核
	if req.Req.ActionType == pb.ActionType_ACTION_TYPE_ADD {
		if err := autoPassReview(balanceChange, general.AdminId(req.AdminBasic.AdminId)); err != nil {
			return nil, err
		}
	} else {
		// 拒絕審核
		if err := dbutil.DB.Model(balanceChange).Updates(general.BalanceChangeLog{
			ReviewedAt: time.Now(),
			ReviewId:   general.AdminId(req.AdminBasic.AdminId),
			Status:     pb.BalanceChangeStatus_BALANCE_CHANGE_REJECT,
		}).Error; err != nil {
			return nil, err
		}
	}

	return &pb.Empty{}, nil
}

func autoPassReview(balanceChange general.BalanceChangeLog, adminId general.AdminId) error {
	var (
		newBalance []general.PlatformMemberBalance
		err        error
	)
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if newBalance, err = controller.UpdateBalance(
			tx,
			[]general.MemberId{balanceChange.MemberId},
			balanceChange.Currency,
			balanceChange.Amount.String(),
		); err != nil {
			return err
		}

		if err := tx.Model(balanceChange).Updates(general.BalanceChangeLog{
			ReviewedAt: time.Now(),
			ReviewId:   adminId,
			Status:     pb.BalanceChangeStatus_BALANCE_CHANGE_EXECUTED,
		}).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}
	currencyWallet := map[string]string{}
	for _, newBalance := range newBalance {
		currencyWallet[newBalance.Currency] = newBalance.Balance.String()
	}

	synctopic.WsBalanceSync.ChanCachePush(
		context.Background(),
		synctopic.BalanceMessage{
			MemberId: balanceChange.MemberId,
			Balance: &pb.CurrencyWallet{
				CurrencyWallet: currencyWallet,
			},
		},
		0)

	return nil
}
