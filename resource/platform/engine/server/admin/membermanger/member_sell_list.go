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

// MemberSellList implements platform_proto.LogicAdminMemberServer.
func (Server) MemberSellList(_ context.Context, req *pb.LogicAdminMemberFundReq) (*pb.AdminMemberSellListResp, error) {
	missing := foundation.CheckMissingFields(req.Req, "StartAt", "EndAt", "MemberId")
	if len(missing) > 0 {
		return &pb.AdminMemberSellListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	start := time.Unix(req.Req.GetStartAt(), 0)
	end := time.Unix(req.Req.GetEndAt(), 0)
	if !foundation.IsMoreThanXMonth(start, end, 1) {
		return &pb.AdminMemberSellListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
				ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
			},
		}, nil
	}

	resp := &pb.AdminMemberSellListResp{
		Items: make([]*pb.AdminMemberSellListResp_SellList, 0),
	}

	if err := dbutil.DB.Table(general.SkinSellLog{}.TableName()+" lss").
		Select(`
			lss.amount,
			EXTRACT(EPOCH FROM lss.created_at)::bigint AS at,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT
						bbs.name,
						bbs.number
					FROM unnest(lss.sell_skin_ids) AS sell_skin_id
					LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = sell_skin_id
				) r
			) AS sell_skin`).
		Where(
			"lss.member_id = ? AND lss.created_at >= ? AND lss.created_at <= ?",
			req.Req.MemberId, start, end,
		).
		Order("lss.id").
		Scan(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
