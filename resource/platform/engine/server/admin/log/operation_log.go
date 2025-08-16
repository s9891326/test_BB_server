package log

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"strings"
	"time"
)

var ServerIns pb.LogicAdminLogsManagementServiceServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminLogsManagementServiceServer
}

// OperationLogList implements platform_proto.LogicAdminLogsManagementServiceServer.
func (Server) OperationLogList(_ context.Context, req *pb.LogicAdminOperationLogListReq) (*pb.AdminOperationLogListResp, error) {
	resp := &pb.AdminOperationLogListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminOperationLogListResp_OperationLog, 0),
	}

	query := dbutil.DB.Table(general.AdminOperationLog{}.TableName() + " lao").
		Select(
			`DISTINCT lao.id,
			EXTRACT(EPOCH FROM lao.created_at)::bigint AS at,
			daa.account,
			lao.module,
			lao.action,
			lao.request`).
		Joins(fmt.Sprintf("LEFT JOIN %s as daa ON daa.id = lao.admin_id", general.AdminMemberAuth{}.TableName())).
		Joins(fmt.Sprintf(`LEFT JOIN LATERAL (
				SELECT * FROM %s AS dma
				WHERE dma.id::text = ANY(lao.member_value) 
				OR dma.account = ANY(lao.member_value) 
				OR dma.steam_id = ANY(lao.member_value) 
				OR dma.number::text = ANY(lao.member_value)
			) dma ON TRUE`, general.PlatformMemberAuth{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		keywords := strings.Split(req.Req.GetSearchKeyword(), ",")
		for _, k := range keywords {
			trimmed := strings.TrimSpace(k)
			query = query.Where(`
				daa.account = ? OR lao.module = ? OR lao.action = ? OR 
				dma.account = ? OR dma.steam_id = ? OR dma.number = ?`,
				trimmed, trimmed, trimmed, trimmed, trimmed, trimmed,
			)
		}
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminOperationLogListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lao.created_at >= ? AND lao.created_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Order("lao.id").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
