package api

import (
	"foundation/general"
	"foundation/jwtcookie"

	"github.com/golang-jwt/jwt/v5"
)

const (
	cookieTokenKey             = "admin_token"
	cookieAdminInfoKey         = "admin_info"
	cookieHeaderLastUpdateTime = "admin_header_last_update_time" //必須是unix time時間戳記
)

var jwtcookieIns *jwtcookie.JwtCookie[contextAdminInfo] = jwtcookie.NewJwtCookie(
	// 勿動
	[]byte{22, 200, 191, 67, 161, 94, 49, 2, 142, 182, 99, 0, 96, 14, 75, 12, 252, 212, 254, 146, 252, 216, 49, 63, 89, 178, 168, 162, 176, 179, 25, 95},
	cookieTokenKey,
	cookieAdminInfoKey,
	func(cai contextAdminInfo) jwt.MapClaims {
		return jwt.MapClaims{
			jwtAdminIdKey: cai.AdminId,
			jwtUnixKey:    cai.Unix,
		}
	},
	func(mc jwt.MapClaims) (contextAdminInfo, error) {
		return contextAdminInfo{
			AdminId: general.AdminId(mc[jwtAdminIdKey].(float64)),
			Unix:    int64(mc[jwtUnixKey].(float64)),
		}, nil
	},
)

type contextAdminInfo struct {
	AdminId general.AdminId
	Unix    int64 // 這欄位不會用到 純粹是為了更新jwt
}
