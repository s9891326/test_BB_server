package membermanger

import (
	"context"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
)

// MemberGroupDetail implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberGroupDetail(_ context.Context, req *platform_proto.LogicAdminMemberGroupDetailReq) (
	*platform_proto.AdminMemberGroupDetailResp, error) {
	resp := &platform_proto.AdminMemberGroupDetailResp{}

	err := dbutil.DB.Table(general.MemberGroup{}.TableName()+" dmg").
		Select("dma.account account_list").
		Joins(fmt.Sprintf("JOIN %s dmgc ON dmg.id = dmgc.group_id", general.MemberGroupCombo{}.TableName())).
		Joins(fmt.Sprintf("JOIN %s dma ON dmgc.member_id = dma.id", general.PlatformMemberAuth{}.TableName())).
		Where("dmg.id = ?", req.Req.GroupId).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Limit(int(req.Req.PageSize)).
		Find(&resp.AccountList).Error
	if err != nil {
		return &platform_proto.AdminMemberGroupDetailResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}
	return resp, nil
}
