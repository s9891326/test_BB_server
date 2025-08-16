package main

import (
	"foundation"
	"foundation/dbutil"
	"foundation/redisutil"
	"foundation/redisutil/maintenancesync"
	"foundation/redisutil/synchan/synctopic"
	"front/api"
	"front/config"
	"github.com/gin-gonic/gin"
	"time"
)

func main() {
	time.Local = time.FixedZone("", config.Cache.UtcOffset*60*60)
	redisutil.RedisInit(nil, 0)
	dbutil.DBInit(nil)
	dbutil.DB = dbutil.DB.Debug()
	synctopic.SynctopicInit()

	root := gin.Default()
	root.Use(foundation.RecoveryWithTG())

	runner := root.Group("", maintenancesync.GinMiddleware)

	runner.GET("api/user/auth/steam/link", api.SteamOpenidLink)
	runner.GET("api/user/auth/steam/login", api.SteamLogin)
	//runner.POST("api/user/auth/account/register", api.RegisterAccount)
	//runner.POST("api/user/auth/account/register/send_two_step", api.UserRegisterSendTwoStep)
	runner.POST("api/user/auth/account/login", api.LoginAccount)
	runner.GET("api/user/auth/account/login/otp", api.LoginAccountGetOtp)
	runner.POST("api/user/auth/account/login/send_two_step", api.UserLoginSendTwoStep)
	//runner.POST("api/user/auth/account/forget/reset", api.LoginPasswordReset)
	//runner.POST("api/user/auth/account/forget/send_two_step", api.UserLoginForgetSendTwoStep)
	runner.POST("api/user/third-party-pay/fiqh/order/callback", api.ThirdPartyPayFiqhCallback)
	runner.POST("api/user/third-party-pay/san-huo-huo/order/callback", api.ThirdPartyPaySanHuoHuoCallback)
	runner.POST("api/user/halo-skin/callback", api.HaloSkinCallback) // haloSkin 提取API callback

	authGroup := runner.Group("", api.JwtAuthMiddlewares)

	authGroup.GET("api/user/inventory/skin/list", api.GetInventorySkinList)
	authGroup.POST("api/user/inventory/skin/sell", api.SellInventorySkin)
	authGroup.POST("api/user/inventory/skin/upgrade", api.SkinUpgrade)
	authGroup.POST("api/user/inventory/skin/exchange", api.SkinExchange)

	authGroup.POST("api/user/skin/extract", api.SkinExtract)
	authGroup.GET("api/user/skin/extract/record", api.SkinExtractRecord)

	authGroup.GET("api/user/pvp/history/list", api.PvpHistoryList)

	authGroup.GET("api/user/upgrade/list", api.GetUpgradeList)

	root.Run(config.Cache.ReceiverHost + ":" + config.Cache.Port)
}

func TODO(c *gin.Context) {
	foundation.SuccessEmpty(c)
}
