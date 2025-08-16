package config

import (
	"fmt"
	"foundation/config"
	"gitlab.com/am0314/gfig"
	"time"
)

type cache struct {
	conf
	JWTExpireTime time.Duration
}

var Cache cache

type conf struct {
	ReceiverHost      string `gfig:"REVICE_HOST"`
	Port              string `gfig:"PORT"`
	WsPath            string `gfig:"WS_PATH"`
	PlatformLogicHost string `gfig:"PLATFORM_LOGIC_HOST"`
	TestEnable        bool   `gfig:"TEST_ENABLE"`
	RunMockData       bool   `gfig:"RUN_MOCK_DATA"`
	UtcOffset         int    `gfig:"UTC_OFFSET"`
	// XPSymbol 經驗值倍率符號 表示消費額和經驗加成的關係 如果每 每0.5元+1XP 則為*2 每35元+1XP 則為/35
	//
	// 初始化後會替代為 level_exp+(?::float%s) 格式
	XPSymbol string `gfig:"XP_SYMBOL"`
	Mode     string `gfig:"MODE"` // dev、uat、prod
	TGBotKey string `gfig:"TGBOT_KEY"`
}

func init() {
	var err error
	if Cache.conf, err = gfig.ConfigInitExport(conf{
		XPSymbol: "/35",
		TGBotKey: "",
		Mode:     config.DEV,
	}); err != nil {
		panic(err)
	}
	Cache.JWTExpireTime = 24 * time.Hour
	Cache.XPSymbol = fmt.Sprintf("level_exp+(?::float%s)", Cache.XPSymbol)
}
