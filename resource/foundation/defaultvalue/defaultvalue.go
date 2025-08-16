package defaultvalue

import (
	"foundation"
	"foundation/general"
	"time"

	"gitlab.com/am0314/gfig"
	"gorm.io/gorm"
)

/*
此包主要用於定義一些預設值，這些預設值會在系統啟動時被使用
例如預設的管理員帳號密碼 方便其他服務要調用特定權限身分時使用

注意這些初始化的設定只有在初次啟動時有效，初次啟動以後再設定就沒有意義了
*/

type conf struct {
	RootAccount       string `gfig:"DEFAULT_ROOT_ACCOUNT"`
	RootPassword      string `gfig:"DEFAULT_ROOT_PASSWORD"`
	FrontCallAccount  string `gfig:"DEFAULT_FRONT_CALL_ACCOUNT"`
	FrontCallPassword string `gfig:"DEFAULT_FRONT_CALL_PASSWORD"`
	GroupName         string `gfig:"GROUP_NAME"`
}

var (
	config conf
	Root   *general.AdminMemberAuth
	// 當從前端調用admin grpc api時，會使用這個帳號來驗證權限
	FrontCall   *general.AdminMemberAuth
	MemberGroup *general.MemberGroup
)

func init() {
	var err error
	config, err = gfig.ConfigInitExport(conf{
		RootAccount:       "root",
		RootPassword:      "CyberneticVoyageThroughDigitalRealms",
		FrontCallAccount:  "frontcall",
		FrontCallPassword: "ZUTOMAYOMusicGalaxy2025Quest",
		GroupName:         "all_player",
	})

	if err != nil {
		panic(err)
	}

	Root = &general.AdminMemberAuth{
		Model: gorm.Model{
			ID:        1,
			CreatedAt: time.Now(),
		},
		Account:  config.RootAccount,
		Password: foundation.BPassword(config.RootPassword),
	}
	// 當從前端調用admin grpc api時，會使用這個帳號來驗證權限
	FrontCall = &general.AdminMemberAuth{
		Model: gorm.Model{
			ID:        2,
			CreatedAt: time.Now(),
		},
		Account:  config.FrontCallAccount,
		Password: foundation.BPassword(config.FrontCallPassword),
	}
	MemberGroup = &general.MemberGroup{
		Model: gorm.Model{
			ID:        1,
			CreatedAt: time.Now(),
		},
		Name:        config.GroupName,
		Description: "所有玩家的預設群組",
	}
}
