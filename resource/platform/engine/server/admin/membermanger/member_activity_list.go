package membermanger

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"time"
)

// MemberActivityList implements platform_proto.LogicAdminMemberServer.
func (Server) MemberActivityList(_ context.Context, req *pb.LogicAdminMemberFundReq) (*pb.AdminMemberActivityListResp, error) {
	missing := foundation.CheckMissingFields(req.Req, "StartAt", "EndAt", "MemberId")
	if len(missing) > 0 {
		return &pb.AdminMemberActivityListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	start := time.Unix(req.Req.GetStartAt(), 0)
	end := time.Unix(req.Req.GetEndAt(), 0)
	if !foundation.IsMoreThanXMonth(start, end, 1) {
		return &pb.AdminMemberActivityListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
				ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
			},
		}, nil
	}

	resp := &pb.AdminMemberActivityListResp{
		Items: make([]*pb.AdminMemberActivityListResp_ActivityList, 0),
	}

	if err := dbutil.DB.Table(general.ActivityLog{}.TableName()+" la").
		Select(`
			la.activity_id AS id,
			la.reward AS amount,
			EXTRACT(EPOCH FROM la.created_at)::bigint AS at`).
		Where(
			"la.member_id = ? AND la.created_at >= ? AND la.created_at <= ?",
			req.Req.MemberId, start, end,
		).
		Order("la.id").
		Scan(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
