package general

import (
	"foundation"

	"github.com/shopspring/decimal"
)

type PlatformMemberBalance struct {
	MemberId MemberId        `gorm:"column:member_id;primarykey"`
	Currency string          `gorm:"column:currency;primarykey;type:varchar;index;comment:幣種"`
	Balance  decimal.Decimal `gorm:"column:balance;type:decimal(10,2)"` // 每條資料的餘額
}

func (PlatformMemberBalance) TableName() string {
	return "data_members_wallet" // 一個玩家可能會有多幣種的資料 這個表名表示每個餘額的總集合 所以table name是wallet 而單條資料記錄餘額的欄位是balance
}

type PlatformMemberBalanceSub struct {
	Currency string          `gorm:"column:currency;primarykey;type:varchar;index;comment:幣種"`
	Balance  decimal.Decimal `gorm:"column:balance;type:decimal(18,2)"` // 每條資料的餘額
}

func ToPlatformMemberBalanceSub(balance []PlatformMemberBalance) []PlatformMemberBalanceSub {
	res := make([]PlatformMemberBalanceSub, len(balance))
	for k := range res {
		res[k].Balance = balance[k].Balance
		res[k].Currency = balance[k].Currency
	}
	return res
}

func ToPlatformMemberBalanceSubJosnString(balance []PlatformMemberBalance) string {
	return foundation.JsonString(ToPlatformMemberBalanceSub(balance))
}
