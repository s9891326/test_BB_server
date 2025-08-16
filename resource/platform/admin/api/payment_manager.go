package api

import (
	"engine/server/admin/paymentmanager"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func DepositList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.DepositList, setAdminBasic(c))
}

func DepositQuery(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.DepositQuery, setAdminBasic(c))
}

func BalanceChangeList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.BalanceChangeList, setAdminBasic(c))
}

func BalanceChangeCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.BalanceChangeCreate, setAdminBasic(c))
}

func BalanceChangeUpdate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.BalanceChangeUpdate, setAdminBasic(c))
}

func BalanceChangeCancel(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.BalanceChangeCancel, setAdminBasic(c))
}

func BalanceChangeReviewList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.BalanceChangeReviewList, setAdminBasic(c))
}

func BalanceChangeReviewAction(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, paymentmanager.ServerIns.BalanceChangeReviewAction, setAdminBasic(c))
}
