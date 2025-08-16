package api

import (
	"engine/server/admin/activitymanager"
	"engine/server/admin/sitemanager"
	"engine/server/frontend/platform"
	"foundation"
	"foundation/grpcutil"
	platform_proto "proto/platform/go"

	"github.com/gin-gonic/gin"
)

func GetHomeCustomList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomList, setFrontCallAdminBasic())
}

func GetHomeCustomDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomDetail, setFrontCallAdminBasic())
}

func HomeBannerList(c *gin.Context) {
	res, _, err := grpcutil.GinToGrpcImplCallResp(c, sitemanager.ServerIns.HomeBannerList, c.BindQuery, setFrontCallAdminBasic())
	if err != nil {
		foundation.FailResponse(
			c,
			platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
			"internal server error",
			"",
			err)
		return
	}
	for k := range res.Items {
		res.Items[k].Id = 0
	}
	foundation.Success(c, res)
}

func ActivityList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.ActivityList, setMemberBasic(c))
}

func ActivityDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityDetail, setFrontCallAdminBasic())
}
