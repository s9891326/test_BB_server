package api

import (
	"context"
	"engine/server/admin/auth"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/grpcutil"
	"foundation/redisutil/activecatch"
	platform_proto "proto/platform/go"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	jwtAdminIdKey = "admin_id"
	jwtUnixKey    = "unix"
)

func Login(c *gin.Context) {
	req, err := foundation.GinPostReq[platform_proto.AdminLoginReq](c)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST, "invalid request", "", err)
		return
	}

	implRes, err := auth.ServerIns.AdminLogin(context.Background(), req)
	if err != nil {
		foundation.FailResponse(
			c,
			platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST, "invalid request", "", err)
		return
	}

	if implRes.Resp.Data != nil || implRes.Resp.Data.GetErrorCode() != platform_proto.ErrorCode_ERRORCODE_OK {
		foundation.FailResponse(c, implRes.Resp.Data.GetErrorCode(), "", "", nil)
		return
	}

	authInfo := contextAdminInfo{
		AdminId: general.AdminId(implRes.AdminId),
		Unix:    time.Now().Unix(),
	}

	jwtStr, err := jwtcookieIns.JwtBuildToCookieEncode(c, authInfo)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	routerIdQuery := dbutil.DB.Select("DISTINCT router_id").
		Table(general.PermissionCombo{}.TableName()).
		Where("permission_id IN (?)", implRes.Resp.Permissions)

	router := []string{}
	if err := dbutil.DB.Select("router").
		Table(general.PermissionRouter{}.TableName()).
		Where("id IN (?)", routerIdQuery).
		Find(&router).Error; err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	// 啟用jwt設定快取
	if err := activecatch.JwtAdminActive(authInfo.AdminId, jwtStr, router); err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	// 初始化header取得時間 使檢查時初次可以取得header
	setHeaderLastUpdateTime(c, 0)

	foundation.Success(c, implRes.Resp)
}

func Logout(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, auth.ServerIns.AdminLogout, setAdminBasic(c))
}
func AuthPasswordReset(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, auth.ServerIns.AdminAuthPasswordReset, setAdminBasic(c))
}

func GetNotify(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, auth.ServerIns.GetNotify, setAdminBasic(c))
}

func ReadNotify(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, auth.ServerIns.ReadNotify, setAdminBasic(c))
}

func GetPermissionList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, auth.ServerIns.GetPermissionList, setAdminBasic(c))
}
