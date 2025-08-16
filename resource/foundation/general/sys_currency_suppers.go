package general

import "gorm.io/gorm"

const CurrencyBullet = "BULLET" // 子彈(內部貨幣代號)
var AllCurrency = []string{CurrencyBullet}

// SysCurrencySupport 表示當前支援那些幣種
type SysCurrencySupport struct {
	gorm.Model
	Currency     string `gorm:"type:varchar;primarykey"`
	Operator     AdminId
	Enable       bool `gorm:"default:true"`
	OperatorTime int64
}

func (SysCurrencySupport) TableName() string {
	return "sys_currency_support"
}
