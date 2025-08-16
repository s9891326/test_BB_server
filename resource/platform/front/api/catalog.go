package api

import (
	"engine/server/frontend/platform"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func GetAllSkinList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.GetSkinList)
}

func GetAllBoxList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.GetBoxList)
}

func BoxProbHistory(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.BoxProbHistory)
}

func BoxOpenFairCheck(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.BoxOpenFairCheck)
}
