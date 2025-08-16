package general

import (
	"gorm.io/gorm"
)

type AdminId int64
type AdminMemberAuth struct {
	gorm.Model
	Account          string `gorm:"type:varchar;unique;index;comment:user_account"`
	Password         string `gorm:"type:varchar;comment:bcrypt"`
	LastLoginAt      int64  `gorm:"comment:last login at"` // Unix time
	LastLoginIp      string `gorm:"type:varchar;comment:last login ip"`
	TotpSecret       string `gorm:"type:varchar;comment:totp secret"`       //帳號建立時生成 key,_ := totp.Generate(...)
	TotpSecretQrCode []byte `gorm:"type:bytea;comment:totp secret qr code"` //帳號建立時生成 key,_ := totp.Generate(...)
}

func (AdminMemberAuth) TableName() string {
	return "data_admin_auth"
}
