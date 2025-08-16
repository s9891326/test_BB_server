package general

import "gorm.io/gorm"

// PaymentChannel 入金管理(支付渠道)
type PaymentChannel struct {
	gorm.Model
	Name   string `gorm:"column:name;type:varchar(255);comment:name"`
	Enable bool   `gorm:"column:enable;default:false;comment:enable"` // 是否啟用(true:啟用、false:停用)
	Sort   uint   `gorm:"column:sort;index;comment:sort"`
}

func (PaymentChannel) TableName() string {
	return "data_payment_channel"
}
