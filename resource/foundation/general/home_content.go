package general

import (
	"foundation/datautil"
	"gorm.io/gorm"
	pb "proto/platform/go"
)

// HomeBanner 首頁輪播
type HomeBanner struct {
	gorm.Model
	Url         string                `gorm:"column:url;type:varchar(255);comment:url"`
	Category    pb.HomeBannerCategory `gorm:"column:category;not null;comment:category"`
	Description string                `gorm:"column:description;type:varchar(255);comment:description"`
	Relation    string                `gorm:"column:relation;type:varchar(255);comment:relation"`
	ActivityId  uint                  `gorm:"column:activity_id;index;comment:activity_id"`
	Sort        uint                  `gorm:"column:sort;index;comment:sort"`
}

// HomeCustom 首頁訂製
type HomeCustom struct {
	gorm.Model
	Type        pb.HomeCustomType `gorm:"column:type;not null;comment:type"`
	Description string            `gorm:"column:description;type:varchar(255);comment:description"`
	Name        string            `gorm:"column:name;type:varchar(255);comment:category name"`
	Relation    string            `gorm:"column:relation;type:varchar(255);comment:banner relation"`
	Url         string            `gorm:"column:url;type:varchar(255);comment:banner url"`
	Sort        uint              `gorm:"column:sort;index;comment:sort"`
	BlindBoxIds datautil.UArray   `gorm:"column:blind_box_ids;type:int8[];index;comment:tags"`
}

func (HomeBanner) TableName() string {
	return "data_home_banner"
}

func (HomeCustom) TableName() string {
	return "data_home_custom"
}
