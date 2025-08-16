package general

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	OrderUUid   string          `gorm:"index;type:varchar"`
	PlayerId    uint            `gorm:"index"`
	GameId      uint            `gorm:"index"`
	RoomId      uint            `gorm:"index"`
	RoundId     uint            `gorm:"index"`
	RoundUUid   string          `gorm:"index;type:varchar"`
	IdxNumber   string          `gorm:"index;type:varchar"` //隨機4位數字 會大量重複
	Amount      decimal.Decimal `gorm:"type:decimal(10,3)"`
	ValidAmount decimal.Decimal `gorm:"type:decimal(10,3)"`
	Win         decimal.Decimal `gorm:"type:decimal(10,3)"`
	Currency    string          `gorm:"index;type:varchar"`
	// 結算時間
	SettlementAt int64
	BetDetail    string
	RoomDetail   string
	RoundDetail  string
	Status       OrderStatus
}
type OrderStatus int

const (
	OrderStatusUnsettled OrderStatus = iota
	OrderStatusSettled
)

func (Order) TableName() string {
	return "sys_data_player_order"
}
