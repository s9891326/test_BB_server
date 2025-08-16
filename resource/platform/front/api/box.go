package api

import (
	"engine/server/frontend/platform"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func ShopBoxBuy(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.BuyBox, setMemberBasic(c))
}

func DailyBoxInfo(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.DailyBoxInfo, setMemberBasic(c))
}

func DailyBoxOpen(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.DailyBoxOpen, setMemberBasic(c))
}

func BoxOpenHistory(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.BoxOpenHistory, setMemberBasic(c))
}
