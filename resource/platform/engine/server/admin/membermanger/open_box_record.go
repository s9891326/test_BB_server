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

// OpenBoxRecord implements platform_proto.LogicAdminMemberServer.
func (s Server) OpenBoxRecord(_ context.Context, req *pb.LogicAdminOpenBoxRecordReq) (*pb.AdminOpenBoxRecordResp, error) {
	resp := &pb.AdminOpenBoxRecordResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminOpenBoxRecordResp_OpenBoxRecord, 0),
	}

	query := dbutil.DB.Table(general.OpenBoxLog{}.TableName() + " lob").
		Select(`lob.id,
			mda.account,
			mda.steam_id,
			bb.name_cn as blind_box_name,
			bb.number as blind_box_number,
			EXTRACT(EPOCH FROM lob.created_at)::bigint AS opened_at,
			bbs.name as skin_name,
			bbs.number as skin_number,
			lob.open_box_price,
			lob.open_box_currency,
			lob.member_balance`).
		Joins(fmt.Sprintf("LEFT JOIN %s as mda ON lob.member_id = mda.id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s as bb ON lob.blind_box_id = bb.id", general.BlindBox{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s as bbs ON lob.skin_id = bbs.id", general.BlindBoxSkin{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		keyword := "%" + req.Req.GetSearchKeyword() + "%"
		if k, err := strconv.Atoi(req.Req.GetSearchKeyword()); err == nil {
			query.Where(
				"lob.id = ? OR mda.account LIKE ? OR mda.steam_id LIKE ? OR mda.number LIKE ? OR bb.name_cn LIKE ? OR bbs.name LIKE ?",
				k, keyword, keyword, keyword, keyword, keyword)
		} else {
			query.Where(
				"mda.account LIKE ? OR mda.steam_id LIKE ? OR mda.number LIKE ? OR bb.name_cn LIKE ? OR bbs.name LIKE ?",
				keyword, keyword, keyword, keyword, keyword)
		}
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminOpenBoxRecordResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lob.created_at >= ? AND lob.created_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if req.Req.GetPage() != 0 || req.Req.GetPageSize() != 0 {
		query.Limit(int(req.Req.GetPageSize())).Offset(int(req.Req.GetPage()))
	}

	if err := query.
		Order("lob.id DESC").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
