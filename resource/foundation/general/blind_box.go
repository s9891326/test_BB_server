package general

import (
	"foundation/datautil"
	pb "proto/platform/go"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// BlindBoxImage 盲盒icon
type BlindBoxImage struct {
	gorm.Model
	Name string `gorm:"column:name;type:varchar(255);comment:name"`
	Url  string `gorm:"column:url;type:varchar(255);comment:url"`
}

// BlindBoxSkin 盲盒皮膚(一個皮膚只會有一個品質跟多個磨損程度，同一個群組內不能有相同的磨損程度)
type BlindBoxSkin struct {
	gorm.Model
	UID
	Number      int32                     `gorm:"column:number;unique;index;not null;comment:number"`
	Name        string                    `gorm:"column:name;type:varchar(255);index;not null;comment:name"`
	ImageId     uint                      `gorm:"column:image_id;not null;index;comment:blind box image id"`
	Quality     pb.BlindBoxSkinQuality    `gorm:"column:quality;index;not null;comment:quality;"` // 品質
	DescCN      string                    `gorm:"column:desc_cn;type:varchar(255);not null;comment:desc_cn"`
	ProductName string                    `gorm:"column:product_name;type:varchar(255);not null;comment:product_name"` // 對應供應商的名稱
	Price       decimal.Decimal           `gorm:"column:price;type:decimal(18,2);not null;comment:price"`
	Currency    string                    `gorm:"column:currency;type:varchar(255);not null;comment:currency"`
	WearDegree  pb.BlindBoxSkinWearDegree `gorm:"column:wear_degree;index;not null;comment:wear_degree"` // 磨損程度
	GroupId     int                       `gorm:"column:group_id;not null;default:0;comment:group"`      // 表示物品屬於哪個群組
}

// BlindBox 盲盒(一個盲盒只會有一個機率群組)
type BlindBox struct {
	gorm.Model
	UID
	Number       int32           `gorm:"column:number;unique;index;not null;comment:number"`
	NameCN       string          `gorm:"column:name_cn;type:varchar(255);index;comment:name_cn"`
	NameEN       string          `gorm:"column:name_en;type:varchar(255);comment:name_en"`
	ImageId      uint            `gorm:"column:image_id;not null;index;comment:blind box image id"`
	HoverImageId uint            `gorm:"column:hover_image_id;not null;index;comment:blind box hover image id"`
	ProbId       uint            `gorm:"column:prob_id;not null;index;comment:blind box prob id"`
	Price        decimal.Decimal `gorm:"column:price;type:decimal(18,2);not null;comment:price"`
	Currency     string          `gorm:"column:currency;type:varchar(255);not null;comment:currency"`
	Tags         datautil.UArray `gorm:"column:tags;type:int8[];index;comment:tags"`
}

// BlindBoxProb 盲盒機率群組(一個機率群組可以給多個盲盒使用)
type BlindBoxProb struct {
	ID          uint            `gorm:"column:id;primaryKey;comment:id"`
	Number      int32           `gorm:"column:number;unique;index;not null;comment:number"`
	Description string          `gorm:"column:description;type:varchar(255);comment:description"`
	SkinProbIds datautil.UArray `gorm:"column:skin_prob_ids;type:int8[];index;comment:skin_prob_id"`
}

// BlindBoxSkinProb 皮膚的掉落機率
type BlindBoxSkinProb struct {
	gorm.Model
	SkinId int32 `gorm:"column:skin_id;not null;index;comment:blind box skin id"`
	Weight int32 `gorm:"column:weight;not null;comment:weight"`
}

func (BlindBoxImage) TableName() string {
	return "data_blind_box_image"
}

func (BlindBoxSkin) TableName() string {
	return "data_blind_box_skin"
}

func (BlindBox) TableName() string {
	return "data_blind_box"
}

func (BlindBoxProb) TableName() string {
	return "data_blind_box_prob"
}

func (BlindBoxSkinProb) TableName() string {
	return "data_blind_box_skin_prob"
}
