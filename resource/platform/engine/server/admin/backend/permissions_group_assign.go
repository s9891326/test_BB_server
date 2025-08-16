package backend

import (
	"context"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/activecatch"
	"gorm.io/gorm"
	platform_proto "proto/platform/go"
)

// PermissionsGroupAssign implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) PermissionsGroupAssign(ctx context.Context, req *platform_proto.LogicPermissionsGroupAssignReq) (
	*platform_proto.Empty, error) {
	if req.Req == nil || req.Req.GetGroupId() == 0 {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}
	for _, v := range req.Req.GetPermissions() {
		if _, exist := platform_proto.AdminPermission_name[int32(v)]; !exist {
			return &platform_proto.Empty{
				Data: &platform_proto.Response{
					ErrorCode: platform_proto.ErrorCode_ERRORCODE_MEMBER_SITE_PERMISSION_NOT_EXIST,
				},
			}, nil
		}
	}
	groupIdCount := new(int64)
	if err := dbutil.DB.
		Model(general.PermissionGroup{}).
		Where("id=?", req.Req.GetGroupId()).
		Count(groupIdCount).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			},
		}, nil
	}
	if *groupIdCount == 0 {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_ID_NOT_EXIST,
			},
		}, nil
	}
	permItems := make([]general.PermissionGroupItem, len(req.Req.GetPermissions()))
	for k, v := range req.Req.GetPermissions() {
		permItems[k] = general.PermissionGroupItem{GroupId: uint(req.Req.GetGroupId()), PermissionId: v}
	}
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("group_id=?", req.Req.GetGroupId()).
			Delete(&general.PermissionGroupItem{}).Error; err != nil {
			return err
		}
		return tx.Model(general.PermissionGroupItem{}).Create(permItems).Error
	}); err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			},
		}, nil
	}

	// 權限指派完成後，透過Redis通知所有logic服務進行記憶體快取權限更新
	var adminIds []general.AdminId
	if err := dbutil.DB.Model(general.PermissionGroupAdminCombo{}).
		Where("group_id=?", req.Req.GetGroupId()).
		Select("admin_id").
		Find(&adminIds).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			},
		}, nil
	}

	var router []string
	if err := dbutil.DB.Table(general.PermissionCombo{}.TableName()+" dpc").
		Select("dpr.router ").
		Where("dpc.permission_id IN (?)", req.Req.GetPermissions()).
		Joins(fmt.Sprintf("left join %s dpr on dpc.router_id = dpr.id", general.PermissionRouter{}.TableName())).
		Find(&router).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			},
		}, nil
	}

	for _, adminId := range adminIds {
		if err := activecatch.JwtAdminActiveUpdateRouter(adminId, router); err != nil {
			return &platform_proto.Empty{
				Data: &platform_proto.Response{
					ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
				},
			}, nil
		}
	}

	return &platform_proto.Empty{}, nil
}
