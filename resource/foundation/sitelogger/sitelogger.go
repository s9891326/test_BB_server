package sitelogger

import (
	"encoding/json"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"github.com/gin-gonic/gin"
)

type ModuleActionInfo struct {
	Module string
	Action string
}

var (
	ModuleActionInfoKey = "moduleActionInfo:%s"
	ModuleActionBody    = "moduleActionBody:%s"
)

var (
	MemberList          = ModuleActionInfo{"會員名單", "名單"}
	MemberListDetail    = ModuleActionInfo{"會員名單", "詳情"}
	MemberAccountDelete = ModuleActionInfo{"會員名單", "刪除帳號"}
	MemberAccountCreate = ModuleActionInfo{"會員名單", "創建帳號"}

	MemberBlockList    = ModuleActionInfo{"鎖定名單", "名單"}
	MemberBlockDetail  = ModuleActionInfo{"鎖定名單", "詳情"}
	MemberBlockOperate = ModuleActionInfo{"鎖定名單", "設置會員鎖定狀態"}

	OpenBoxRecord = ModuleActionInfo{"開箱紀錄", "列表"}

	SkinExtractRecord = ModuleActionInfo{"提取紀錄", "列表"}

	MemberGroupList    = ModuleActionInfo{"組別管理", "列表"}
	MemberGroupDetail  = ModuleActionInfo{"組別管理", "詳情"}
	MemberGroupCreate  = ModuleActionInfo{"組別管理", "創建"}
	MemberGroupDelete  = ModuleActionInfo{"組別管理", "刪除"}
	MemberGroupAdjust  = ModuleActionInfo{"組別管理", "調整"}
	MemberUpgradeList  = ModuleActionInfo{"會員名單", "查詢升級"}
	MemberExchangeList = ModuleActionInfo{"會員名單", "查詢交換"}
	MemberSellList     = ModuleActionInfo{"會員名單", "查詢販售"}
	MemberActivityList = ModuleActionInfo{"會員名單", "查詢活動"}

	BlindBoxSkinConfig = ModuleActionInfo{"皮膚管理", "配置"}
	BlindBoxSkinList   = ModuleActionInfo{"皮膚管理", "列表"}
	BlindBoxSkinCreate = ModuleActionInfo{"皮膚管理", "創建"}
	BlindBoxSkinChange = ModuleActionInfo{"皮膚管理", "編輯"}

	BlindBoxConfig = ModuleActionInfo{"盲盒管理", "配置"}
	BlindBoxList   = ModuleActionInfo{"盲盒管理", "列表"}
	BlindBoxCreate = ModuleActionInfo{"盲盒管理", "創建"}
	BlindBoxChange = ModuleActionInfo{"盲盒管理", "編輯"}

	BlindBoxProbConfig = ModuleActionInfo{"機率群組", "配置"}
	BlindBoxProbList   = ModuleActionInfo{"機率群組", "列表"}
	BlindBoxProbCreate = ModuleActionInfo{"機率群組", "創建"}
	BlindBoxProbChange = ModuleActionInfo{"機率群組", "編輯"}
	BlindBoxProbDelete = ModuleActionInfo{"機率群組", "刪除"}

	BlindBoxImageList   = ModuleActionInfo{"Icon管理", "列表"}
	BlindBoxImageCreate = ModuleActionInfo{"Icon管理", "創建"}
	BlindBoxImageDelete = ModuleActionInfo{"Icon管理", "刪除"}

	DailyBoxList   = ModuleActionInfo{"每日箱子", "列表"}
	DailyBoxCreate = ModuleActionInfo{"每日箱子", "創建"}
	DailyBoxChange = ModuleActionInfo{"每日箱子", "編輯"}
	DailyBoxDelete = ModuleActionInfo{"每日箱子", "刪除"}

	PvpRecommendBlindBoxList   = ModuleActionInfo{"PVP推薦箱子", "列表"}
	PvpRecommendBlindBoxCreate = ModuleActionInfo{"PVP推薦箱子", "創建"}
	PvpRecommendBlindBoxChange = ModuleActionInfo{"PVP推薦箱子", "編輯"}
	PvpRecommendBlindBoxDelete = ModuleActionInfo{"PVP推薦箱子", "刪除"}

	PvpResultList   = ModuleActionInfo{"PVP列表", "列表"}
	PvpResultDetail = ModuleActionInfo{"PVP列表", "詳情"}

	DepositList  = ModuleActionInfo{"存款清單", "列表"}
	DepositQuery = ModuleActionInfo{"存款清單", "查詢"}

	BalanceChangeList   = ModuleActionInfo{"帳變清單", "列表"}
	BalanceChangeCreate = ModuleActionInfo{"帳變清單", "創建"}
	BalanceChangeUpdate = ModuleActionInfo{"帳變清單", "編輯"}
	BalanceChangeCancel = ModuleActionInfo{"帳變清單", "取消"}

	BalanceChangeReviewList   = ModuleActionInfo{"帳變審核", "列表"}
	BalanceChangeReviewAction = ModuleActionInfo{"帳變審核", "操作"}

	PermissionsGroupList   = ModuleActionInfo{"權限管理", "列表"}
	PermissionsGroupCreate = ModuleActionInfo{"權限管理", "創建"}
	PermissionsGroupDelete = ModuleActionInfo{"權限管理", "刪除"}
	PermissionsGroupEdit   = ModuleActionInfo{"權限管理", "編輯"}
	PermissionsGroupDetail = ModuleActionInfo{"權限管理", "詳情"}
	PermissionsGroupAssign = ModuleActionInfo{"權限管理", "指派"}

	AdminList            = ModuleActionInfo{"後台帳號管理", "列表"}
	AdminCreate          = ModuleActionInfo{"後台帳號管理", "創建"}
	AdminDelete          = ModuleActionInfo{"後台帳號管理", "刪除"}
	AdminPasswordReset   = ModuleActionInfo{"後台帳號管理", "重設密碼"}
	AdminPermissionsEdit = ModuleActionInfo{"後台帳號管理", "編輯權限"}
	AdminTOTPList        = ModuleActionInfo{"後台帳號管理", "TOTP列表"}

	GetSiteSetting = ModuleActionInfo{"網站設定", "查詢"}
	SetSiteSetting = ModuleActionInfo{"網站設定", "編輯"}

	HomeBannerList   = ModuleActionInfo{"首頁輪播", "列表"}
	HomeBannerCreate = ModuleActionInfo{"首頁輪播", "創建"}
	HomeBannerChange = ModuleActionInfo{"首頁輪播", "編輯"}
	HomeBannerDelete = ModuleActionInfo{"首頁輪播", "刪除"}
	HomeBannerSort   = ModuleActionInfo{"首頁輪播", "排序"}

	HomeCustomList   = ModuleActionInfo{"首頁訂制", "列表"}
	HomeCustomDetail = ModuleActionInfo{"首頁訂制", "詳情"}
	HomeCustomCreate = ModuleActionInfo{"首頁訂制", "創建"}
	HomeCustomChange = ModuleActionInfo{"首頁訂制", "編輯"}
	HomeCustomDelete = ModuleActionInfo{"首頁訂制", "刪除"}
	HomeCustomSort   = ModuleActionInfo{"首頁訂制", "排序"}

	ActivityList   = ModuleActionInfo{"活動管理", "列表"}
	ActivityDetail = ModuleActionInfo{"活動管理", "詳情"}
	ActivityCreate = ModuleActionInfo{"活動管理", "創建"}
	ActivityChange = ModuleActionInfo{"活動管理", "編輯"}
	ActivityClose  = ModuleActionInfo{"活動管理", "關閉"}
	ActivityDelete = ModuleActionInfo{"活動管理", "刪除"}
	ActivitySort   = ModuleActionInfo{"活動管理", "排序"}

	PaymentChannelList   = ModuleActionInfo{"入金管理", "列表"}
	PaymentChannelChange = ModuleActionInfo{"入金管理", "編輯"}
	PaymentChannelSort   = ModuleActionInfo{"入金管理", "排序"}

	ExtractChannelList   = ModuleActionInfo{"提取管理", "列表"}
	ExtractChannelChange = ModuleActionInfo{"提取管理", "編輯"}
	ExtractChannelSort   = ModuleActionInfo{"提取管理", "排序"}

	NotifyList   = ModuleActionInfo{"發送通知", "列表"}
	NotifyCreate = ModuleActionInfo{"發送通知", "創建"}
	NotifyUpdate = ModuleActionInfo{"發送通知", "編輯"}
	NotifyDelete = ModuleActionInfo{"發送通知", "刪除"}

	ManualExtractList   = ModuleActionInfo{"人工提取", "列表"}
	SupplyQuotaDetail   = ModuleActionInfo{"人工提取", "供應商報價詳情"}
	ManualExtractChange = ModuleActionInfo{"人工提取", "編輯"}
	ManualExtractCreate = ModuleActionInfo{"人工提取", "創建"}

	ExtractReviewList     = ModuleActionInfo{"提取審核", "列表"}
	ExtractReviewAction   = ModuleActionInfo{"提取審核", "操作"}
	ExtractAutoPassReview = ModuleActionInfo{"提取審核", "自動通過"}

	QuoteRuleList        = ModuleActionInfo{"報價規則", "列表"}
	QuoteRuleCreate      = ModuleActionInfo{"報價規則", "創建"}
	QuoteRuleChange      = ModuleActionInfo{"報價規則", "編輯"}
	QuoteRuleDelete      = ModuleActionInfo{"報價規則", "刪除"}
	MatchConditionChange = ModuleActionInfo{"符合報價規則條件", "編輯"}
)

// CreateSiteLog 增加站點日誌
func CreateSiteLog[T any](c *gin.Context, req *T, err error) {
	var bodyBytes []byte
	if b, err := json.Marshal(req); err == nil {
		bodyBytes = b
	}

	// 避免bodyBytes太大把table塞爆，後台呈現上太多的資料也會看不懂
	if len(bodyBytes) > 10000 {
		bodyBytes = []byte(`{"message":"too many request so don't save"}`)
	}

	_, s5, _ := foundation.StackInfo()
	if err := dbutil.DB.Create(&general.AdminSiteLog{
		ApiURL:   c.FullPath(),
		ErrorMsg: fmt.Sprintf("s5:%s,err:%+v", s5, err.Error()),
		Request:  bodyBytes,
	}).Error; err != nil {
		foundation.Error("Error creating site log:", err)
	}
}
