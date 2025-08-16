package main

import (
	"admin/api"
	"admin/config"
	"foundation"
	"foundation/dbutil"
	"foundation/redisutil"
	"foundation/redisutil/synchan/synctopic"
	"foundation/sitelogger"
	"github.com/gin-gonic/gin"
	"time"
)

func main() {
	time.Local = time.FixedZone("", config.Cache.UtcOffset*60*60)
	redisutil.RedisInit(nil, 0)
	dbutil.DBInit(nil)
	dbutil.DB = dbutil.DB.Debug()

	synctopic.SynctopicInit()
	//synctopic.SkinExtractChannelsSync.ChanReceive(skin_extract.SkinExtractManager.SetChannel)

	root := gin.Default()
	root.Use(foundation.RecoveryWithTG())

	root.POST("api/admin/auth/login", api.Login)
	authGroup := root.Group("", api.JwtAuthMiddlewares)

	authGroup.GET("api/admin/auth/logout", api.Logout)

	// 2.1 會員名單
	authGroup.GET("api/admin/member/list", api.WrapSiteErrorLog(sitelogger.MemberList, api.MemberList))
	authGroup.GET("api/admin/member/detail", api.WrapSiteErrorLog(sitelogger.MemberListDetail, api.MemberListDetail))
	authGroup.POST("api/admin/member/account/delete", api.WrapOperationLog(sitelogger.MemberAccountDelete, api.MemberActionDelete))
	authGroup.POST("api/admin/member/account/create", api.WrapOperationLog(sitelogger.MemberAccountCreate, api.MemberAccountCreation))
	authGroup.GET("api/admin/blind-box/number/config", api.BlindBoxNumberConfig)
	// 資金變動
	authGroup.GET("api/admin/member/upgrade/list", api.WrapSiteErrorLog(sitelogger.MemberUpgradeList, api.MemberUpgradeList))
	authGroup.GET("api/admin/member/exchange/list", api.WrapSiteErrorLog(sitelogger.MemberExchangeList, api.MemberExchangeList))
	authGroup.GET("api/admin/member/sell/list", api.WrapSiteErrorLog(sitelogger.MemberSellList, api.MemberSellList))
	authGroup.GET("api/admin/member/activity/list", api.WrapSiteErrorLog(sitelogger.MemberActivityList, api.MemberActivityList))

	// 2.2 鎖定名單
	authGroup.GET("api/admin/member/block/list", api.WrapSiteErrorLog(sitelogger.MemberBlockList, api.MemberBlockedList))
	authGroup.GET("api/admin/member/block/detail", api.WrapSiteErrorLog(sitelogger.MemberBlockDetail, api.MemberBlockedDetail))
	authGroup.POST("api/admin/member/block/operate", api.WrapOperationLog(sitelogger.MemberBlockOperate, api.MemberBlockOperate))

	// 2.3 開箱紀錄
	authGroup.GET("api/admin/open-box/record/list", api.WrapSiteErrorLog(sitelogger.OpenBoxRecord, api.OpenBoxRecord))

	// 2.4 提取紀錄
	authGroup.GET("api/admin/extract/record/list", api.WrapSiteErrorLog(sitelogger.SkinExtractRecord, api.SkinExtractRecord))

	// 2.5 組別管理
	authGroup.GET("api/admin/member/group/list", api.WrapSiteErrorLog(sitelogger.MemberGroupList, api.MemberGroupList))
	authGroup.GET("api/admin/member/group/detail", api.WrapSiteErrorLog(sitelogger.MemberGroupDetail, api.MemberGroupDetail))
	authGroup.POST("api/admin/member/group/create", api.WrapOperationLog(sitelogger.MemberGroupCreate, api.MemberGroupCreate))
	authGroup.POST("api/admin/member/group/delete", api.WrapOperationLog(sitelogger.MemberGroupDelete, api.MemberGroupDelete))
	authGroup.POST("api/admin/member/group/adjust", api.WrapOperationLog(sitelogger.MemberGroupAdjust, api.MemberGroupAdjust))

	// 3.1 皮膚
	authGroup.GET("api/admin/blind-box/skin/config", api.WrapSiteErrorLog(sitelogger.BlindBoxSkinConfig, api.GetBlindBoxSkinConfig))
	authGroup.GET("api/admin/blind-box/skin/list", api.WrapSiteErrorLog(sitelogger.BlindBoxSkinList, api.BlindBoxSkinList))
	authGroup.POST("api/admin/blind-box/skin/create", api.WrapOperationLog(sitelogger.BlindBoxSkinCreate, api.BlindBoxSkinCreate))
	authGroup.POST("api/admin/blind-box/skin/change", api.WrapOperationLog(sitelogger.BlindBoxSkinChange, api.BlindBoxSkinChange))

	// 3.2 盲盒
	authGroup.GET("api/admin/blind-box/config", api.WrapSiteErrorLog(sitelogger.BlindBoxConfig, api.GetBlindBoxConfig))
	authGroup.GET("api/admin/blind-box/list", api.WrapSiteErrorLog(sitelogger.BlindBoxList, api.BlindBoxList))
	authGroup.POST("api/admin/blind-box/create", api.WrapOperationLog(sitelogger.BlindBoxCreate, api.BlindBoxCreate))
	authGroup.POST("api/admin/blind-box/change", api.WrapOperationLog(sitelogger.BlindBoxChange, api.BlindBoxChange))

	// 3.3 機率群組
	authGroup.GET("api/admin/blind-box/prob/config", api.WrapSiteErrorLog(sitelogger.BlindBoxProbConfig, api.GetBlindBoxProbConfig))
	authGroup.GET("api/admin/blind-box/prob/list", api.WrapSiteErrorLog(sitelogger.BlindBoxProbList, api.BlindBoxProbList))
	authGroup.POST("api/admin/blind-box/prob/create", api.WrapOperationLog(sitelogger.BlindBoxProbCreate, api.BlindBoxProbCreate))
	authGroup.POST("api/admin/blind-box/prob/change", api.WrapOperationLog(sitelogger.BlindBoxProbChange, api.BlindBoxProbChange))
	authGroup.POST("api/admin/blind-box/prob/delete", api.WrapOperationLog(sitelogger.BlindBoxProbDelete, api.BlindBoxProbDelete))

	// 3.4 icon管理
	authGroup.GET("api/admin/blind-box/image/list", api.WrapSiteErrorLog(sitelogger.BlindBoxImageList, api.BlindBoxImageList))
	authGroup.POST("api/admin/blind-box/image/create", api.WrapOperationLog(sitelogger.BlindBoxImageCreate, api.BlindBoxImageCreate))
	authGroup.POST("api/admin/blind-box/image/delete", api.WrapOperationLog(sitelogger.BlindBoxImageDelete, api.BlindBoxImageDelete))

	// 4.1 每日箱子
	authGroup.GET("api/admin/daily/box/list", api.WrapSiteErrorLog(sitelogger.DailyBoxList, api.DailyBoxList))
	authGroup.POST("api/admin/daily/box/create", api.WrapOperationLog(sitelogger.DailyBoxCreate, api.DailyBoxCreate))
	authGroup.POST("api/admin/daily/box/change", api.WrapOperationLog(sitelogger.DailyBoxChange, api.DailyBoxChange))
	authGroup.POST("api/admin/daily/box/delete", api.WrapOperationLog(sitelogger.DailyBoxDelete, api.DailyBoxDelete))

	// 4.2 PVP推薦箱子
	authGroup.GET("api/admin/pvp/recommend/blind-box/list", api.WrapSiteErrorLog(sitelogger.PvpRecommendBlindBoxList, api.PvpRecommendBlindBoxList))
	authGroup.POST("api/admin/pvp/recommend/blind-box/create", api.WrapOperationLog(sitelogger.PvpRecommendBlindBoxCreate, api.PvpRecommendBlindBoxCreate))
	authGroup.POST("api/admin/pvp/recommend/blind-box/change", api.WrapOperationLog(sitelogger.PvpRecommendBlindBoxChange, api.PvpRecommendBlindBoxChange))
	authGroup.POST("api/admin/pvp/recommend/blind-box/delete", api.WrapOperationLog(sitelogger.PvpRecommendBlindBoxDelete, api.PvpRecommendBlindBoxDelete))

	// 4.2 PVP列表
	authGroup.GET("api/admin/pvp/result/list", api.WrapSiteErrorLog(sitelogger.PvpResultList, api.PvpResultList))
	authGroup.GET("api/admin/pvp/result/detail", api.WrapSiteErrorLog(sitelogger.PvpResultDetail, api.PvpResultDetail))

	// 5.1 存款清單
	authGroup.GET("api/admin/payment/deposit/list", api.WrapSiteErrorLog(sitelogger.DepositList, api.DepositList))
	authGroup.POST("api/admin/payment/deposit/query", api.WrapSiteErrorLog(sitelogger.DepositQuery, api.DepositQuery))

	// 5.2 帳變清單
	authGroup.GET("api/admin/balance/change/list", api.WrapSiteErrorLog(sitelogger.BalanceChangeList, api.BalanceChangeList))
	authGroup.POST("api/admin/balance/change/create", api.WrapOperationLog(sitelogger.BalanceChangeCreate, api.BalanceChangeCreate))
	authGroup.POST("api/admin/balance/change/update", api.WrapOperationLog(sitelogger.BalanceChangeUpdate, api.BalanceChangeUpdate))
	authGroup.POST("api/admin/balance/change/cancel", api.WrapOperationLog(sitelogger.BalanceChangeCancel, api.BalanceChangeCancel))

	// 5.3 帳變審核
	authGroup.GET("api/admin/balance/change/review/list", api.WrapSiteErrorLog(sitelogger.BalanceChangeReviewList, api.BalanceChangeReviewList))
	authGroup.POST("api/admin/balance/change/review/action", api.WrapOperationLog(sitelogger.BalanceChangeReviewAction, api.BalanceChangeReviewAction))

	// 6.1 權限管理
	authGroup.GET("api/admin/permissions/group/list", api.WrapSiteErrorLog(sitelogger.PermissionsGroupList, api.PermissionsGroupList))
	authGroup.POST("api/admin/permissions/group/create", api.WrapOperationLog(sitelogger.PermissionsGroupCreate, api.PermissionsGroupCreate))
	authGroup.POST("api/admin/permissions/group/delete", api.WrapOperationLog(sitelogger.PermissionsGroupDelete, api.PermissionsGroupDelete))
	authGroup.POST("api/admin/permissions/group/edit", api.WrapOperationLog(sitelogger.PermissionsGroupEdit, api.PermissionsGroupEdit))
	authGroup.GET("api/admin/permissions/group/detail", api.WrapSiteErrorLog(sitelogger.PermissionsGroupDetail, api.PermissionsGroupDetail))
	authGroup.POST("api/admin/permissions/group/assign", api.WrapOperationLog(sitelogger.PermissionsGroupAssign, api.PermissionsGroupAssign))

	// 6.2 後台帳號管理
	authGroup.GET("api/admin/site/admin/list", api.WrapSiteErrorLog(sitelogger.AdminList, api.AdminList))
	authGroup.POST("api/admin/site/admin/create", api.WrapOperationLog(sitelogger.AdminCreate, api.AdminCreate))
	authGroup.POST("api/admin/site/admin/delete", api.WrapOperationLog(sitelogger.AdminDelete, api.AdminDelete))
	authGroup.POST("api/admin/site/admin/resetPassword", api.WrapOperationLog(sitelogger.AdminPasswordReset, api.AdminPasswordReset))
	authGroup.POST("api/admin/site/admin/permissions/edit", api.WrapOperationLog(sitelogger.AdminPermissionsEdit, api.AdminPermissionsEdit))
	authGroup.GET("api/admin/site/admin/totp/list", api.WrapSiteErrorLog(sitelogger.AdminTOTPList, api.AdminTOTPList))

	// 6.3 設定、7.4 站點維護
	authGroup.GET("api/admin/site", api.WrapSiteErrorLog(sitelogger.GetSiteSetting, api.GetSiteSetting))
	authGroup.POST("api/admin/site/edit", api.WrapOperationLog(sitelogger.SetSiteSetting, api.SetSiteSetting))

	// 7.1 首頁輪播
	authGroup.GET("api/admin/home/banner/list", api.WrapSiteErrorLog(sitelogger.HomeBannerList, api.HomeBannerList))
	authGroup.POST("api/admin/home/banner/create", api.WrapOperationLog(sitelogger.HomeBannerCreate, api.HomeBannerCreate))
	authGroup.POST("api/admin/home/banner/change", api.WrapOperationLog(sitelogger.HomeBannerChange, api.HomeBannerChange))
	authGroup.POST("api/admin/home/banner/delete", api.WrapOperationLog(sitelogger.HomeBannerDelete, api.HomeBannerDelete))
	authGroup.POST("api/admin/home/banner/sort", api.WrapOperationLog(sitelogger.HomeBannerSort, api.HomeBannerSort))

	// 7.2 首頁訂制
	authGroup.GET("api/admin/home/custom/list", api.WrapSiteErrorLog(sitelogger.HomeCustomList, api.HomeCustomList))
	authGroup.GET("api/admin/home/custom/detail", api.WrapSiteErrorLog(sitelogger.HomeCustomDetail, api.HomeCustomDetail))
	authGroup.POST("api/admin/home/custom/create", api.WrapOperationLog(sitelogger.HomeCustomCreate, api.HomeCustomCreate))
	authGroup.POST("api/admin/home/custom/change", api.WrapOperationLog(sitelogger.HomeCustomChange, api.HomeCustomChange))
	authGroup.POST("api/admin/home/custom/delete", api.WrapOperationLog(sitelogger.HomeCustomDelete, api.HomeCustomDelete))
	authGroup.POST("api/admin/home/custom/sort", api.WrapOperationLog(sitelogger.HomeCustomSort, api.HomeCustomSort))

	// 7.3 入金管理
	authGroup.GET("api/admin/payment/channel/list", api.WrapSiteErrorLog(sitelogger.PaymentChannelList, api.PaymentChannelList))
	authGroup.POST("api/admin/payment/channel/change", api.WrapOperationLog(sitelogger.PaymentChannelChange, api.PaymentChannelChange))
	authGroup.POST("api/admin/payment/channel/sort", api.WrapOperationLog(sitelogger.PaymentChannelSort, api.PaymentChannelSort))

	// 7.5 提出管理
	authGroup.GET("api/admin/extract/channel/list", api.WrapSiteErrorLog(sitelogger.ExtractChannelList, api.ExtractChannelList))
	authGroup.POST("api/admin/extract/channel/change", api.WrapOperationLog(sitelogger.ExtractChannelChange, api.ExtractChannelChange))
	authGroup.POST("api/admin/extract/channel/sort", api.WrapOperationLog(sitelogger.ExtractChannelSort, api.ExtractChannelSort))

	// 7.6 發送通知
	authGroup.GET("api/admin/notify/list", api.WrapSiteErrorLog(sitelogger.NotifyList, api.NotifyList))
	authGroup.POST("api/admin/notify/create", api.WrapOperationLog(sitelogger.NotifyCreate, api.NotifyCreate))
	authGroup.POST("api/admin/notify/update", api.WrapOperationLog(sitelogger.NotifyUpdate, api.NotifyUpdate))
	authGroup.POST("api/admin/notify/delete", api.WrapOperationLog(sitelogger.NotifyDelete, api.NotifyDelete))

	// 8.1 活動管理
	authGroup.GET("api/admin/activity/list", api.WrapSiteErrorLog(sitelogger.ActivityList, api.ActivityList))
	authGroup.GET("api/admin/activity/detail", api.WrapSiteErrorLog(sitelogger.ActivityDetail, api.ActivityDetail))
	authGroup.POST("api/admin/activity/create", api.WrapOperationLog(sitelogger.ActivityCreate, api.ActivityCreate))
	authGroup.POST("api/admin/activity/change", api.WrapOperationLog(sitelogger.ActivityChange, api.ActivityChange))
	authGroup.POST("api/admin/activity/close", api.WrapOperationLog(sitelogger.ActivityClose, api.ActivityClose))
	authGroup.POST("api/admin/activity/delete", api.WrapOperationLog(sitelogger.ActivityDelete, api.ActivityDelete))
	authGroup.POST("api/admin/activity/sort", api.WrapOperationLog(sitelogger.ActivitySort, api.ActivitySort))

	// 9.1 人工提取
	authGroup.GET("api/admin/manual/extract/list", api.WrapSiteErrorLog(sitelogger.ManualExtractList, api.ManualExtractList))
	authGroup.GET("api/admin/supply/quota/detail", api.WrapSiteErrorLog(sitelogger.SupplyQuotaDetail, api.SupplyQuotaDetail))
	authGroup.POST("api/admin/manual/extract/create", api.WrapOperationLog(sitelogger.ManualExtractCreate, api.ManualExtractCreate))
	authGroup.POST("api/admin/manual/extract/change", api.WrapOperationLog(sitelogger.ManualExtractChange, api.ManualExtractChange))

	// 9.2 提取審核
	authGroup.GET("api/admin/extract/review/list", api.WrapSiteErrorLog(sitelogger.ExtractReviewList, api.ExtractReviewList))
	authGroup.POST("api/admin/extract/review/action", api.WrapOperationLog(sitelogger.ExtractReviewAction, api.ExtractReviewAction))
	authGroup.POST("api/admin/extract/review/auto-pass", api.WrapOperationLog(sitelogger.ExtractAutoPassReview, api.ExtractAutoPassReview))

	// 9.2 報價規則
	authGroup.GET("api/admin/quote/rule/list", api.WrapSiteErrorLog(sitelogger.QuoteRuleList, api.QuoteRuleList))
	authGroup.POST("api/admin/quote/rule/create", api.WrapOperationLog(sitelogger.QuoteRuleCreate, api.QuoteRuleCreate))
	authGroup.POST("api/admin/quote/rule/change", api.WrapOperationLog(sitelogger.QuoteRuleChange, api.QuoteRuleChange))
	authGroup.POST("api/admin/quote/rule/delete", api.WrapOperationLog(sitelogger.QuoteRuleDelete, api.QuoteRuleDelete))
	authGroup.POST("api/admin/match/condition/change", api.WrapOperationLog(sitelogger.MatchConditionChange, api.MatchConditionChange))

	// 11.1 日誌
	authGroup.GET("api/admin/operation/log/list", api.OperationLogList)
	authGroup.GET("api/admin/site/log/list", api.SiteLogList)
	authGroup.GET("api/admin/member/login/list", api.MemberLoginList)
}
