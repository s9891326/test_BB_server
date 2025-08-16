package backend

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/maintenancesync"
	platform_proto "proto/platform/go"
)

// SetSiteSetting implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) SetSiteSetting(_ context.Context, req *platform_proto.LogicSiteSetting) (
	*platform_proto.Empty, error) {
	if req.Req == nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}

	updates := map[string]any{}

	if req.Req.GetAdminLoginTotpEnable() != platform_proto.ActionType_ACTION_TYPE_UNDEFINED {
		updates["login_totp_enable"] = req.Req.GetAdminLoginTotpEnable() == platform_proto.ActionType_ACTION_TYPE_ADD
	}

	if req.Req.GetCurrentStatus() != platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_UNKNOWN {
		status := req.Req.GetCurrentStatus()
		updates["maintenance_status"] = status
		if err := maintenancesync.PushSyncStatus(req.Req.GetCurrentStatus()); err != nil {
			return nil, err
		}

	}

	if err := dbutil.DB.Model(general.SysSiteSetting{}).
		Where("true").
		Updates(updates).Error; err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}
