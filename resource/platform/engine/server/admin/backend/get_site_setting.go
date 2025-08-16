package backend

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
)

// GetSiteSetting implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) GetSiteSetting(context.Context, *platform_proto.LogicEmptyReq) (*platform_proto.AdminSiteSetting, error) {
	siteSetting := general.SysSiteSetting{}
	if err := dbutil.DB.Model(siteSetting).First(&siteSetting).Error; err != nil {
		return nil, err
	}

	adminLoginTotpEnable := platform_proto.ActionType_ACTION_TYPE_REMOVE
	if siteSetting.LoginTotpEnable {
		adminLoginTotpEnable = platform_proto.ActionType_ACTION_TYPE_ADD
	}
	res := &platform_proto.AdminSiteSetting{
		AdminLoginTotpEnable: &adminLoginTotpEnable,
		CurrentStatus:        &siteSetting.MaintenanceStatus,
	}

	return res, nil
}
