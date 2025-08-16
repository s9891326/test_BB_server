package general

import (
	"gorm.io/gorm"
)

// DailyBox 每日箱子
type DailyBox struct {
	gorm.Model
	Level      uint `gorm:"column:level;index;not null;comment:level"`
	BlindBoxId uint `gorm:"column:blind_box_id;not null;index;comment:blind_box_id"`
	UID
}

func (DailyBox) TableName() string {
	return "data_daily_box"
}
