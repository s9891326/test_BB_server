package general

import (
	"time"

	"gorm.io/gorm"
)

type UID struct {
	UUID string `gorm:"column:uuid;unique;type:varchar;index;not null;comment:uuid;default:gen_random_uuid()"`
}

type Number12 struct {
	Number string `gorm:"column:number;unique;type:char(12);index;not null;comment:member ident number;default:lpad((floor(random() * 1000000000000))::char(12), 12, '0')"`
}

// CModel gorm.Model的替代結構 CreatedAt為索引
type CModel struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"column:created_at;index"`
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
