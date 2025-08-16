package membermanger

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
	"time"
)

// MemberList implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberList(_ context.Context, req *platform_proto.LogicAdminMemberListReq) (*platform_proto.AdminMemberListResp, error) {
	resp := &platform_proto.AdminMemberListResp{
		Data:  &platform_proto.Response{},
		Items: make([]*platform_proto.AdminMemberListResp_Member, 0),
	}

	if req.Req.PageSize > 50 {
		req.Req.PageSize = 50
	}
	// MAX(dms.level) AS level 免於dms.level加入group by條件
	// 如果鎖定時間小於當前時間 => 0，否則回傳blocked_util
	basicCond := dbutil.DB.Table(general.PlatformMemberAuth{}.TableName() + " dma").
		Select(
			`dma.id AS member_id,
			dma.account,
			dma.number,
			steam_id,
			is_trial,
			MAX(dms.level) AS level,
			string_agg(dmg.name,',') AS groups,
			CASE
				WHEN blocked_until < EXTRACT(EPOCH FROM NOW()) THEN 0
				ELSE blocked_until
			END AS blocked_until,
			GREATEST(EXTRACT(EPOCH FROM dma.last_login_at)::bigint, 0) AS last_login_time,
			(
				SELECT json_agg(row_to_json(o))
				FROM (
					SELECT 
						open_box_currency AS currency,
						SUM(open_box_price) AS total,
						SUM(
							CASE
								WHEN DATE_TRUNC('month', NOW()) <= created_at THEN open_box_price
								ELSE 0
							END
						) AS current_month
					FROM log_open_box
					WHERE member_id = dma.id
					GROUP BY open_box_currency
				) o
			) AS open_box_amount_info`).
		Joins(fmt.Sprintf("LEFT JOIN %s dmgc ON dmgc.member_id = dma.id", general.MemberGroupCombo{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s dmg ON dmg.id = dmgc.group_id", general.MemberGroup{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s dms ON dms.member_id = dma.id", general.PlatformMemberStatistics{}.TableName())).
		Group("dma.id").
		Order("dma.created_at")

	if len(req.Req.GetSearchKeyword()) >= 2 {
		key := "%" + req.Req.GetSearchKeyword() + "%"
		basicCond.Where("account LIKE ? OR steam_id LIKE ? OR number LIKE ?", key, key, key)
	}

	if req.Req.GetGroupName() != "" {
		memberIdFromGroup := dbutil.DB.Select("member_id").
			Table(general.MemberGroup{}.TableName()+" dmg").
			Joins(fmt.Sprintf("JOIN %s dmgc ON dmgc.group_id = dmg.id", general.MemberGroupCombo{}.TableName())).
			Where("name = ?", req.Req.GetGroupName())

		basicCond.Where("dma.id IN (?)", memberIdFromGroup)
	}

	if req.Req.GetBlockedActionType() != platform_proto.ActionType_ACTION_TYPE_UNDEFINED {
		if req.Req.GetBlockedActionType() == platform_proto.ActionType_ACTION_TYPE_ADD {
			basicCond.Where("blocked_until >= ?", time.Now().Unix())
		} else {
			basicCond.Where("blocked_until < ?", time.Now().Unix())
		}
	}

	basicCond.Count(&resp.Data.TotalCount)

	if err := basicCond.
		Offset(int(req.Req.Page) * int(req.Req.PageSize)).
		Limit(int(req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return &platform_proto.AdminMemberListResp{
			Data: &platform_proto.Response{
				ErrorCode:    platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
				ErrorMessage: err.Error(),
			},
		}, nil
	}
	return resp, nil
}

// MemberListDetail implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberListDetail(_ context.Context, req *platform_proto.LogicIdReq) (
	*platform_proto.AdminMemberListDetailResp, error) {
	if req.Req == nil {
		return &platform_proto.AdminMemberListDetailResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}

	resp := &platform_proto.AdminMemberListDetailResp{
		Detail: &platform_proto.AdminMemberListDetailResp_AdminMemberDetail{},
	}

	const detailSql = `SELECT
  dma.id AS member_id,
  dma.account,
  dma.steam_id,
  dms.level,
  (
    SELECT string_agg(dmg.name, ';')
    FROM data_member_group_combo dmgc
    LEFT JOIN data_member_group dmg ON dmgc.group_id = dmg.id
    WHERE dmgc.member_id = dma.id
  ) AS groups,
  (
    SELECT json_agg(row_to_json(w))
    FROM (
      SELECT currency, balance
      FROM data_members_wallet
      WHERE member_id = dma.id
    ) w
  ) AS current_balance,
  (
    SELECT json_agg(row_to_json(l))
    FROM (
      SELECT 
          EXTRACT(EPOCH FROM created_at)::bigint,
          ip, 
          browser,
          device,
          mac AS mac_address
      FROM log_member_login
      WHERE member_id = dma.id
      ORDER BY id DESC
      LIMIT 1
    ) l
  ) AS login_log,
  (
    SELECT json_agg(row_to_json(b))
    FROM (
      SELECT 
          daa.account AS operator,
          EXTRACT(EPOCH FROM at)::bigint,
          until,
          reason
      FROM log_member_blocked b
      LEFT JOIN data_admin_auth daa ON b.admin_id = daa.id
      WHERE b.member_id = dma.id
      ORDER BY b.id DESC
      LIMIT 1
    ) b
  ) AS blocked_log,
  (
    SELECT json_agg(row_to_json(l))
    FROM (
        SELECT 
            ltu.id,
            dpc.name AS channel_name
        FROM log_top_up AS ltu
        LEFT JOIN data_payment_channel AS dpc ON ltu.channel_id = dpc.id
        WHERE member_id = dma.id
        ORDER BY id DESC
        LIMIT 1
    ) l
  ) AS top_up_log,
    (
    SELECT json_agg(row_to_json(d))
    FROM (
        SELECT 
            dmis.id,
            bbs.name AS skin_name, 
            bbs.number AS skin_number
        FROM data_member_inventory_skin AS dmis
        LEFT JOIN data_blind_box_skin AS bbs ON dmis.skin_id = bbs.id
        WHERE dmis.member_id = dma.id
        ORDER BY id DESC
    ) d
  ) AS inventory,
  (
    SELECT json_agg(row_to_json(l))
    FROM (
        SELECT 
            lse.id,
            bbs.name AS skin_name,
            bbs.number AS skin_number,
            EXTRACT(EPOCH FROM lse.created_at)::bigint AS at
        FROM log_skin_extract AS lse
        LEFT JOIN data_blind_box_skin AS bbs ON lse.skin_id = bbs.id
        WHERE member_id = dma.id
        ORDER BY id DESC
        LIMIT 1
    ) l
  ) AS extract_skin_log,
  (
    SELECT json_agg(row_to_json(l))
    FROM (
        SELECT 
            lob.id,
            bb.name_cn AS blind_box_name,
            bb.number AS blind_box_number,
            EXTRACT(EPOCH FROM lob.created_at)::bigint AS at
        FROM log_open_box AS lob
        LEFT JOIN data_blind_box AS bb ON lob.blind_box_id = bb.id
        WHERE member_id = dma.id
        ORDER BY id DESC
        LIMIT 1
    ) l
  ) AS open_box_log
FROM data_members_auth dma
LEFT JOIN data_members_statistics AS dms ON dms.member_id = dma.id
WHERE dma.id = %d;`

	if err := dbutil.DB.Raw(fmt.Sprintf(detailSql,
		req.Req.GetId()),
	).
		Find(&resp.Detail).Error; err != nil {
		foundation.Error("MemberList err: ", err)
		return &platform_proto.AdminMemberListDetailResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	return resp, nil
}
