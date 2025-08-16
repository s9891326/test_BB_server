package activecatch

import (
	"admin/config"
	"context"
	"fmt"
	"foundation"
	"foundation/general"
	"foundation/redisutil"
	"strings"
)

const (
	jwtAdminActive    = "jwtAdminEnable:%d"
	jwtMemberActive   = "jwtMemberEnable:%d"
	jwtMemberActiveWs = "jwtMemberEnableWs:%d"

	jwtRedisKey = "jwt"
)

func JwtMemberActiveWs(memberId general.MemberId, jwtString string) error {
	return redisutil.ActiveRDB().
		Set(
			context.Background(),
			fmt.Sprintf(
				jwtMemberActiveWs, memberId),
			jwtString,
			config.Cache.JWTExpireTime).Err()
}

func JwtMemberVerifyActiveWs(memberId general.MemberId, jwtString string) bool {
	return jwtString == redisutil.ActiveRDB().Get(context.Background(),
		fmt.Sprintf(jwtMemberActiveWs, memberId)).Val()
}

func JwtMemberActive(memberId general.MemberId, jwtString string) error {
	return redisutil.ActiveRDB().
		Set(context.Background(),
			fmt.Sprintf(jwtMemberActive, memberId),
			jwtString,
			config.Cache.JWTExpireTime).Err()
}

func JwtMemberInactive(memberId general.MemberId) error {
	return redisutil.ActiveRDB().
		Del(context.Background(),
			fmt.Sprintf(jwtMemberActive, memberId)).
		Err()
}

func IsJwtMemberExist(memberId general.MemberId) bool {
	cmd := redisutil.ActiveRDB().Exists(context.Background(),
		fmt.Sprintf(jwtMemberActive, memberId))
	if cmd.Err() != nil {
		foundation.Error("IsJwtMemberExist", cmd.Err())
		return false
	}
	return cmd.Val() == 1
}

func JwtMemberVerifyActive(memberId general.MemberId, jwtString string) bool {
	return jwtString == redisutil.ActiveRDB().Get(context.Background(),
		fmt.Sprintf(jwtMemberActive, memberId)).Val()
}

func JwtAdminActive(adminId general.AdminId, jwtString string, routers []string) error {
	hMap := map[string]any{}
	for _, v := range routers {
		hMap[v] = ""
	}
	hMap[jwtRedisKey] = jwtString
	key := fmt.Sprintf(jwtAdminActive, adminId)
	if err := redisutil.ActiveRDB().HMSet(context.Background(),

		key,
		hMap,
	).Err(); err != nil {
		return err
	}
	return redisutil.ActiveRDB().Expire(context.Background(),
		key, config.Cache.JWTExpireTime).Err()
}

// JwtAdminActiveRouterCheck 檢查是否有啟用的jwt 同時檢查路由是否允許
func JwtAdminActiveRouterCheck(adminId general.AdminId, jwtString, router string) bool {
	redisRes := redisutil.ActiveRDB().HMGet(context.Background(),
		fmt.Sprintf(jwtAdminActive, adminId),
		jwtRedisKey,
		router,
	).Val()

	if redisRes[0] == nil || redisRes[1] == nil {
		return false
	}

	return jwtString == redisRes[0].(string)
}

func JwtAdminInactive(adminId general.AdminId) error {
	return redisutil.ActiveRDB().
		Del(context.Background(),
			fmt.Sprintf(jwtAdminActive, adminId)).
		Err()
}

func JwtAdminVerifyActive(adminId general.AdminId, jwtString string) bool {
	return jwtString == redisutil.ActiveRDB().Get(context.Background(),
		fmt.Sprintf(jwtAdminActive, adminId)).Val()
}

func JwtAdminActiveUpdateRouter(adminId general.AdminId, routers []string) error {
	// 刪除所有 `/api/admin/` 開頭的 keys，再重新新增對應的router
	hMap := map[string]any{}
	for _, v := range routers {
		hMap[v] = ""
	}

	key := fmt.Sprintf(jwtAdminActive, adminId)

	fields, err := redisutil.ActiveRDB().HKeys(context.Background(),
		key).Result()
	if err != nil {
		return err
	}

	var deleteFields []string
	for _, field := range fields {
		if strings.HasPrefix(field, "/api/admin/") {
			deleteFields = append(deleteFields, field)
		}
	}

	if len(deleteFields) > 0 {
		redisutil.ActiveRDB().HDel(context.Background(),
			key, deleteFields...)
		if err := redisutil.ActiveRDB().HMSet(context.Background(),
			key, hMap).Err(); err != nil {
			return err
		}
	}

	return redisutil.ActiveRDB().Expire(context.Background(),
		key, config.Cache.JWTExpireTime).Err()
}
