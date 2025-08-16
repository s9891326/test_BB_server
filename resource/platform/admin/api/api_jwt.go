package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"foundation"
	"foundation/datautil"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/activecatch"
	"foundation/sitelogger"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	platform_proto "proto/platform/go"
	"reflect"
	"strconv"
)

func JwtAuthMiddlewares(c *gin.Context) {
	adminInfo, jwt, err := jwtcookieIns.ParseSet(c)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH_JWT_EXPIRED, "", "", err)
		c.Abort()
		return
	}
	if !activecatch.JwtAdminActiveRouterCheck(adminInfo.AdminId, jwt, c.Request.URL.Path) {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_NO_ROUTER_PERMISSION, "", "", err)
		c.Abort()
		return
	}

	if err := jwtcookieIns.JwtRefresh(c); err != nil {
		c.Abort()
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}
	c.Next()
}

// WrapSiteErrorLog 紀錄後台站點日誌
func WrapSiteErrorLog(info sitelogger.ModuleActionInfo, handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(sitelogger.ModuleActionInfoKey, info)
		handler(c)
	}
}

// WrapOperationLog 紀錄後台行為、站點日誌
func WrapOperationLog(info sitelogger.ModuleActionInfo, handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		adminInfo, _ := jwtcookieIns.GetInfo(c)

		// 預先讀取並儲存 Body
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Set(fmt.Sprint(sitelogger.ModuleActionBody, adminInfo.AdminId), bodyBytes)
			// 重設 body，給後面的 bind 使用
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		c.Set(fmt.Sprint(sitelogger.ModuleActionInfoKey, adminInfo.AdminId), info)
		handler(c)
		adminOperationLogger(info)(c)
	}
}

func adminOperationLogger(info sitelogger.ModuleActionInfo) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		status := c.Writer.Status()
		if status == http.StatusOK {
			var req []byte

			adminInfo, _ := jwtcookieIns.GetInfo(c)
			if body, exist := c.Get(fmt.Sprint(sitelogger.ModuleActionBody, adminInfo.AdminId)); exist {
				if b, ok := body.([]byte); ok {
					req = b
				}
			}

			// 避免req太大把table塞爆，後台呈現上太多的資料也會看不懂
			if len(req) > 10000 {
				req = []byte(`{"message":"too many request so don't save"}`)
			}

			// 把對各API對哪個會員(不同欄位)進行操作的紀錄記錄起來，方便日誌搜尋使用
			var memberValue datautil.SArray
			var parsed map[string]any
			if err := json.Unmarshal(req, &parsed); err == nil {
				keys := []string{"member_id", "accounts", "account", "add_account"}
				for _, key := range keys {
					if v, ok := parsed[key]; ok {
						if arr, err := foundation.ConvertToStringSlice(v); err == nil {
							memberValue = arr
							break
						}
					}
				}
			}

			if err := dbutil.DB.Create(&general.AdminOperationLog{
				AdminId:     adminInfo.AdminId,
				Module:      info.Module,
				Action:      info.Action,
				Request:     req,
				MemberValue: memberValue,
			}).Error; err != nil {
				c.Abort()
				foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
				return
			}
		}
	}
}

func setHeaderLastUpdateTime(c *gin.Context, lastUpdate int64) {
	c.SetCookie(cookieHeaderLastUpdateTime, strconv.FormatInt(lastUpdate, 10), 0, "/", "", false, true)
}

func setAdminBasic(c *gin.Context) func(any) {
	adminInfo, err := jwtcookieIns.GetInfo(c)
	if err != nil {
		return func(req any) {}
	}

	return func(req any) {
		reflect.ValueOf(req).Elem().FieldByName("AdminBasic").Set(
			reflect.ValueOf(&platform_proto.AdminBasic{
				AdminId: int32(adminInfo.AdminId),
			}))
	}
}
