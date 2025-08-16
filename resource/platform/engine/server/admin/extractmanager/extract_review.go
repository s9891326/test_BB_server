package extractmanager

import (
	"context"
	"engine/server/controller/skin_extract"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/logicatch"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"time"
)

var ServerIns pb.LogicAdminExtractManagementServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminExtractManagementServer
}

// ExtractReviewList implements platform_proto.LogicAdminExtractManagementServer.
func (Server) ExtractReviewList(_ context.Context, req *pb.LogicAdminExtractReviewListReq) (*pb.AdminExtractReviewListResp, error) {
	resp := &pb.AdminExtractReviewListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminExtractReviewListResp_ExtractReview, 0),
	}

	query := dbutil.DB.Table(general.SkinExtractLog{}.TableName() + " lse").
		Select(
			`lse.id,
			lse.applicant,
			lse.status,
			CASE WHEN lse.purchase_price = 0 THEN '' ELSE lse.purchase_price::text END AS purchase_price,
			dma.account as user_account,
			dma.steam_id,
			bbs.name as skin_name,
			bbs.price as price,
			sec.name as channel_name,
			daa.account as reviewer,
			EXTRACT(EPOCH FROM lse.created_at)::bigint AS at,
			GREATEST(EXTRACT(EPOCH FROM lse.reviewed_at)::bigint, 0) AS reviewed_at`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dma ON dma.id = lse.member_id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS bbs ON bbs.id = lse.skin_id", general.BlindBoxSkin{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS sec ON sec.id = lse.channel_id", general.SkinExtractChannel{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS daa ON daa.id = lse.review_id", general.AdminMemberAuth{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		key := "%" + req.Req.GetSearchKeyword() + "%"
		query.Where("dma.account LIKE ? OR dma.steam_id LIKE ?", key, key)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminExtractReviewListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lse.created_at >= ? AND lse.created_at <= ?", start, end)
	}

	if req.Req.Status != pb.ExtractReviewStatus_REVIEW_STATUS_ZERO {
		query.Where("lse.status = ?", req.Req.Status)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("lse.id DESC").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	resp.IsAutoReview = logicatch.GetExtractAutoPassReview()
	return resp, nil
}

// ExtractReviewAction implements platform_proto.LogicAdminExtractManagementServer.
func (Server) ExtractReviewAction(_ context.Context, req *pb.LogicAdminExtractReviewActionReq) (*pb.Empty, error) {
	resp := &pb.Empty{
		Data: &pb.Response{},
	}

	missing := foundation.CheckMissingFields(req.Req, "ActionType", "Id")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	var skinExtractLog general.SkinExtractLog
	if err := dbutil.DB.First(&skinExtractLog, req.Req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_ID_NOT_EXIST
			resp.Data.ErrorMessage = fmt.Sprintf("Can't found SkinExtractLog id: %d", req.Req.Id)
			return resp, nil
		}
		return nil, err
	}

	if skinExtractLog.Status == pb.ExtractReviewStatus_REVIEW_STATUS_REJECTED {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("This skin extract log id: %d is already rejected", req.Req.Id),
			},
		}, nil
	} else if skinExtractLog.Status == pb.ExtractReviewStatus_REVIEW_STATUS_COMPLETED {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("This skin extract log id: %d is already reviewed", req.Req.Id),
			},
		}, nil
	}

	// 通過審核
	if req.Req.ActionType == pb.ActionType_ACTION_TYPE_ADD {
		member := general.PlatformMemberAuth{}
		if err := dbutil.DB.Model(member).
			Where("id = ?", skinExtractLog.MemberId).
			First(&member).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_ID_NOT_EXIST
				resp.Data.ErrorMessage = fmt.Sprintf("Can't found member_id: %d from PlatformMemberAuth", skinExtractLog.MemberId)
				return resp, nil
			}
			return nil, err
		}
		if member.SteamTranUrl == "" {
			resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_MISSING_STEAM_TRADE_URL
			resp.Data.ErrorMessage = "Member missing steam trade_url"
			return resp, nil
		}

		// 抓取該用戶庫存內的皮膚資訊
		var memberSkin skin_extract.MemberInventorySkin
		if err := dbutil.DB.Table(general.BlindBoxSkin{}.TableName()+" bbs").
			Select("bbs.*, pmis.*").
			Joins(fmt.Sprintf("LEFT JOIN %s AS pmis ON pmis.skin_id = bbs.id", general.PlatformMemberInventorySkin{}.TableName())).
			Where("pmis.skin_id = ? AND pmis.member_id = ?", skinExtractLog.SkinId, member.ID).
			First(&memberSkin).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_ID_NOT_EXIST
				resp.Data.ErrorMessage = fmt.Sprintf("Can't find this skin_id: %d", skinExtractLog.SkinId)
				return resp, nil
			}
			return nil, err
		}

		skinExtractReq := skin_extract.SkinExtractReq{
			Member:         member,
			MemberSkin:     memberSkin,
			SkinExtractLog: &skinExtractLog,
			ReviewId:       general.AdminId(req.AdminBasic.AdminId),
		}

		if err := skin_extract.SkinExtract(&skinExtractReq, resp); err != nil {
			foundation.Error("Extract review do extract skin err: %s", err.Error())
			return resp, nil
		}
	} else if req.Req.ActionType == pb.ActionType_ACTION_TYPE_CHANGE {
		// 轉人工
		skinExtractLog.Status = pb.ExtractReviewStatus_REVIEW_STATUS_MANUAL_REVIEW
	} else {
		// 拒絕審核
		skinExtractLog.ReviewId = general.AdminId(req.AdminBasic.AdminId)
		skinExtractLog.ReviewedAt = time.Now()
		skinExtractLog.Status = pb.ExtractReviewStatus_REVIEW_STATUS_REJECTED
	}

	if err := dbutil.DB.Model(skinExtractLog).Updates(&skinExtractLog).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// ExtractAutoPassReview implements platform_proto.LogicAdminExtractManagementServer.
func (Server) ExtractAutoPassReview(_ context.Context, req *pb.LogicAdminExtractAutoPassReviewReq) (*pb.Empty, error) {
	if err := logicatch.SetExtractAutoPassReview(req.Req.IsAutoReview); err != nil {
		return nil, err
	}
	return &pb.Empty{}, nil
}
