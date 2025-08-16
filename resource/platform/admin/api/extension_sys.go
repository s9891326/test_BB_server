package api

import (
	"engine/server/admin/extensionsysmanager"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func DailyBoxList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.DailyBoxList, setAdminBasic(c))
}

func DailyBoxCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.DailyBoxCreate, setAdminBasic(c))
}

func DailyBoxChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.DailyBoxChange, setAdminBasic(c))
}

func DailyBoxDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.DailyBoxDelete, setAdminBasic(c))
}

func PvpRecommendBlindBoxList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.PvpRecommendBlindBoxList, setAdminBasic(c))
}

func PvpRecommendBlindBoxCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.PvpRecommendBlindBoxCreate, setAdminBasic(c))
}

func PvpRecommendBlindBoxChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.PvpRecommendBlindBoxChange, setAdminBasic(c))
}

func PvpRecommendBlindBoxDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.PvpRecommendBlindBoxDelete, setAdminBasic(c))
}

func PvpResultList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.PvpResultList, setAdminBasic(c))
}

func PvpResultDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extensionsysmanager.ServerIns.PvpResultDetail, setAdminBasic(c))
}
