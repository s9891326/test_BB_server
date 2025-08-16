package general

import (
	platform_proto "proto/platform/go"
)

type SysSiteSetting struct {
	LoginTotpEnable   bool                                  `gorm:"default:false;comment:login totp"`
	MaintenanceStatus platform_proto.MaintenanceOperateType `gorm:"default:1;comment:maintenance status"`
}

func (SysSiteSetting) TableName() string {
	return "sys_site_setting"
}
