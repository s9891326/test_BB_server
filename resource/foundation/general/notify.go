package general

import (
	"foundation/datautil"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"time"
)

// Notify 通知
type Notify struct {
	gorm.Model
	Title     string          `gorm:"column:title;type:varchar(255);comment:title"`
	Content   string          `gorm:"column:content;type:text;comment:content"`
	MemberIds datautil.UArray `gorm:"column:member_ids;type:int8[];comment:member_ids"`
	GroupIds  datautil.UArray `gorm:"column:group_ids;type:int8[];comment:group_ids"`
	At        time.Time       `gorm:"column:at;not null;index;comment:at"`
	Status    pb.NotifyStatus `gorm:"column:status;type:int;default:1;comment:status"` // 1:未發送 2:已發送
}

func (Notify) TableName() string {
	return "data_notify"
}
