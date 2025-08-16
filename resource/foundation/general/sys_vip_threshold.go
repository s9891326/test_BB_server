package general

import "github.com/shopspring/decimal"

// 這個模型並不參與table初始化 目前預計是不會變動 若有其他需求再考慮怎麼處理
type PlatformLevelThreshold struct {
	Level             int32           `gorm:"column:level;primarykey;not null;comment:level"`
	LevelExpThreshold decimal.Decimal `gorm:"column:exp_threshold;type:decimal(14,2);not null;comment:threshold"`
	LevelExpTotal     decimal.Decimal `gorm:"column:exp_total;type:decimal(14,2);not null;comment:total_threshold"`
}

func (PlatformLevelThreshold) TableName() string {
	return "data_platform_level_threshold"
}
