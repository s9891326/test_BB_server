package log

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"time"
)

// MemberLoginList implements platform_proto.LogicAdminLogsManagementServiceServer.
func (Server) MemberLoginList(_ context.Context, req *pb.LogicAdminMemberLoginListReq) (*pb.AdminMemberLoginListResp, error) {
	resp := &pb.AdminMemberLoginListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminMemberLoginListResp_LoginList, 0),
	}

	query := dbutil.DB.Table(general.MemberLoginLog{}.TableName() + " lml").
		Select(
			`lml.id,
			dma.account,
			dma.steam_id,
			dma.number,
			EXTRACT(EPOCH FROM lml.created_at)::bigint AS at,
			lml.ip`).
		Joins(fmt.Sprintf("LEFT JOIN %s as dma ON dma.id = lml.member_id", general.PlatformMemberAuth{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		query = query.Where(`dma.account = ? OR dma.steam_id = ? OR dma.number = ? OR lml.ip = ?`,
			req.Req.GetSearchKeyword(), req.Req.GetSearchKeyword(), req.Req.GetSearchKeyword(), req.Req.GetSearchKeyword(),
		)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminMemberLoginListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lml.created_at >= ? AND lml.created_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Order("lml.id").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
