package membermanger

import (
	"context"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
)

// MemberGroupList implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberGroupList(_ context.Context, req *platform_proto.LogicAdminMemberGroupListReq) (
	*platform_proto.AdminMemberGroupListResp, error) {
	resp := &platform_proto.AdminMemberGroupListResp{
		Data:  &platform_proto.Response{},
		Items: make([]*platform_proto.AdminMemberGroupListResp_Group, 0),
	}

	basicCond := dbutil.DB.Model(general.MemberGroup{}).
		Select(
			"id group_id",
			"name group_name",
			"description group_description",
			"COUNT(dmgc.*) member_count",
		).
		Joins(fmt.Sprintf("LEFT JOIN %s dmgc ON dmgc.group_id=id", general.MemberGroupCombo{}.TableName())).
		Group("id, dmgc.group_id")

	if req.Req.GetSearchKeyword() != "" {
		basicCond.Where("name LIKE ?", "%"+req.Req.GetSearchKeyword()+"%")
	}

	basicCond.Count(&resp.Data.TotalCount)
	basicCond.
		Offset(int(req.Req.Page) * int(req.Req.PageSize)).
		Limit(int(req.Req.PageSize))

	if err := basicCond.Find(&resp.Items).Error; err != nil {
		return &platform_proto.AdminMemberGroupListResp{
			Data: &platform_proto.Response{
				ErrorCode:    platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
				ErrorMessage: err.Error(),
			},
		}, nil
	}

	return resp, nil
}
