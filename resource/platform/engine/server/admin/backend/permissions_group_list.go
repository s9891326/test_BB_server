package backend

import (
	"context"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
)

// PermissionsGroupList implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) PermissionsGroupList(ctx context.Context, req *platform_proto.LogicPermissionsGroupListReq) (
	*platform_proto.AdminPermissionsGroupListReqResp, error) {
	resp := &platform_proto.AdminPermissionsGroupListReqResp{
		Data:  &platform_proto.Response{},
		Items: []*platform_proto.AdminPermissionsGroupListReqResp_Member{},
	}

	if err := dbutil.DB.
		Model(general.PermissionGroup{}).
		Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := dbutil.DB.Table(general.PermissionGroup{}.TableName() + " dpg").Select(
		"dpg.id group_id,name group_name,STRING_AGG(daa.account,',') group_admins").
		Where("dpg.deleted_at IS NULL").
		Joins(fmt.Sprintf("left join %s dab on dab.group_id = dpg.id", general.PermissionGroupAdminCombo{}.TableName())).
		Joins(fmt.Sprintf("left join %s daa on daa.id = dab.admin_id", general.AdminMemberAuth{}.TableName())).
		Group("dpg.id").
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Limit(int(req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
