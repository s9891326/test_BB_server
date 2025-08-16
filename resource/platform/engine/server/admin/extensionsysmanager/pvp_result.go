package extensionsysmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"github.com/shopspring/decimal"
	pb "proto/platform/go"
	"strings"
	"time"
)

type PvpLogModal struct {
	general.PlatformMemberPvpLog
	WinNumbers  string
	TotalAmount string
	BoxList     string
}

// PvpResultList implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) PvpResultList(_ context.Context, req *pb.LogicAdminPvpResultListReq) (*pb.AdminPvpResultListResp, error) {
	resp := &pb.AdminPvpResultListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminPvpResultListResp_PvpResultList, 0),
	}

	var modals []PvpLogModal
	query := dbutil.DB.Table(general.PlatformMemberPvpLog{}.TableName() + " ppl").
		Select(`ppl.*,
				(
					SELECT SUM(dbb.price)
					FROM unnest(ppl.spec_box_uuid) as box_uuid
					LEFT JOIN data_blind_box as dbb ON dbb.id = box_uuid
				) as total_amount,
				(
					SELECT string_agg(COALESCE(dma.number, ''), ',')
					FROM unnest(ppl.win_member_ids) as member_ids
					LEFT JOIN data_members_auth as dma ON dma.id = member_ids
				) AS win_numbers`)

	if req.Req.GetSearchKeyword() != "" {
		key := "%" + req.Req.GetSearchKeyword() + "%"
		var member general.PlatformMemberAuth
		if err := dbutil.DB.Model(&member).
			Where("account LIKE ? OR steam_id LIKE ? OR number LIKE ?", key, key, key).
			Find(&member).Error; err != nil {
			return nil, err
		}

		query.Where(
			fmt.Sprintf(
				"jsonb_path_exists(result, '$.seat_info.* ? (@.member_id == $id)', jsonb_build_object('id', %d))",
				member.ID),
		)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminPvpResultListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("ppl.session_over_at >= ? AND ppl.session_over_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("ppl.id DESC").
		Find(&modals).Error; err != nil {
		return nil, err
	}

	for _, modal := range modals {
		resp.Items = append(resp.Items, &pb.AdminPvpResultListResp_PvpResultList{
			Id:              int32(modal.ID),
			WinCondition:    modal.SpecWinCond,
			ParticipantMode: modal.SpecPlayerNum,
			WinNumbers:      modal.WinNumbers,
			TotalAmount:     modal.TotalAmount,
		})
	}

	return resp, nil
}

// PvpResultDetail implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) PvpResultDetail(_ context.Context, req *pb.LogicIdReq) (*pb.AdminPvpResultDetailResp, error) {
	resp := &pb.AdminPvpResultDetailResp{
		ItemInfo: make([]*pb.AdminPvpResultDetailResp_ItemInfo, 0),
	}

	var modal PvpLogModal
	query := dbutil.DB.Table(general.PlatformMemberPvpLog{}.TableName()+" ppl").
		Select(`ppl.*,
				(
					SELECT SUM(dbb.price)
					FROM unnest(ppl.spec_box_uuid) as box_uuid
					LEFT JOIN data_blind_box as dbb ON dbb.id = box_uuid
				) as total_amount,
				(
					SELECT string_agg(COALESCE(dbb.number::text, ''), ',')
					FROM unnest(ppl.spec_box_uuid) as box_uuid
					LEFT JOIN data_blind_box as dbb ON dbb.id = box_uuid
				) AS box_list,
				(
					SELECT string_agg(COALESCE(dma.number, ''), ',')
					FROM unnest(ppl.win_member_ids) as member_ids
					LEFT JOIN data_members_auth as dma ON dma.id = member_ids
				) AS win_numbers`).
		Where("ppl.id = ?", req.Req.Id)

	if err := query.Find(&modal).Error; err != nil {
		return nil, err
	}

	var pvpResult general.PlatformMemberPvpLogBonusV1
	if err := json.Unmarshal(modal.Result, &pvpResult); err != nil {
		return nil, err
	}

	var memberIds []general.MemberId
	skinIds := make([]uint, 0)
	for _, result := range pvpResult.SeatInfo {
		memberIds = append(memberIds, result.MemberId)
		for _, skinId := range result.GotSkinIds {
			skinIds = append(skinIds, skinId)
		}
	}

	// 用會員ID來撈對應的會員資料，再組成map，方便資料組裝
	var members []general.PlatformMemberAuth
	if err := dbutil.DB.Model(members).
		Select("id, number").
		Where("id IN (?)", memberIds).
		Find(&members).Error; err != nil {
		return nil, err
	}
	memberMap := make(map[general.MemberId]string)
	var numbers []string
	for _, m := range members {
		memberMap[general.MemberId(m.ID)] = m.Number
		numbers = append(numbers, m.Number)
	}

	// 用皮膚ID撈對應的皮膚資料，再組成map，方便資料組裝
	var skins []general.BlindBoxSkin
	if err := dbutil.DB.Model(skins).
		Select("id, name, price").
		Where("id IN (?)", skinIds).
		Find(&skins).Error; err != nil {
		return nil, err
	}
	skinMap := make(map[uint]general.BlindBoxSkin)
	for _, skin := range skins {
		skinMap[skin.ID] = skin
	}

	for _, result := range pvpResult.SeatInfo {
		itemInfo := &pb.AdminPvpResultDetailResp_ItemInfo{
			Number: memberMap[result.MemberId],
			Items:  make([]*pb.AdminPvpResultDetailResp_Item, 0),
		}

		var totalPrice decimal.Decimal
		for _, skin := range result.GotSkinIds {
			totalPrice = totalPrice.Add(skinMap[skin].Price)
			itemInfo.Items = append(itemInfo.Items, &pb.AdminPvpResultDetailResp_Item{
				Name:  skinMap[skin].Name,
				Price: skinMap[skin].Price.String(),
			})
		}

		if !totalPrice.IsZero() {
			itemInfo.TotalPrice = totalPrice.String()
		}
		resp.ItemInfo = append(resp.ItemInfo, itemInfo)
	}

	resp.ParticipantUser = strings.Join(numbers, ",")
	resp.WinCondition = modal.SpecWinCond
	resp.TotalAmount = modal.TotalAmount
	resp.BoxList = modal.BoxList
	resp.WinNumbers = modal.WinNumbers
	if !modal.SessionOverAt.IsZero() {
		resp.OverAt = modal.SessionOverAt.Unix()
	}

	return resp, nil
}
