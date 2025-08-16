package general

import (
	"foundation/datautil"
	"gorm.io/gorm"
)

type PlatformMemberInventorySkin struct {
	gorm.Model
	MemberId MemberId `gorm:"column:member_id;index;not null;comment:member id"`
	UID
	SkinId    uint            `gorm:"column:skin_id;index;comment:skin id"`
	OpenLogId uint            `gorm:"column:open_log_id;comment:open log id"`
	ExLogId   uint            `gorm:"column:ex_log_id;comment:exchange log id"`
	Tags      datautil.IArray `gorm:"column:tags;index;comment:tags"` // 區分物品是否由升級
}

func (PlatformMemberInventorySkin) TableName() string {
	return "data_member_inventory_skin"
}
