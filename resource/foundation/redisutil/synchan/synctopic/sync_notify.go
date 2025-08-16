package synctopic

import "foundation/general"

// GeneralNotifyMessage 簡單類型的通知 如果只是呼叫
type GeneralNotifyMessage struct {
	NotifyType NotifyType
	MemberId   []general.MemberId
}

type NotifyType int64

const (
	NewNotify NotifyType = iota
)
