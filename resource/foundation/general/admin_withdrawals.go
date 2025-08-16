package general

import "github.com/shopspring/decimal"

// 管理代理提款狀態
type AdminWithdrawals struct {
	AdminId          AdminId         `gorm:"column:admin_id;primarykey;comment:会员ID"`
	Withdrawable     decimal.Decimal `gorm:"type:decimal(18,9);comment:可提现金额"`
	WithdrawableNeed decimal.Decimal `gorm:"type:decimal(18,9);comment:提现需求"`
}

func (AdminWithdrawals) TableName() string {
	return "data_member_withdrawals"
}
