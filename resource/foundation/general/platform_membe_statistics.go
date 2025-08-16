package general

import "github.com/shopspring/decimal"

type PlatformMemberStatistics struct {
	MemberId       MemberId        `gorm:"column:member_id;primarykey;comment:會員ID;primarykey"`
	Level          int32           `gorm:"column:level;default:1;type:int4;index;comment:level"`
	LevelExp       decimal.Decimal `gorm:"column:level_exp;default:0;type:decimal(14,2);comment:level exp"`
	Consumption    decimal.Decimal `gorm:"column:consumption;not null;default:0;type:decimal(14,2)"`     // 總消費額
	ConsumptionBox decimal.Decimal `gorm:"column:consumption_box;not null;default:0;type:decimal(14,2)"` // 用於開箱的消費額
	Deposit        decimal.Decimal `gorm:"column:deposit;not null;default:0;type:decimal(14,2)"`         // 統計存款
}

func (PlatformMemberStatistics) TableName() string {
	return "data_members_statistics"
}
