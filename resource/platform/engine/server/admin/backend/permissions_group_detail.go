package backend

import (
	"context"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
)

// PermissionsGroupDetail implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) PermissionsGroupDetail(ctx context.Context, req *platform_proto.LogicIdReq) (
	*platform_proto.AdminPermissionsGroupDetailResp, error) {

	res := &platform_proto.AdminPermissionsGroupDetailResp{
		Items: make([]*platform_proto.AdminPermissionsGroupDetailResp_GroupDetail, 0),
	}

	if err := dbutil.DB.
		Table(general.Permission{}.TableName() + " dap").
		Select("dap.permission_id, CASE WHEN dpgi.group_id IS NOT NULL THEN 1 ELSE 0 END as is_open").
		Joins(fmt.Sprintf("LEFT JOIN %s as dpgi ON dpgi.permission_id = dap.permission_id and dpgi.group_id = %d",
			general.PermissionGroupItem{}.TableName(),
			req.Req.Id,
		)).
		Where("dap.deleted_at IS NULL").
		Order("dap.sorting").
		Scan(&res.Items).Error; err != nil {
		return nil, err
	}

	return res, nil
}
