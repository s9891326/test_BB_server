package config

import (
	"fmt"
	"foundation/config"

	"gitlab.com/am0314/gfig"
)

type cache struct {
	conf
	AzureBlobAccessKey string
}

var Cache cache

type conf struct {
	ReceiverHost string `gfig:"REVICE_HOST"`
	Port         string `gfig:"PORT"`
	TestEnable   bool   `gfig:"TEST_ENABLE"`
	WsPath       string `gfig:"WS_PATH"`
	// OpenidCallback 應導到OpenidCallback的url
	OpenidCallbackUrl         string `gfig:"OPENID_CALLBACK_URL"`          // 應該要是domain(或ip:port)/api/user/auth/link/steam/callback 或有調整的話
	HostName                  string `gfig:"HOST_NAME"`                    // 這個是用來做steam的openid的callback的url的host name 應該要是domain或ip:port
	SteamApiKey               string `gfig:"STEAM_API_KEY"`                // steam的api key
	FiqhPaymentNotifyURL      string `gfig:"FIQH_PAYMENT_NOTIFY_URL"`      // FIQH支付異布通知URL
	SanHuoHuoPaymentNotifyURL string `gfig:"SANHUOHUO_PAYMENT_NOTIFY_URL"` // Sanhuohuo支付異布通知URL
	AzureSASToken             string `gfig:"AZURE_SAS_TOKEN"`
	AzureBlobUrl              string `gfig:"AZURE_BLOB_URL"`
	AzureImgAccessPrefix      string `gfig:"AZURE_IMG_ACCESS_PREFIX"` // 用來取得img路由的設定
	Mode                      string `gfig:"MODE"`                    // dev、uat、prod
	FrontendURL               string `gfig:"FRONTEND_URL"`            // 前台網址
	UtcOffset                 int    `gfig:"UTC_OFFSET"`
}

func init() {
	var err error
	if Cache.conf, err = gfig.ConfigInitExport(conf{
		Mode:        config.DEV,
		FrontendURL: "https://dev.blindboxdevelopment.click/zh-CN",
	}); err != nil {
		panic(err)
	}
	Cache.AzureBlobAccessKey = fmt.Sprintf("%s?%s", Cache.conf.AzureBlobUrl, Cache.conf.AzureSASToken)
}
