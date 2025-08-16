package general

import "gorm.io/gorm"

type SendMailLogReason int8

const (
	SendMailLogReasonRegister SendMailLogReason = iota + 1
	SendMailLogReasonResetPassword
	SendMailLogReasonLogin
	SendMailLogReasonLoginForget
)

type SendMailLog struct {
	gorm.Model
	Reason           SendMailLogReason
	Email            string `gorm:"column:email;type:varchar(255);index;comment:email"`
	VerificationCode string `gorm:"column:verification_code;type:varchar(16);comment:code"`
}

func (SendMailLog) TableName() string {
	return "log_send_mail"
}
