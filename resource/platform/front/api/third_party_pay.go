package api

import (
	"engine/server/frontend/third_party_pay"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func DepositList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, third_party_pay.ServerIns.DepositList, setMemberBasic(c))
}

func DepositChannelList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, third_party_pay.ServerIns.PaymentChannelList, setMemberBasic(c))
}

func ThirdPartyPayCreateOrder(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, third_party_pay.ServerIns.ThirdPartyPayCreateOrder, setMemberBasic(c), setClientIp(c))
}

func ThirdPartyPayQueryOrder(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, third_party_pay.ServerIns.ThirdPartyPayQueryOrder, setMemberBasic(c))
}

func ThirdPartyPayFiqhCallback(c *gin.Context) {
	grpcutil.GinPostToGrpcImplReturnStrCall(c, third_party_pay.ServerIns.ThirdPartyPayFiqhCallback)
}

func ThirdPartyPaySanHuoHuoCallback(c *gin.Context) {
	grpcutil.GinPostXFormToStrCall(c, third_party_pay.SanHuoHuoReq{}, third_party_pay.ThirdPartyPaySanHuoHuoCallback)
}
