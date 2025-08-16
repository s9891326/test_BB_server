package general

import (
	"gorm.io/gorm"
	platform_proto "proto/platform/go"
)

// Permission 權限主體
type Permission struct {
	gorm.Model
	PermissionID platform_proto.AdminPermission `gorm:"column:permission_id;primaryKey;comment:permission id"`
	Sorting      float64                        `gorm:"column:sorting;primaryKey;default:0;comment:permission sorting"`
	Name         string                         `gorm:"column:name;type:varchar(255);unique;index;comment:permission name"`
}

// PermissionRouter 權限路由
type PermissionRouter struct {
	gorm.Model
	Router string `gorm:"column:router;primaryKey;comment:permission router"`
}

// PermissionCombo 權限與路由的多對多關聯
type PermissionCombo struct {
	PermissionId platform_proto.AdminPermission `gorm:"column:permission_id;primaryKey;comment:permission id"`
	RouterId     uint                           `gorm:"column:router_id;primaryKey;comment:router id"`
}

func (Permission) TableName() string {
	return "data_admin_permission"
}

func (PermissionCombo) TableName() string {
	return "data_admin_permission_router_combo"
}

func (PermissionRouter) TableName() string {
	return "data_admin_permission_router"
}
