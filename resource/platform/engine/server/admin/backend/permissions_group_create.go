package backend

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

// PermissionsGroupCreate implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) PermissionsGroupCreate(ctx context.Context, req *platform_proto.LogicPermissionsGroupCreateReq) (*platform_proto.Empty, error) {
	if req.Req == nil || req.Req.GetGroupName() == "" {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}
	newGroup := general.PermissionGroup{
		Name: req.Req.GetGroupName(),
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(newGroup).Create(&newGroup).Error; err != nil {
			return err
		}

		if err := tx.Exec(`INSERT INTO ? ?`,
			gorm.Expr(general.PermissionGroupAdminCombo{}.TableName()),
			gorm.Expr("select id admin_id,? group_id from data_admin_auth where account in (?)", newGroup.ID, req.Req.GetAdminName()),
		).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}
