package synctopic

import (
	"fmt"
	"foundation"
	"foundation/general"
	"foundation/redisutil"
	"foundation/redisutil/synchan"
	platform_proto "proto/platform/go"
)

const (
	topicWsBalance       = "ws_balance"
	topicWsBalanceCache  = topicWsBalance + "_cache_member:%d"
	topicWsLevel         = "ws_level"
	topicWsLevelCache    = topicWsLevel + "_cache_member:%d"
	topicWsNotify        = "ws_notify"
	topicBlindBox        = "blind_box"
	topicBlindBoxOpen    = "blind_box_open"
	TopicBlindBoxQueue   = "blind_box_queue" // 只用來啟動時初始化開箱實況區
	skinExtractChannel   = "skin_extract_channel"
	topicWsThirdPartyPay = "ws_third_party_pay"
	maintenanceStatus    = "maintenance_status"
	topicWsLogout        = "ws_logout"
)

var (
	// 推送時 同步ws的玩家錢包資訊以更新前端顯示餘額
	WsBalanceSync synchan.Chan[BalanceMessage]

	// 推送時 ws更新等級訊息
	WsLevelSync synchan.Chan[LevelMessage]

	// 推送時 同步BlindBox快取
	BlindBoxSync synchan.Chan[[]BlindBoxMessage]

	// 推送時 同步BlindBox開啟事件
	WsBlindBoxOpenSync synchan.Chan[*platform_proto.CMD_BOX_NEW_OPEN_RESP]

	// 後台更改皮膚提出管理時 同步前台服務
	SkinExtractChannelsSync synchan.Chan[[]general.SkinExtractChannel]

	// 推送時 ws發送儲值成功訊息
	WsThirdPartyPaySync synchan.Chan[MemberMessage]

	// 推送時 前台、ws一起更新服務狀態
	MaintenanceStatusSync synchan.Chan[*platform_proto.MaintenanceOperateType]

	// 推送時 WS會把會員登出(鎖定、在不同設備上登入同個帳號)
	WsLogoutSync synchan.Chan[MemberMessage]

	// 同步通知事件 主要用來通知玩家有訊息
	WsNotifySync synchan.Chan[GeneralNotifyMessage]
)

func SynctopicInit() {
	WsBalanceSync = synchan.NewSyncCatchChan(
		topicWsBalance,
		func(msg BalanceMessage) error {
			return nil
		},
		redisutil.SyncChanDB(),
		foundation.GetLogger(),
		func(bm BalanceMessage) string {
			return fmt.Sprintf(topicWsBalanceCache, bm.MemberId)
		})

	BlindBoxSync = synchan.NewSyncChan(
		topicBlindBox,
		func(msg []BlindBoxMessage) error {
			return nil
		},
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	WsBlindBoxOpenSync = synchan.NewSyncChan(
		topicBlindBoxOpen,
		func(msg *platform_proto.CMD_BOX_NEW_OPEN_RESP) error {
			return nil
		},
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	SkinExtractChannelsSync = synchan.NewSyncChan(
		skinExtractChannel,
		func(msg []general.SkinExtractChannel) error {
			return nil
		},
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	WsLevelSync = synchan.NewSyncCatchChan(
		topicWsLevel,
		func(msg LevelMessage) error {
			return nil
		},
		redisutil.SyncChanDB(),
		foundation.GetLogger(),
		func(lm LevelMessage) string {
			return fmt.Sprintf(topicWsLevelCache, lm.MemberId)
		},
	)

	WsThirdPartyPaySync = synchan.NewSyncChan(
		topicWsThirdPartyPay,
		func(msg MemberMessage) error { return nil },
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	MaintenanceStatusSync = synchan.NewSyncChan(
		maintenanceStatus,
		func(msg *platform_proto.MaintenanceOperateType) error { return nil },
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	WsLogoutSync = synchan.NewSyncChan(
		topicWsLogout,
		func(msg MemberMessage) error { return nil },
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	WsNotifySync = synchan.NewSyncChan(
		topicWsLogout,
		func(msg GeneralNotifyMessage) error { return nil },
		redisutil.SyncChanDB(),
		foundation.GetLogger())

	levelCacheInit()
}
