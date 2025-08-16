package membermanger

import (
	"context"
	//"engine/server/frontend/auth"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/synchan/synctopic"
	platform_proto "proto/platform/go"
	"time"

	"gorm.io/gorm"
)

// MemberBlockOperate MemberActionBlacklist implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberBlockOperate(ctx context.Context, req *platform_proto.LogicAdminMemberBlockOperateReq) (
	*platform_proto.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "MemberId", "Reason")
	if len(missing) > 0 {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode:    platform_proto.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		blockLog := general.BlockedLog{
			MemberId: uint(req.Req.MemberId),
			AdminId:  uint(req.AdminBasic.AdminId),
			At:       time.Now(),
			Until:    time.Unix(req.Req.Until, 0),
			Reason:   req.Req.Reason,
		}
		if err := tx.Model(blockLog).Create(&blockLog).Error; err != nil {
			return err
		}

		if err := tx.Model(general.PlatformMemberAuth{}).
			Where("id = ?", req.Req.MemberId).
			Update("blocked_until", req.Req.Until).Error; err != nil {
			return err
		}

		// 把該用戶踢下線
		if err := synctopic.WsLogoutSync.ChanPush(
			synctopic.MemberMessage{
				MemberId: general.MemberId(req.Req.MemberId),
				Msg:      "Member blocked",
			}); err != nil {
			return err
		}

		// 移除該用戶的各個資訊
		//if _, err := auth.ServerIns.Logout(ctx, &platform_proto.LogicFrontEmptyReq{
		//	MemberBasic: &platform_proto.MemberBasic{
		//		MemberId: int32(req.Req.MemberId),
		//	},
		//}); err != nil {
		//	return err
		//}

		return nil
	}); err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}

// MemberBlockedDetail implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberBlockedDetail(_ context.Context, req *platform_proto.LogicIdReq) (
	*platform_proto.AdminMemberBlockedDetailResp, error) {
	if req.Req == nil {
		return &platform_proto.AdminMemberBlockedDetailResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}
	const detailSql = `WITH dma AS (
    SELECT
        dma.id,
        dma.account,
        dma.steam_id,
        dma.blocked_until,
        string_agg(dmg.name, ',') AS group_names
    FROM data_members_auth dma
    LEFT JOIN data_member_group_combo dmgc ON dmgc.member_id = dma.id
    LEFT JOIN data_member_group dmg ON dmgc.group_id = dmg.id
    WHERE dma.id = %d
    GROUP BY dma.id, dma.blocked_until
),
lmb AS (
    SELECT
        %d AS member_id,
        (
            SELECT json_agg(row_to_json(blk))
            FROM (
                SELECT
                    daa.account AS operator,
                    at,
                    until,
                    reason
                FROM log_member_blocked blk
                LEFT JOIN data_admin_auth daa ON blk.admin_id = daa.id
                WHERE blk.member_id = %d
                ORDER BY blk.id DESC
            ) blk
        ) AS blocked_log
)
SELECT
    dma.*,
    lmb.blocked_log
FROM dma
LEFT JOIN lmb ON lmb.member_id = dma.id;`

	memberInfo := &platform_proto.AdminMemberBlockedDetailResp_AdminMemberDetail{}
	if err := dbutil.DB.Raw(fmt.Sprintf(detailSql,
		req.Req.GetId(), req.Req.GetId(), req.Req.GetId()),
	).
		Find(&memberInfo).Error; err != nil {
		foundation.Error("MemberList err : ", err)
		return &platform_proto.AdminMemberBlockedDetailResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	return &platform_proto.AdminMemberBlockedDetailResp{
		Detail: memberInfo,
	}, nil
}

// MemberBlockList implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberBlockList(_ context.Context, req *platform_proto.LogicAdminMemberBlockListReq) (
	*platform_proto.AdminMemberBlockListResp, error) {
	resp := &platform_proto.AdminMemberBlockListResp{
		Data:  &platform_proto.Response{},
		Items: make([]*platform_proto.AdminMemberBlockListResp_Member, 0),
	}

	query := dbutil.DB.Table(general.BlockedLog{}.TableName()+" lmb").
		Select(
			"DISTINCT ON (lmb.member_id) dma.id AS member_id",
			"dma.account",
			"dma.steam_id",
			"lmb.reason",
			"EXTRACT(EPOCH FROM lmb.at)::bigint AS at",
			"dma.blocked_until").
		Joins(fmt.Sprintf("LEFT JOIN %s dma ON dma.id = lmb.member_id", general.PlatformMemberAuth{}.TableName())).
		Where("dma.blocked_until > ?", time.Now().Unix()).
		Order("lmb.member_id, lmb.id DESC")

	if len(req.Req.GetSearchKeyword()) >= 2 {
		keyword := "%" + req.Req.GetSearchKeyword() + "%"
		query.Where("dma.account LIKE ? OR dma.steam_id LIKE ? OR dma.number LIKE ?", keyword, keyword, keyword)
	}

	if err := dbutil.DB.Table("(?)", query).
		Count(&resp.Data.TotalCount).Error; err != nil {
		return &platform_proto.AdminMemberBlockListResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	if err := query.Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page) * int(req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return &platform_proto.AdminMemberBlockListResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}
	return resp, nil
}
