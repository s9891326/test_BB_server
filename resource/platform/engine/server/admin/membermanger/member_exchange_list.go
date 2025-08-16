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

//type skinExchange struct {
//	PutAmount     string
//	UpgradeResult bool
//	GetSkin       string
//	ConsumeSkin   string
//}

// MemberExchangeList implements platform_proto.LogicAdminMemberServer.
func (Server) MemberExchangeList(_ context.Context, req *pb.LogicAdminMemberFundReq) (*pb.AdminMemberExchangeListResp, error) {
	missing := foundation.CheckMissingFields(req.Req, "StartAt", "EndAt", "MemberId")
	if len(missing) > 0 {
		return &pb.AdminMemberExchangeListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	start := time.Unix(req.Req.GetStartAt(), 0)
	end := time.Unix(req.Req.GetEndAt(), 0)
	if !foundation.IsMoreThanXMonth(start, end, 1) {
		return &pb.AdminMemberExchangeListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
				ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
			},
		}, nil
	}

	resp := &pb.AdminMemberExchangeListResp{
		Items: make([]*pb.AdminMemberExchangeListResp_ExchangeList, 0),
	}

	if err := dbutil.DB.Table(general.SkinExchangeLog{}.TableName()+" lse").
		Select(`
			lse.put_amount,
			EXTRACT(EPOCH FROM lse.created_at)::bigint AS at,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT
						bbs.name,
						bbs.number
					FROM unnest(lse.inventory_ids) AS inventory_id
					LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = inventory_id
				) r
			) AS consume_skin,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT
						bbs.name,
						bbs.number
					FROM unnest(lse.skin_ids) AS skin_id
					LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = skin_id
				) r
			) AS get_skin`).
		Where(
			"lse.member_id = ? AND lse.created_at >= ? AND lse.created_at <= ?",
			req.Req.MemberId, start, end,
		).
		Order("lse.id").
		Scan(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil

	// 避免未來前台也需要顯示交換紀錄
	//var skinExchanges []skinExchange
	//query := dbutil.DB.Table(general.SkinExchangeLog{}.TableName()+" lse").
	//	Select(`
	//		lse.put_amount,
	//		lse.upgrade_result,
	//		(
	//			SELECT row_to_json(r)
	//			FROM (
	//				SELECT
	//					bbs.name,
	//					bbs.price::text,
	//					bbi.url AS image_url
	//				FROM unnest(lse.inventory_ids) AS inventory_id
	//				LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = inventory_id
	//				LEFT JOIN data_blind_box_image AS bbi ON bbi.id = bbs.image_id
	//			) r
	//		) AS get_skin,
	//		(
	//			SELECT json_agg(row_to_json(r))
	//			FROM (
	//				SELECT
	//					bbs.name,
	//					bbs.price::text,
	//					bbi.url AS image_url
	//				FROM unnest(lse.skin_ids) AS skin_id
	//				LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = skin_id
	//				LEFT JOIN data_blind_box_image AS bbi ON bbi.id = bbs.image_id
	//			) r
	//		) AS consume_skin`).
	//	Where(
	//		"lse.member_id = ? AND lse.created_at >= ? AND lse.created_at <= ?",
	//		req.Req.MemberId, start, end,
	//	)
	//
	//if err := query.Scan(&skinExchanges).Error; err != nil {
	//	return nil, err
	//}
	//for _, skin := range skinExchanges {
	//	var pbGetSkin *pb.AdminMemberExchangeListResp_SkinInfo
	//	var getSkin skinInfoList
	//	var pbConsumeSkin []*pb.AdminMemberExchangeListResp_SkinInfo
	//	var consumeSkin []skinInfoList
	//
	//	if err := json.Unmarshal([]byte(skin.GetSkin), &getSkin); err != nil {
	//		return nil, err
	//	}
	//
	//	if err := json.Unmarshal([]byte(skin.ConsumeSkin), &consumeSkin); err != nil {
	//		return nil, err
	//	}
	//
	//	pbGetSkin = &pb.AdminMemberExchangeListResp_SkinInfo{
	//		Name:     getSkin.Name,
	//		Price:    getSkin.Price,
	//		ImageUrl: azureutil.GetImageUrl(getSkin.ImageUrl),
	//	}
	//
	//	for _, cSkin := range consumeSkin {
	//		pbConsumeSkin = append(pbConsumeSkin, &pb.AdminMemberExchangeListResp_SkinInfo{
	//			Name:     cSkin.Name,
	//			Price:    cSkin.Price,
	//			ImageUrl: azureutil.GetImageUrl(cSkin.ImageUrl),
	//		})
	//	}
	//
	//	resp.Items = append(resp.Items, &pb.AdminMemberExchangeListResp_ExchangeList{
	//		PutAmount:   skin.PutAmount,
	//		GetSkin:     pbGetSkin,
	//		ConsumeSkin: pbConsumeSkin,
	//	})
	//}
	//
	//return resp, nil
}
