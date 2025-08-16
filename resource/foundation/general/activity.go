package general

import (
	"foundation/datautil"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"time"
)

// Activity 活動主體
// 創建流程: Activity → ActivityTopUpReward
type Activity struct {
	gorm.Model
	Name            string               `gorm:"column:name;type:varchar(255);not null;comment:name"`
	Type            pb.ActivityType      `gorm:"column:type;index;not null;comment:type"`
	StartAt         time.Time            `gorm:"column:start_at;not null;comment:start at"`
	EndAt           time.Time            `gorm:"column:end_at;comment:end at"`
	PageTab         string               `gorm:"column:page_tab;comment:page tab"` // 代號
	DescCN          string               `gorm:"column:desc_cn;type:text;comment:description cn with html"`
	DescEN          string               `gorm:"column:desc_en;type:text;comment:description en with html"`
	IsShowCountdown bool                 `gorm:"column:is_show_countdown;default:false;comment:show count down"` // 是否顯示倒計時
	IsClose         bool                 `gorm:"column:is_close;default:false;comment:activity is close"`        // 是否已關閉
	Sort            uint                 `gorm:"column:sort;not null;comment:sort"`
	LimitType       pb.ActivityLimitType `gorm:"column:limit_type;comment:limit type"`
	Frequency       int32                `gorm:"column:frequency;default:0;comment:limit frequency"`
	TopUpRewardIds  datautil.IArray      `gorm:"column:top_up_reward_ids;type:int8[];not null;comment:top up reward ids"`
}

// ActivityTopUpReward 儲值獎勵
type ActivityTopUpReward struct {
	gorm.Model
	Threshold int `gorm:"column:threshold;not null;comment:threshold"`
	Reward    int `gorm:"column:reward;not null;comment:reward"`
}

func (Activity) TableName() string {
	return "data_activity"
}

func (ActivityTopUpReward) TableName() string {
	return "data_activity_top_up_reward"
}
