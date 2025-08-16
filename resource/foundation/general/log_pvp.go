package general

import (
	"foundation/datautil"
	platform_proto "proto/platform/go"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
)

type PlatformMemberPvpLog struct {
	CModel
	PvpUuid string `gorm:"column:pvp_uuid;index;type:varchar"`
	// SpecPlayerNum 2=1v1 3=1v1v1 4=2v2 ([p1,p2]vs[p3,p4])
	SpecPlayerNum   platform_proto.PvpParticipantMode `gorm:"column:spec_player_num;type:int2;comment:game player seat number"` //max 30
	SpecWinCond     platform_proto.PvPWinCondition    `gorm:"column:spec_win_condition;type:int2;comment:game win condition"`
	SpecSkinBoxId   datautil.UArray                   `gorm:"column:spec_box_uuid;comment:spec box uuid"` //max 30
	WinMemberIds    datautil.IArray                   `gorm:"column:win_member_ids;comment:win member ids"`
	PvpMemberIds    datautil.IArray                   `gorm:"column:pvp_member_ids;comment:pvp members ids;index"`
	SessionCreateAt time.Time                         `gorm:"column:session_create_at;comment:房間建立時間"`
	SessionOverAt   time.Time                         `gorm:"column:session_over_at;comment:預期遊戲結束時間"`
	CheckoutAt      time.Time                         `gorm:"column:checkout_at;comment:實際發放時間"`
	Currency        string                            `gorm:"column:currency;primarykey;type:varchar;index;comment:幣種"`
	Cost            decimal.Decimal                   `gorm:"column:cost;type:decimal(10,2);comment:cost"`
	Result          datatypes.JSON                    `gorm:"column:result;type:jsonb;comment:result"` // PlatformMemberPvpLogBonusV1
	// 快取對象
	MemberSeeds []string `gorm:"-"` // 用於遊戲開始時填充快取
}

// PlatformMemberPvpLogBonusV1 紀錄遊戲開始時座位情形 同時也紀錄每個座位的獲獎情形
// 如未正確開獎 事後以該紀錄為準開獎
// json omit的部分為房間中使用的資訊 不紀錄 用於確保座位資訊統一操作
type PlatformMemberPvpLogBonusV1 struct {
	// map[seat index]*PlatformMemberPvpLogBonusV1SeatInfo
	SeatInfo map[int32]*PlatformMemberPvpLogBonusV1SeatInfo `json:"seat_info"`
}
type PlatformMemberPvpLogBonusV1SeatInfo struct {
	MemberId   MemberId `json:"member_id"`
	ClientSeed string   `json:"-"`
	// 表示開箱過程該使用者開到的
	OpenSkin []PlatformMemberPvpLogBonusV1SeatInfoPvpOpenSkin `json:"open_skin"`

	// 暫存用於紀錄開箱過程中獲得的獎品 不紀錄
	OpenResult []BlindBoxSkin `json:"-"`
	// 對比獎金時使用
	TotalValue decimal.Decimal `json:"-"`
	// 遊戲進行中 疊加獎金資訊時使用 不紀錄
	ValueAppend decimal.Decimal `json:"-"`
	// 代表實際上領取的 如果該玩家輸掉的話 GotSkinIds會是空值 如果贏的話則包括ResultSkinIds以外的值
	GotSkinIds []uint `json:"got_skin_ids"`
	IsBot      bool   `json:"-"`
}

type PlatformMemberPvpLogBonusV1SeatInfoPvpOpenSkin struct {
	Id         uint   `json:"id"`
	ClientSeed string `json:"client_seed"`
	ServerSeed string `json:"server_seed"`
}

func (PlatformMemberPvpLog) TableName() string {
	return "log_member_pvp"
}
