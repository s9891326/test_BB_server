package dbutil

import (
	"fmt"
	"foundation"

	"gitlab.com/am0314/gfig"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"
)

var DB *gorm.DB

var DbConfiguration DBConfig

type DBConfig struct {
	Host     string `gfig:"DB_HOST"`
	User     string `gfig:"DB_USER"`
	Password string `gfig:"DB_PASSWORD"`
	DBName   string `gfig:"DB_NAME"`
	Port     string `gfig:"DB_PORT"`
	SSLMode  string `gfig:"DB_SSLMODE"`
	TimeZone string `gfig:"DB_TIMEZONE"`
}

func DBInit(comparison map[string]string) {
	conf, err := gfig.ConfigInitExport(DbConfiguration)
	if err != nil {
		foundation.Panic("RedisInit", "Failed to init redis", err)
	}

	connectionString := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s",
		conf.Host,
		conf.User,
		conf.Password,
		conf.DBName,
		conf.Port,
		conf.SSLMode,
		conf.TimeZone)
	DB, err = gorm.Open(postgres.Open(connectionString), &gorm.Config{
		SkipDefaultTransaction: true,
		// Logger:                 foundation.GormLogger,
	})

	if err != nil {
		panic(err)
	}
}

// CountExist 帶入的gorm不需要加上count 會輸出該條件查詢是否存在
func CountExist(db *gorm.DB) (bool, error) {
	count := new(int64)
	if err := db.
		Count(count).Error; err != nil {
		return false, err
	}
	return *count > 0, nil
}
