package general

import (
	"gorm.io/gorm"
)

type MigrateHistory struct {
	gorm.Model
	// Number 建議使用撰寫當下的unix 避免重複而不執行
	Number      int64                   `gorm:"column:number;index;comment:migration number , Writing time"`
	Name        string                  `gorm:"column:name;type:varchar;comment:migration name"`
	Description string                  `gorm:"column:description;type:varchar;comment:migration description"`
	DoMigrate   func(db *gorm.DB) error `gorm:"-"`
}

func (MigrateHistory) TableName() string {
	return "sys_migration_history"
}
