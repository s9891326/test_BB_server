package general

type PlatformMemberSettings struct {
	MemberId              MemberId `gorm:"primarykey;autoIncrement:false;comment:會員ID"`
	NotifyBalanceChange   bool     `gorm:"default:false;comment:金額變動"`
	NotifySystemMessage   bool     `gorm:"default:false;comment:系統訊息"`
	NotifyCustomerService bool     `gorm:"default:false;comment:客服讯息回复"` // 客服讯息回复
	NotifyReward          bool     `gorm:"default:false;comment:优惠及奖励讯息"`
	Miscellaneous         string   `gorm:"type:json;default:{};comment:其他"`
	ClientSeed            string   `gorm:"type:varchar(10);comment:客户端种子"`
}

func (PlatformMemberSettings) TableName() string {
	return "data_members_settings"
}
