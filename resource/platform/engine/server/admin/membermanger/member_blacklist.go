package membermanger

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"log/slog"
	platform_proto "proto/platform/go"
	"time"
)

// MemberBlacklistOperate implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberBlacklistOperate(_ context.Context, req *platform_proto.LogicMemberBlacklistOperateReq) (*platform_proto.Empty, error) {
	if req.Req == nil || req.Req.GetMemberId() == 0 {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}
	isBlacklist := false
	switch req.Req.ActionType {
	case platform_proto.ActionType_ACTION_TYPE_ADD:
		isBlacklist = true
	case platform_proto.ActionType_ACTION_TYPE_REMOVE:
		isBlacklist = false
	default:
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}
	if err := dbutil.DB.Model(general.BlacklistLog{}).Create(&general.BlacklistLog{
		MemberId:   uint(req.Req.MemberId),
		AdminId:    uint(req.AdminBasic.AdminId),
		At:         time.Now(),
		ActionType: req.Req.ActionType,
		Reason:     req.Req.Reason,
	}).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	updateMemberSq := dbutil.DB.Model(general.PlatformMemberAuth{}).
		Where("id = ?", req.Req.MemberId).
		Update("blacklist", isBlacklist).Statement.SQL.String()

	if err := dbutil.DB.
		Exec(updateMemberSq).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	return &platform_proto.Empty{}, nil
}

// MemberBlacklistDetail implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberBlacklistDetail(_ context.Context, req *platform_proto.LogicIdReq) (
	*platform_proto.AdminMemberBlacklistDetailResp, error) {

	const detailSql = `SELECT
  dma.id,
  dma.user_account,
  dma.email,
  dma.phone,
  dma.blocked_until,
  dma.blacklist AS is_blacklist,
  (
    SELECT string_agg(dmg.name, ',')
    FROM data_member_group_combo dmgc
    LEFT JOIN data_member_group dmg ON dmgc.group_id = dmg.id
    WHERE dmgc.member_id = dma.id
  ) AS group_names,
  (
    SELECT json_agg(row_to_json(w))
    FROM (
      SELECT currency, balance
      FROM data_members_wallet
      WHERE member_id = dma.id
    ) w
  ) AS current_balance,
  (
    SELECT json_agg(row_to_json(bl))
    FROM (
      SELECT daa.account AS operator,
             at,
             reason,
             action_type
      FROM log_member_blacklist bl
      LEFT JOIN data_admin_auth daa ON bl.admin_id = daa.id
      WHERE bl.member_id = dma.id
      ORDER BY bl.id DESC
      LIMIT 1
    ) bl
  ) AS blacklist_log
FROM data_members_auth dma
WHERE dma.id = %d;`

	memberInfo := &platform_proto.AdminMemberBlacklistDetailResp_AdminMemberDetail{}
	if err := dbutil.DB.Raw(fmt.Sprintf(detailSql, req.Req.GetId())).
		Find(&memberInfo).Error; err != nil {
		slog.Error("MemberList",
			"err", err,
			"stack", foundation.StackInfo)
		return &platform_proto.AdminMemberBlacklistDetailResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	return &platform_proto.AdminMemberBlacklistDetailResp{
		Detail: memberInfo,
	}, nil
}

// MemberBlacklistList implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberBlacklistList(_ context.Context, req *platform_proto.LogicAdminMemberListReq) (*platform_proto.AdminMemberBlacklistListResp, error) {
	if req.Req == nil {
		return &platform_proto.AdminMemberBlacklistListResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}

	res := []*platform_proto.AdminMemberBlacklistListResp_Member{}
	query := dbutil.DB.Table(general.BlacklistLog{}.TableName() + " dbl").
		Select([]string{
			"distinct on (dbl.member_id) dbl.member_id",
			"dma.user_account",
			"dma.email",
			"dma.phone",
			"EXTRACT(EPOCH FROM at)::bigint AS at",
			"action_type",
			"reason",
		}).
		Joins("left join data_members_auth dma on dma.id = dbl.member_id").
		Where("dma.blacklist=true").
		Order("dbl.member_id, dbl.id desc")

	if len(req.Req.GetSearchKeyword()) > 2 {
		query.Where("dma.user_account like ?", "%"+req.Req.GetSearchKeyword()+"%")
	}
	count := new(int64)
	dbutil.DB.Select("COUNT(*) count").Table("(?)", query).Scan(&count)

	if err := query.Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&res).Error; err != nil {
		slog.Error("MemberBlacklistList",
			"err", err,
			"stack", foundation.StackInfo)
		return &platform_proto.AdminMemberBlacklistListResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	return &platform_proto.AdminMemberBlacklistListResp{
		Data: &platform_proto.Response{
			TotalCount: *count,
		},
		Members: res,
	}, nil

}
