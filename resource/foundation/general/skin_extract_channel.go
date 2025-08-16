package general

import (
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// SkinExtractChannel 皮膚提取渠道
type SkinExtractChannel struct {
	gorm.Model
	Name   string `gorm:"column:name;type:varchar(255);comment:name"`
	Enable bool   `gorm:"column:enable;default:false;comment:enable"` // 是否啟用(true:啟用、false:停用)
	Sort   uint   `gorm:"column:sort;index;comment:sort"`
}

func (SkinExtractChannel) TableName() string {
	return "data_skin_extract_channel"
}

// QuoteRuleJSON 報價規則內容json定義
type QuoteRuleJSON struct {
	Field     string `json:"field"`
	Condition string `json:"condition"`
	Value     int32  `json:"value"`
}

// ExtractQuoteRule 提取報價規則
type ExtractQuoteRule struct {
	gorm.Model
	Rule datatypes.JSON `gorm:"column:rule;type:json;comment:rule"`
}

func (ExtractQuoteRule) TableName() string {
	return "data_extract_quote_rule"
}
