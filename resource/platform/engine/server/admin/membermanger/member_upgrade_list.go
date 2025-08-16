package membermanger

import (
	"context"
	"encoding/json"
	"fmt"
	"foundation"
	"foundation/azureutil"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"time"
)

type skinInfoList struct {
	Name     string
	Price    string
	ImageUrl string `json:"image_url"`
}

type skinUpgrade struct {
	PutAmount     string
	UpgradeResult bool
	GetSkin       string
	ConsumeSkin   string
	At            int64
}

// MemberUpgradeList implements platform_proto.LogicAdminMemberServer.
func (Server) MemberUpgradeList(_ context.Context, req *pb.LogicAdminMemberFundReq) (*pb.AdminMemberUpgradeListResp, error) {
	missing := foundation.CheckMissingFields(req.Req, "StartAt", "EndAt", "MemberId")
	if len(missing) > 0 {
		return &pb.AdminMemberUpgradeListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	start := time.Unix(req.Req.GetStartAt(), 0)
	end := time.Unix(req.Req.GetEndAt(), 0)
	if !foundation.IsMoreThanXMonth(start, end, 1) {
		return &pb.AdminMemberUpgradeListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
				ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
			},
		}, nil
	}

	resp := &pb.AdminMemberUpgradeListResp{
		Items: make([]*pb.AdminMemberUpgradeListResp_UpgradeList, 0),
	}

	var skinUpgrades []skinUpgrade
	query := dbutil.DB.Table(general.SkinUpgradeLog{}.TableName()+" lsu").
		Select(`
			lsu.put_amount,
			lsu.upgrade_result,
			EXTRACT(EPOCH FROM lsu.created_at)::bigint AS at,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT
						bbs.name,
						bbs.price::text,
						bbi.url AS image_url
					FROM unnest(lsu.inventory_ids) AS inventory_id
					LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = inventory_id
					LEFT JOIN data_blind_box_image AS bbi ON bbi.id = bbs.image_id
				) r
			) AS consume_skin,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT
						bbs.name,
						bbs.price::text,
						bbi.url AS image_url
					FROM unnest(lsu.skin_ids) AS skin_id
					LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = skin_id
					LEFT JOIN data_blind_box_image AS bbi ON bbi.id = bbs.image_id
				) r
			) AS get_skin`).
		Where(
			"lsu.member_id = ? AND lsu.created_at >= ? AND lsu.created_at <= ?",
			req.Req.MemberId, start, end,
		)

	if req.Req.GetType() != pb.ActionType_ACTION_TYPE_UNDEFINED {
		query.Where("lsu.upgrade_result = ?", req.Req.GetType() == pb.ActionType_ACTION_TYPE_ADD)
	}

	if err := query.
		Order("lsu.id").
		Scan(&skinUpgrades).Error; err != nil {
		return nil, err
	}

	for _, skin := range skinUpgrades {
		var pbGetSkin []*pb.AdminMemberUpgradeListResp_SkinInfo
		var getSkin []skinInfoList
		var pbConsumeSkin []*pb.AdminMemberUpgradeListResp_SkinInfo
		var consumeSkin []skinInfoList

		if err := json.Unmarshal([]byte(skin.GetSkin), &getSkin); err != nil {
			return nil, err
		}

		if err := json.Unmarshal([]byte(skin.ConsumeSkin), &consumeSkin); err != nil {
			return nil, err
		}

		for _, gSkin := range getSkin {
			pbGetSkin = append(pbGetSkin, &pb.AdminMemberUpgradeListResp_SkinInfo{
				Name:     gSkin.Name,
				Price:    gSkin.Price,
				ImageUrl: azureutil.GetImageUrl(gSkin.ImageUrl),
			})
		}

		for _, cSkin := range consumeSkin {
			pbConsumeSkin = append(pbConsumeSkin, &pb.AdminMemberUpgradeListResp_SkinInfo{
				Name:     cSkin.Name,
				Price:    cSkin.Price,
				ImageUrl: azureutil.GetImageUrl(cSkin.ImageUrl),
			})
		}

		resp.Items = append(resp.Items, &pb.AdminMemberUpgradeListResp_UpgradeList{
			PutAmount:     skin.PutAmount,
			UpgradeResult: skin.UpgradeResult,
			GetSkin:       pbGetSkin,
			ConsumeSkin:   pbConsumeSkin,
			At:            skin.At,
		})
	}

	return resp, nil
}
