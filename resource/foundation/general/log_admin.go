package general

import (
	"foundation/datautil"
	platform_proto "proto/platform/go"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type VipLevelLog struct {
	ID       uint      `gorm:"primarykey"`
	MemberId uint      `gorm:"index;comment:member id"`
	Before   uint      `gorm:"comment:before vip level"`
	After    uint      `gorm:"comment:after vip level"`
	At       time.Time `gorm:"comment:change at"`
	Comment  string    `gorm:"type:varchar;comment:comment"`
}

func (VipLevelLog) TableName() string {
	return "log_vip_level"
}

type BlockedLog struct {
	ID       uint      `gorm:"column:id;primarykey"`
	MemberId uint      `gorm:"column:member_id;index;comment:member id"`
	AdminId  uint      `gorm:"column:admin_id;index;comment:admin id"`
	At       time.Time `gorm:"column:at;comment:blocked at"`
	Until    time.Time `gorm:"column:until;comment:blocked until"`
	Reason   string    `gorm:"column:reason;type:varchar(255)"`
}

func (BlockedLog) TableName() string {
	return "log_member_blocked"
}

type BlacklistLog struct {
	ID         uint                      `gorm:"primarykey"`
	MemberId   uint                      `gorm:"index;comment:member id"`
	AdminId    uint                      `gorm:"index;comment:admin id"`
	At         time.Time                 `gorm:"comment:blocked at"`
	ActionType platform_proto.ActionType `gorm:"comment:action type 1:add 2:remove"`
	Reason     string                    `gorm:"type:varchar(255)"`
}

func (BlacklistLog) TableName() string {
	return "log_member_blacklist"
}

type AdminLoginLog struct {
	ID      uint      `gorm:"primarykey"`
	AdminId AdminId   `gorm:"index;comment:admin id"`
	Ip      string    `gorm:"type:varchar;comment:login ip"`
	At      time.Time `gorm:"comment:login at"`
	Device  string    `gorm:"type:varchar;comment:login device"`
	Mac     string    `gorm:"type:varchar;comment:login mac"`
	Browser string    `gorm:"type:varchar;comment:login browser"`
}

func (AdminLoginLog) TableName() string {
	return "log_admin_login"
}

// MemberLoginLog 會員登入紀錄
type MemberLoginLog struct {
	CModel
	MemberId MemberId `gorm:"column:member_id;index;comment:member id"`
	Ip       string   `gorm:"column:ip;type:varchar(255);index;comment:login ip"`
	Device   string   `gorm:"type:varchar(255);comment:login device"`
	Mac      string   `gorm:"type:varchar(255);comment:login mac"`
	Browser  string   `gorm:"type:varchar(255);comment:login browser"`
}

func (MemberLoginLog) TableName() string {
	return "log_member_login"
}

// OpenBoxLog 開箱紀錄
type OpenBoxLog struct {
	CModel
	MemberId        MemberId        `gorm:"column:member_id;index;not null;comment:member id"`
	BlindBoxId      uint            `gorm:"column:blind_box_id;not null;comment:blind box id"`
	ProbGroupUid    string          `gorm:"column:prob_group_uuid;not null;comment:prob group uuid"`
	SkinId          uint            `gorm:"column:skin_id;not null;comment:skin id"`
	OpenBoxPrice    decimal.Decimal `gorm:"column:open_box_price;type:decimal(10,2)not null;;comment:open box price"`
	OpenBoxCurrency string          `gorm:"column:open_box_currency;type:varchar(255);not null;comment:open box currency"`
	// [{"currency": "USD", "balance": "100.00"}, {"currency": "CNY", "balance": "100.00"}]
	// 目前添加了 general.PlatformMemberBalanceSub 做為結構使用
	MemberBalance datatypes.JSON           `gorm:"column:member_balance;type:jsonb;not null;comment:member balance"`
	BoxSource     platform_proto.BoxSource `gorm:"column:box_source;not null;comment:box source"`
	// 開盒當下的 seed
	ServerSeed string                           `gorm:"column:server_seed;type:varchar(255);comment:server seed"`
	ClientSeed string                           `gorm:"column:client_seed;type:varchar(255);comment:client seed"`
	Additional platform_proto.OpenBoxAdditional `gorm:"column:additional;type:int2;comment:additional"`
}

func (OpenBoxLog) TableName() string {
	return "log_open_box"
}

// SkinExchangeLog 交換LOG
type SkinExchangeLog struct {
	CModel
	MemberId      MemberId        `gorm:"column:member_id;index;not null;comment:member id"`
	InventoryIds  datautil.UArray `gorm:"column:inventory_ids;type:int8[];index;not null;comment:member id"` // 消耗的皮膚ID
	Currency      string          `gorm:"column:open_box_currency;type:varchar(255);not null;comment:open box currency"`
	PutAmount     decimal.Decimal `gorm:"column:put_amount;type:decimal(10,2)not null;;comment:open box price"`
	SkinIds       datautil.UArray `gorm:"column:skin_ids;type:int8[];index;not null;comment:target skin id"` // 獲得的皮膚ID
	MemberBalance datatypes.JSON  `gorm:"column:member_balance;type:jsonb;not null;comment:member balance"`
}

func (SkinExchangeLog) TableName() string {
	return "log_skin_exchange"
}

// SkinUpgradeLog 升級LOG
type SkinUpgradeLog struct {
	CModel
	MemberId      MemberId        `gorm:"column:member_id;index;not null;comment:member id"`
	InventoryIds  datautil.UArray `gorm:"column:inventory_ids;type:int8[];index;not null;comment:member id"` // 消耗的皮膚ID
	Currency      string          `gorm:"column:open_box_currency;type:varchar(255);not null;comment:open box currency"`
	PutAmount     decimal.Decimal `gorm:"column:put_amount;type:decimal(10,2)not null;;comment:open box price"`
	SkinIds       datautil.UArray `gorm:"column:skin_ids;type:int8[];index;not null;comment:target skin id"` // 獲得的皮膚ID
	MemberBalance datatypes.JSON  `gorm:"column:member_balance;type:jsonb;not null;comment:member balance"`
	UpgradeResult bool            `gorm:"column:upgrade_result;type:bool;not null;comment:upgrade result"`
	UpgradeRate   int64           `gorm:"column:upgrade_rate;type:int2;comment:upgrade rate"`
	UpgradeDice   int64           `gorm:"column:upgrade_dice;type:int2;comment:upgrade dice"`
}

func (SkinUpgradeLog) TableName() string {
	return "log_skin_upgrade"
}

// SkinSellLog 販賣log
type SkinSellLog struct {
	CModel
	MemberId    MemberId        `gorm:"column:member_id;index;not null;comment:member id"`
	Amount      decimal.Decimal `gorm:"column:amount;type:decimal(10,2)not null;;comment:amount"`
	SellSkinIds datautil.UArray `gorm:"column:sell_skin_ids;type:int8[];index;not null;comment:sell skin id"` // 販賣的皮膚ID
}

func (SkinSellLog) TableName() string {
	return "log_skin_sell"
}

// SkinExtractLog 提取紀錄
type SkinExtractLog struct {
	CModel
	MemberId    MemberId `gorm:"column:member_id;index;not null;comment:member id"`
	OrderId     string   `gorm:"column:order_id;type:varchar(100);uniqueIndex;comment:order id"`
	SkinId      uint     `gorm:"column:skin_id;index;not null;comment:skin id"`
	InventoryId uint     `gorm:"column:inventory_id;index;default:0;comment:inventory id"`
	// SkinExtractChannel id
	ChannelId uint `gorm:"column:channel_id;index;comment:channel id"`
	// 第三方對應的物品ID
	ProductId string `gorm:"column:product_id;default:null;comment:product id"`
	// 第三方對應的價格(查詢到的價格，不是最終購買的價格)
	ProductPrice decimal.Decimal `gorm:"column:product_price;type:decimal(18,2);comment:product price"`
	// 進價
	PurchasePrice decimal.Decimal                    `gorm:"column:purchase_price;type:decimal(18,2);comment:buy skin price from channel"`
	Status        platform_proto.ExtractReviewStatus `gorm:"column:status;default:2;index;not null;comment:status [1:reviewed][2:pending_review][3:manual_review][4:reject][5:completed][6:pending_shipment][7:pending_receipt]"`
	// 1: 正常提取、2: 補發(不扣除用戶庫存皮膚，直接發給用戶)
	ManualStatus platform_proto.ActionType `gorm:"column:manual_status;default:1;type:int2;comment:manual status [1:normal extract][2:reissue]"`
	Applicant    string                    `gorm:"column:applicant;type:varchar(255);comment:applicant"` // 申請人
	ReviewId     AdminId                   `gorm:"column:review_id;index;comment:review id"`             // 審核人
	ReviewedAt   time.Time                 `gorm:"column:reviewed_at;comment:reviewed at"`
	// 成功跟提供商購買，且用戶也成功提領了才會記錄
	FinishedAt time.Time `gorm:"column:finished_at;default:null;index;comment:finished at"`
}

func (SkinExtractLog) TableName() string {
	return "log_skin_extract"
}

// TopUpLog 儲值管道紀錄
type TopUpLog struct {
	CModel
	MemberId  MemberId                   `gorm:"column:member_id;index;not null;comment:member id"`
	OrderId   *string                    `gorm:"column:order_id;type:varchar(100);uniqueIndex;comment:order id"`
	ChannelId uint                       `gorm:"column:channel_id;index;not null;comment:channel id"` // PaymentChannel Id
	Amount    decimal.Decimal            `gorm:"column:amount;type:decimal(18,2);comment:amount"`
	FinishAt  time.Time                  `gorm:"column:finished_at;comment:finished at"`
	Status    platform_proto.OrderStatus `gorm:"column:status;default:1;index;comment:order status [1:unFinished][2:finished]"`
}

func (TopUpLog) TableName() string {
	return "log_top_up"
}

// AdminOperationLog 後台行為日誌，改用partition table，需要自行創父表，之後的子表再根據schedule來每個月創建
type AdminOperationLog struct {
	ID          uint            `gorm:"primaryKey"`
	CreatedAt   time.Time       `gorm:"column:created_at;index"`
	AdminId     AdminId         `gorm:"column:admin_id;index;not null;comment:admin id"`
	Module      string          `gorm:"column:module;type:varchar(255);index;comment:backend module name"`
	Action      string          `gorm:"column:action;type:varchar(255);index;comment:backend action performed"`
	Request     datatypes.JSON  `gorm:"column:request;type:jsonb;comment:API request"`
	MemberValue datautil.SArray `gorm:"column:member_value;type:text[];comment:member value"` // 會員資訊
}

func (AdminOperationLog) TableName() string {
	return "log_admin_operation"
}

// AdminSiteLog 站日誌
type AdminSiteLog struct {
	CModel
	ApiURL      string          `gorm:"column:api_url;type:varchar(255);comment:api url"`
	ErrorMsg    string          `gorm:"column:error_msg;type:text;comment:error message"`
	Request     datatypes.JSON  `gorm:"column:request;type:jsonb;comment:API request"`
	MemberValue datautil.SArray `gorm:"column:member_value;type:text[];comment:member value"` // 會員資訊
}

func (AdminSiteLog) TableName() string {
	return "log_admin_site"
}

// BalanceChangeLog 帳變紀錄
type BalanceChangeLog struct {
	CModel
	MemberId   MemberId                           `gorm:"column:member_id;index;not null;comment:member id"`
	AdminId    AdminId                            `gorm:"column:admin_id;index;not null;comment:admin id"`
	Amount     decimal.Decimal                    `gorm:"column:amount;type:decimal(18,2);not null;comment:balance change amount"`
	Currency   string                             `gorm:"column:currency;type:varchar(255);comment:balance change currency"`
	Reason     string                             `gorm:"column:reason;type:varchar(255);comment:balance change reason"`
	Status     platform_proto.BalanceChangeStatus `gorm:"column:status;index;default:0;comment:balance change status"`
	ReviewId   AdminId                            `gorm:"column:review_id;index;comment:review id"`
	ReviewedAt time.Time                          `gorm:"column:reviewed_at;comment:reviewed at"`
}

func (BalanceChangeLog) TableName() string {
	return "log_balance_change"
}

// BoxProbHistoryLog 盲盒歷史機率
type BoxProbHistoryLog struct {
	gorm.Model
	UUID        string          `gorm:"column:uuid;unique;index;not null;default:gen_random_uuid();comment:uuid"`
	BoxUUID     string          `gorm:"column:box_uuid;index;not null;comment:box uuid"`
	Version     int             `gorm:"column:version;default:0;index;not null;comment:version"`
	FinishedAt  time.Time       `gorm:"column:finished_at;default:null;comment:finished at"`
	SkinProbIds datautil.UArray `gorm:"column:skin_prob_ids;index;not null;comment:box skin probability ids"`
}

func (BoxProbHistoryLog) TableName() string {
	return "log_box_prob_history"
}

// BoxSkinProbHistoryLog 盲盒歷史皮膚權重紀錄
type BoxSkinProbHistoryLog struct {
	gorm.Model
	SkinUUID   string                                `gorm:"column:skin_uuid;index;not null;comment:skin uuid"`
	Name       string                                `gorm:"column:name;type:varchar(255);comment:skin name"`
	ImageUrl   string                                `gorm:"column:image_url;type:varchar(255);comment:skin image url"`
	Price      decimal.Decimal                       `gorm:"column:price;type:decimal(18,2);comment:skin price"`
	Weight     int32                                 `gorm:"column:weight;not null;comment:weight"`
	WearDegree platform_proto.BlindBoxSkinWearDegree `gorm:"column:wear_degree;index;not null;comment:wear_degree"` // 磨損程度
}

func (BoxSkinProbHistoryLog) TableName() string {
	return "log_box_skin_prob_history"
}

// ConfigHistoryLog 後台歷史config紀錄
type ConfigHistoryLog struct {
	gorm.Model
	Config datatypes.JSON `gorm:"column:config;type:jsonb;not null;comment:service config"`
}

func (ConfigHistoryLog) TableName() string {
	return "log_config_history"
}

// ActivityLog 活動獲取紀錄
type ActivityLog struct {
	CModel
	MemberId   MemberId `gorm:"column:member_id;index;not null;comment:member id"`
	ActivityId uint     `gorm:"column:activity_id;index;not null;comment:activity id"`
	Reward     int      `gorm:"column:reward;not null;comment:reward"`
}

func (ActivityLog) TableName() string {
	return "log_activity"
}
