package paymentmanager

import (
	"context"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	//"foundation/redisutil/notifysettingscache"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"strings"
	"time"
)

// BalanceChangeList implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (Server) BalanceChangeList(_ context.Context, req *pb.LogicAdminBalanceChangeListReq) (*pb.AdminBalanceChangeListResp, error) {
	resp := &pb.AdminBalanceChangeListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminBalanceChangeListResp_BalanceChange, 0),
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
			EXTRACT(EPOCH FROM lbc.created_at)::bigint AS at,
			GREATEST(EXTRACT(EPOCH FROM lbc.reviewed_at)::bigint, 0) AS reviewed_at`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dma ON dma.id = lbc.member_id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS daa ON daa.id = lbc.admin_id", general.AdminMemberAuth{}.TableName()))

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
			return &pb.AdminBalanceChangeListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lbc.created_at >= ? AND lbc.created_at <= ?", start, end)
	}

	if req.Req.GetStatus() != pb.BalanceChangeStatus_BALANCE_CHANGE_STATUS_ZERO {
		query.Where("lbc.status = ?", req.Req.GetStatus())
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if req.Req.GetPage() != 0 || req.Req.GetPageSize() != 0 {
		query.Limit(int(req.Req.GetPageSize())).Offset(int(req.Req.GetPage()))
	}

	if err := query.
		Order("lbc.id").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// BalanceChangeCreate implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (Server) BalanceChangeCreate(_ context.Context, req *pb.LogicAdminBalanceChangeCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Account", "Amount", "Reason")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	var member general.PlatformMemberAuth
	err := checkMemberExist(&member, req.Req.Account)
	if err != nil {
		if strings.Contains(err.Error(), "Can't found account") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_AUTH_ACCOUNT_NOT_FOUND,
					ErrorMessage: err.Error(),
				},
			}, nil
		}
		return nil, err
	}

	amount, err := decimal.NewFromString(req.Req.Amount)
	if err != nil {
		return nil, err
	}

	balanceChange := general.BalanceChangeLog{
		MemberId: general.MemberId(member.ID),
		AdminId:  general.AdminId(req.AdminBasic.AdminId),
		Amount:   amount,
		Reason:   req.Req.Reason,
		Status:   pb.BalanceChangeStatus_BALANCE_CHANGE_REVIEW,
		Currency: general.CurrencyBullet,
	}
	if err = dbutil.DB.Create(&balanceChange).Error; err != nil {
		return nil, err
	}

	// 手動審核，發通知給有審核權限的後台人員
	//if err := notifysettingscache.SetNotify(pb.AdminPermission_PERMISSION_PAYMENT_BALANCE_CHANGE_REVIEW); err != nil {
	//	return nil, err
	//}

	return &pb.Empty{}, nil
}

// BalanceChangeUpdate implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (Server) BalanceChangeUpdate(_ context.Context, req *pb.LogicAdminBalanceChangeUpdateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Account", "Amount", "Reason", "Id")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 確認帳變狀態是審核中才能編輯或取消
	var balanceChange general.BalanceChangeLog
	err := getCanUpdateOrCancelBalanceChange(req.Req.Id, &balanceChange)
	if err != nil {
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

	// 確認account是否存在
	var member general.PlatformMemberAuth
	err = checkMemberExist(&member, req.Req.Account)
	if err != nil {
		if strings.Contains(err.Error(), "Can't found account") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_AUTH_ACCOUNT_NOT_FOUND,
					ErrorMessage: err.Error(),
				},
			}, nil
		}
		return nil, err
	}

	amount, err := decimal.NewFromString(req.Req.Amount)
	if err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(balanceChange).
		Updates(general.BalanceChangeLog{
			MemberId: general.MemberId(member.ID),
			AdminId:  general.AdminId(req.AdminBasic.AdminId),
			Amount:   amount,
			Reason:   req.Req.Reason,
			Status:   pb.BalanceChangeStatus_BALANCE_CHANGE_REVIEW,
		}).Error; err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}

// BalanceChangeCancel implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (Server) BalanceChangeCancel(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	if req.Req.Id == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing id value: %v", req.Req),
			},
		}, nil
	}

	var balanceChange general.BalanceChangeLog
	err := getCanUpdateOrCancelBalanceChange(int32(req.Req.Id), &balanceChange)
	if err != nil {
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

	if err := dbutil.DB.
		Model(balanceChange).
		Update("status", pb.BalanceChangeStatus_BALANCE_CHANGE_CANCELED).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// getCanUpdateOrCancelBalanceChange 取得對應ID和帳變狀態是審核中的帳變紀錄，才能編輯或取消
func getCanUpdateOrCancelBalanceChange(id int32, balanceChange *general.BalanceChangeLog) error {
	if err := dbutil.DB.
		Where("id = ? AND status = ?", id, pb.BalanceChangeStatus_BALANCE_CHANGE_REVIEW).
		First(balanceChange).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("balance change id: %d status error or id not found", id)
		}
		return err
	}
	return nil
}

// checkMemberExist 確認account、steam_id、number是否存在
func checkMemberExist(member *general.PlatformMemberAuth, account string) error {
	if err := dbutil.DB.Model(member).
		Where("account = ? OR steam_id = ? OR number = ?", account, account, account).
		First(member).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("can't found account: %s", account)
		}
		return err
	}
	return nil
}
