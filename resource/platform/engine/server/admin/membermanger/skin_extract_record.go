package membermanger

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"strconv"
	"time"
)

// SkinExtractRecord implements platform_proto.LogicAdminMemberServer.
func (Server) SkinExtractRecord(_ context.Context, req *pb.LogicAdminSkinExtractRecordReq) (*pb.AdminSkinExtractRecordResp, error) {
	resp := &pb.AdminSkinExtractRecordResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminSkinExtractRecordResp_SkinExtractRecord, 0),
	}

	query := dbutil.DB.Table(general.SkinExtractLog{}.TableName() + " lse").
		Select(`lse.id,
			lse.order_id,
			lse.status,
			mda.account,
			mda.steam_id,
			bbs.name as skin_name,
			bbs.number as skin_number,
			sec.id as channel_id,
			sec.name as channel_name,
			EXTRACT(EPOCH FROM lse.created_at)::bigint AS at,
			GREATEST(EXTRACT(EPOCH FROM lse.finished_at)::bigint, 0) AS finished_at`).
		Joins(fmt.Sprintf("LEFT JOIN %s as mda ON lse.member_id = mda.id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s as bbs ON lse.skin_id = bbs.id", general.BlindBoxSkin{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS sec ON sec.id = lse.channel_id", general.SkinExtractChannel{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		keyword := "%" + req.Req.GetSearchKeyword() + "%"
		if k, err := strconv.Atoi(req.Req.GetSearchKeyword()); err == nil {
			query.Where(
				"lse.order_id = ? OR mda.account LIKE ? OR mda.steam_id LIKE ? OR mda.number LIKE ? OR bbs.name LIKE ?",
				k, keyword, keyword, keyword, keyword)
		} else {
			query.Where(
				"mda.account LIKE ? OR mda.steam_id LIKE ? OR mda.number LIKE ? OR bbs.name LIKE ?",
				keyword, keyword, keyword, keyword)
		}
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminSkinExtractRecordResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}

		switch req.Req.GetType() {
		case pb.QueryTimeType_QUERY_TIME_TYPE_APPLICATION:
			query.Where("lse.created_at >= ? AND lse.created_at <= ?", start, end)
		case pb.QueryTimeType_QUERY_TIME_TYPE_FINISH:
			query.Where("lse.finished_at >= ? AND lse.finished_at <= ?", start, end)
		default:
			query.Where("lse.created_at >= ? AND lse.created_at <= ? AND lse.finished_at >= ? AND lse.finished_at <= ?",
				start, end, start, end)
		}
	}

	if req.Req.GetUseFrontStatus() {
		if req.Req.Status == pb.ExtractReviewStatus_REVIEW_STATUS_COMPLETED {
			query.Where("lse.status = ?", pb.ExtractReviewStatus_REVIEW_STATUS_COMPLETED)
		} else {
			// 不是已完成的狀態就是提取中
			query.Where("lse.status IN (1,2,3,4,6,7)")
		}
	} else {
		if req.Req.Status != pb.ExtractReviewStatus_REVIEW_STATUS_ZERO {
			query.Where("lse.status = ?", req.Req.Status)
		}
	}

	if req.Req.GetChannelId() != 0 {
		query.Where("lse.channel_id = ?", req.Req.GetChannelId())
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if req.Req.GetPage() != 0 || req.Req.GetPageSize() != 0 {
		query.Limit(int(req.Req.GetPageSize())).Offset(int(req.Req.GetPage()))
	}

	if err := query.
		Order("lse.id DESC").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
