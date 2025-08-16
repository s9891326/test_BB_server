package general

import (
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

// PermissionGroup 權限群組
type PermissionGroup struct {
	gorm.Model
	Name string `gorm:"column:name;type:varchar;unique;index;comment:permission group name"`
}

// PermissionGroupItem 權限群組與權限的一對多關聯
type PermissionGroupItem struct {
	GroupId      uint                           `gorm:"column:group_id;primaryKey;comment:group id"`
	PermissionId platform_proto.AdminPermission `gorm:"column:permission_id;primaryKey;comment:permission id"`
}

// PermissionGroupAdminCombo 管理員與權限群組的多對多關聯
type PermissionGroupAdminCombo struct {
	AdminId AdminId `gorm:"column:admin_id;primaryKey;comment:admin id"`
	GroupId uint    `gorm:"column:group_id;primaryKey;comment:group id"`
}

func (PermissionGroupAdminCombo) TableName() string {
	return "data_admin_permission_group_admin_combo"
}

func (PermissionGroup) TableName() string {
	return "data_admin_permission_group"
}

func (PermissionGroupItem) TableName() string {
	return "data_admin_permission_group_item"
}
