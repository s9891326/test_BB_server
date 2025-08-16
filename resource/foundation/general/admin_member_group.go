package general

import "gorm.io/gorm"

type MemberGroup struct {
	gorm.Model
	Name        string `gorm:"column:name;type:varchar;unique;index;comment:group name"`
	Description string `gorm:"column:description;type:varchar;comment:group description"`
}

func (MemberGroup) TableName() string {
	return "data_member_group"
}

type MemberGroupCombo struct {
	GroupId  int32    `gorm:"column:group_id;primaryKey;comment:group id"`
	MemberId MemberId `gorm:"column:member_id;primaryKey;comment:member id"`
}

func (MemberGroupCombo) TableName() string {
	return "data_member_group_combo"
}
