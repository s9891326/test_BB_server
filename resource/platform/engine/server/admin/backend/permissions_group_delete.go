package backend

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

// PermissionsGroupDelete implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) PermissionsGroupDelete(ctx context.Context, req *platform_proto.LogicIdReq) (
	*platform_proto.Empty, error) {

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id=?", req.Req.Id).Delete(&general.PermissionGroup{}).Error; err != nil {
			return err
		}

		if err := tx.Where("group_id=?", req.Req.Id).Delete(&general.PermissionGroupItem{}).Error; err != nil {
			return err
		}

		if err := tx.Where("group_id=?", req.Req.Id).Delete(&general.PermissionGroupAdminCombo{}).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}
