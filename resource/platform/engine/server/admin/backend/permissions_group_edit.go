package backend

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

// PermissionsGroupEdit implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) PermissionsGroupEdit(ctx context.Context, req *platform_proto.LogicPermissionsGroupEditReq) (
	*platform_proto.Empty, error) {

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(general.PermissionGroupAdminCombo{}).
			Where("group_id = ?", req.Req.GetGroupId()).
			Delete(general.PermissionGroupAdminCombo{}).Error; err != nil {
			return err
		}

		if err := tx.Exec(`INSERT INTO ? ?`,
			gorm.Expr(general.PermissionGroupAdminCombo{}.TableName()),
			gorm.Expr("select id admin_id,? group_id from data_admin_auth where account in (?)", req.Req.GetGroupId(), req.Req.GetAdminName()),
		).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			},
		}, nil
	}

	return &platform_proto.Empty{}, nil
}
