package api

import (
	"engine/server/frontend/platform"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func PlayerInformationFind(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.PlayerInformationFind, setMemberBasic(c))
}

func PersonalSteamTranSet(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.SetSteamTranUrl, setMemberBasic(c))
}

func SetDepositLimit(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.SetDepositLimit, setMemberBasic(c))
}

func PersonalAuthPasswordResetTwoStep(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.AuthPasswordResetSendTwoStepReq, setMemberBasic(c))
}

func PersonalAuthPasswordReset(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.AuthPasswordReset, setMemberBasic(c))
}

func SetClientSeed(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.SetClientSeed, setMemberBasic(c))
}

func PvpHistoryList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.PvpHistoryList, setMemberBasic(c))
}

func GetUpgradeList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.GetUpgradeList, setMemberBasic(c))
}

func NotificationRead(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, platform.ServerIns.NotificationRead, setMemberBasic(c))
}
