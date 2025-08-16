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

// SiteLogList implements platform_proto.LogicAdminLogsManagementServiceServer.
func (Server) SiteLogList(_ context.Context, req *pb.LogicAdminSiteLogListReq) (*pb.AdminSiteLogListResp, error) {
	resp := &pb.AdminSiteLogListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminSiteLogListResp_SiteLog, 0),
	}

	query := dbutil.DB.Table(general.AdminSiteLog{}.TableName() + " las").
		Select(
			`las.id,
			EXTRACT(EPOCH FROM las.created_at)::bigint AS at,
			las.api_url,
			las.error_msg as msg,
			las.request`)

	if req.Req.GetSearchKeyword() != "" {
		keyword := strings.Split(req.Req.GetSearchKeyword(), ",")

		// 將keyword轉換成 ARRAY['a','b']
		var quoted []string
		for _, k := range keyword {
			quoted = append(quoted, "'"+k+"'")
		}
		memberValue := fmt.Sprintf("ARRAY[%s]", strings.Join(quoted, ","))
		query.Where(fmt.Sprintf("las.api_url IN (?) OR las.member_value && %s", memberValue), keyword)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminSiteLogListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("las.created_at >= ? AND las.created_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Order("las.id").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
