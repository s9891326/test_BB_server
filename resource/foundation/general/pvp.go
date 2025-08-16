package general

import (
	"gorm.io/gorm"
	pb "proto/platform/go"
)

// PvpRecommendBlindBox PVP推薦盲盒主體
type PvpRecommendBlindBox struct {
	gorm.Model
	// 前台會根據用戶當前金額來推薦對應的盲盒組合，-1為無上限
	MinAmount       int                   `gorm:"column:min_amount;default:0;comment:min amount with user"`
	MaxAmount       int                   `gorm:"column:max_amount;default:0;comment:max amount with user"`
	WinCond         pb.PvPWinCondition    `gorm:"column:win_condition;comment:game win condition"`
	ParticipantMode pb.PvpParticipantMode `gorm:"column:participant_mode;comment:participant mode"`
}

// PvpRecommendBlindBoxItem PVP推薦盲盒與盲盒1對多關係
type PvpRecommendBlindBoxItem struct {
	PvpRecommendBlindBoxId uint `gorm:"column:pvp_recommend_blind_box_id;primaryKey;comment:pvp recommend blind box id"`
	BlindBoxId             uint `gorm:"column:blind_box_id;primaryKey;comment:blind box id"`
	Quantity               uint `gorm:"column:quantity;default:0;comment:quantity"`
}

func (PvpRecommendBlindBox) TableName() string {
	return "data_pvp_recommend_blind_box"
}

func (PvpRecommendBlindBoxItem) TableName() string {
	return "data_pvp_recommend_blind_box_item"
}
