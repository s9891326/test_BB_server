package auth

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
)

// GetPermissionList implements platform_proto.LogicAdminAuthServer
func (Server) GetPermissionList(_ context.Context, req *pb.LogicEmptyReq) (*pb.GetPermissionListResp, error) {
	resp := &pb.GetPermissionListResp{
		Permissions: make([]pb.AdminPermission, 0),
	}

	groupQuery := dbutil.DB.Select("group_id").
		Table(general.PermissionGroupAdminCombo{}.TableName()).
		Where("admin_id=?", req.AdminBasic.AdminId)

	if err := dbutil.DB.Select("DISTINCT permission_id").
		Table(general.PermissionGroupItem{}.TableName()).
		Where("group_id IN (?)", groupQuery).
		Find(&resp.Permissions).Error; err != nil {
		return nil, err
	}

	return resp, nil
}
