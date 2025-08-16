package general

import (
	"time"
)

type MemberId int64
type PlatformMemberAuth struct {
	CModel
	UID
	Number12
	// Account 為保持唯一性 防止steam註冊時空值重複 若為steam註冊時使用steam user name填充 EnablePassword啟用以前等於email資料未填寫
	Account        string    `gorm:"column:account;type:varchar(255);unique;index;comment:email"`
	Password       string    `gorm:"column:password;type:varchar(255);comment:bcrypt"`
	EnablePassword bool      `gorm:"column:enable_password;default:false"`
	SteamRegister  bool      `gorm:"column:steam_register;default:false"`
	EnableTwoStep  bool      `gorm:"column:enable_two_step;default:false"`
	LastLoginAt    time.Time `gorm:"column:last_login_at;comment:last login at"` // Unix time
	// 封鎖時間 若為0則未封鎖 若當前時間大於封鎖時間 不會阻擋登入
	BlockedUntil int64   `gorm:"column:blocked_until;comment:blocked until time"` // Unix time 0: not blocked
	IsTrial      bool    `gorm:"column:is_trial;default:false"`
	SteamID      *string `gorm:"column:steam_id;type:varchar(255);default:NULL;uniqueIndex:,where: steam_id IS NOT NULL"`
	SteamTranUrl string  `gorm:"column:steam_tran_url;type:varchar(255);comment:steam tran url"`
	Avatar       string  `gorm:"column:avatar;type:varchar(255);comment:avatar"`
	Avatarfull   string  `gorm:"column:avatarfull;type:varchar(255);comment:avatarfull"`
	Personaname  string  `gorm:"column:personaname;type:varchar(255);comment:personaname"`
}

func (PlatformMemberAuth) TableName() string {
	return "data_members_auth"
}
