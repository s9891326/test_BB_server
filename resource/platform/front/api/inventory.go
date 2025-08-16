package api

import (
	"engine/server/frontend/platform"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func GetInventorySkinList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.GetInventorySkinList, setMemberBasic(c))
}

func SkinUpgrade(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.SkinUpgrade, setMemberBasic(c))
}

func SkinExchange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.SkinExchange, setMemberBasic(c))
}

func SellInventorySkin(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.SellInventorySkin, setMemberBasic(c))
}
