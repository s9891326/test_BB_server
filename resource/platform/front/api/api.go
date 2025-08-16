package api

import (
	"foundation/defaultvalue"
	"foundation/general"
	"foundation/jwtcookie"
	"reflect"

	platform_proto "proto/platform/go"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	cookieToken                = "token"
	cookieHeaderLastUpdateTime = "header_last_update_time" //必須是unix time時間戳記
	cookieMemberInfoKey        = "member_info"
)

const (
	jwtKeyMemberId         = "member_id"
	jwtKeyUserAccount      = "account"
	jwtKeyUserUuid         = "uuid"
	jwtKeyEnableTwoStep    = "enable_two_step"
	jwtKeySteamId          = "steam_id"
	jwtKeyPersonastateName = "personastate_name"
	jwtKeyAvatarUrl        = "avatar_url"
	jwtKeyUnix             = "unix"
)

var JwtcookieIns *jwtcookie.JwtCookie[ContextMemberInfo] = jwtcookie.NewJwtCookie(
	// 勿動
	[]byte{80, 15, 129, 136, 39, 15, 154, 24, 202, 4, 51, 56, 190, 49, 11, 10, 60, 170, 42, 34, 87, 136, 109, 130, 167, 248, 181, 18, 201, 97, 114, 210},
	cookieToken,
	cookieMemberInfoKey,
	func(cmi ContextMemberInfo) jwt.MapClaims {
		return jwt.MapClaims{
			jwtKeyMemberId:         cmi.MemberId,
			jwtKeyUserAccount:      cmi.Account,
			jwtKeyUserUuid:         cmi.Uuid,
			jwtKeyEnableTwoStep:    cmi.EnableTwoStep,
			jwtKeySteamId:          cmi.SteamId,
			jwtKeyUnix:             cmi.Unix,
			jwtKeyPersonastateName: cmi.PersonastateName,
			jwtKeyAvatarUrl:        cmi.AvatarUrl,
		}
	},
	func(mc jwt.MapClaims) (ContextMemberInfo, error) {
		return ContextMemberInfo{
			MemberId:         general.MemberId(mc[jwtKeyMemberId].(float64)),
			Account:          mc[jwtKeyUserAccount].(string),
			Uuid:             mc[jwtKeyUserUuid].(string),
			EnableTwoStep:    mc[jwtKeyEnableTwoStep].(bool),
			SteamId:          mc[jwtKeySteamId].(string),
			Unix:             int64(mc[jwtKeyUnix].(float64)),
			PersonastateName: mc[jwtKeyPersonastateName].(string),
			AvatarUrl:        mc[jwtKeyAvatarUrl].(string),
		}, nil
	},
)

const (
	WsMemberIdUnregistered        = -1
	WsMemberIdPersonastateNameNPC = -2
)

type ContextMemberInfo struct {
	// MemberId 帳號id -1表示該連線並不經過註冊 只能被動接收廣播
	// -2 = NPC
	MemberId         general.MemberId
	Account          string
	Uuid             string
	EnableTwoStep    bool
	SteamId          string
	PersonastateName string
	AvatarUrl        string
	Unix             int64  // 目前用於判斷是否登入超過24小時
	Number12         string // 12碼資訊
}

/*
密码规则
1. 8-12个字元
2. 大写字母、小写字母以及数字都需要最少1个
*/
func isValidPasswordAuth(password string) bool {
	if !passwordRegex.MatchString(password) {
		return false
	}

	hasUpper := false
	hasLower := false
	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
		}
		if unicode.IsLower(char) {
			hasLower = true
		}
	}

	return hasUpper && hasLower
}

// isValidPasswordWithdraw 提款密碼=六位數純數字
func isValidPasswordWithdraw(password string) bool {
	if len(password) != 6 {
		return false
	}
	for _, v := range password {
		if !unicode.IsNumber(v) {
			return false
		}
	}

	return true
}

func setMemberBasic(c *gin.Context) func(any) {
	authInfo, err := JwtcookieIns.GetInfo(c)
	if err != nil {
		return func(req any) {}
	}

	return func(req any) {
		reflect.ValueOf(req).Elem().FieldByName("MemberBasic").Set(
			reflect.ValueOf(&platform_proto.MemberBasic{
				MemberId: int32(authInfo.MemberId),
				Email:    authInfo.Account,
				Uuid:     authInfo.Uuid,
				SteamId:  authInfo.SteamId,
			}))
	}
}

func setClientIp(c *gin.Context) func(any) {
	return func(req any) {
		reflect.ValueOf(req).Elem().FieldByName("ClientIp").Set(
			reflect.ValueOf(c.ClientIP()))
	}
}

func setFrontCallAdminBasic() func(any) {
	return func(req any) {
		reflect.ValueOf(req).Elem().FieldByName("AdminBasic").Set(
			reflect.ValueOf(&platform_proto.AdminBasic{
				AdminId: int32(defaultvalue.FrontCall.ID),
			}))
	}
}
