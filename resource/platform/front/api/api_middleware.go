package api

import (
	"errors"
	"foundation"
	"foundation/redisutil/activecatch"
	platform_proto "proto/platform/go"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func JwtAuthMiddlewares(c *gin.Context) {
	info, jwt, err := JwtcookieIns.ParseSet(c)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH_JWT_EXPIRED, "", "", errors.New("jwt parseSet"))
		c.Abort()
		return
	}

	if !activecatch.JwtMemberVerifyActive(info.MemberId, jwt) {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH_JWT_EXPIRED, "", "", errors.New("jwt repeat"))
		c.Abort()
		return
	}

	if info.Unix < time.Now().Add(-time.Hour*24).Unix() {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH_JWT_EXPIRED, "", "", errors.New("jwt unix"))
		c.Abort()
		return
	}
	c.Next()
}

func getMemberInfo(c *gin.Context) (ContextMemberInfo, error) {
	memberInfo, err := JwtcookieIns.GetInfo(c)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return ContextMemberInfo{}, err
	}
	return memberInfo, nil
}

// 從cookie取得上次更新時間 用於檢查是否應該從快取拉取資料
// 失敗會回傳到客戶端 若err應直接return
func getHeaderLastUpdateTime(c *gin.Context) (int64, error) {
	lastUpdateTime := int64(0)

	getTime, err := c.Cookie(cookieHeaderLastUpdateTime)
	if err != nil {
		return 0, nil
	}
	lastUpdateTime, err = strconv.ParseInt(getTime, 10, 64)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return 0, err
	}
	return lastUpdateTime, nil
}

func setHeaderLastUpdateTime(c *gin.Context, lastUpdate int64) {
	c.SetCookie(cookieHeaderLastUpdateTime, strconv.FormatInt(lastUpdate, 10), 0, "/", "", false, true)
}
