package api

import (
	"engine/server/admin/log"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func OperationLogList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, log.ServerIns.OperationLogList, setAdminBasic(c))
}

func SiteLogList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, log.ServerIns.SiteLogList, setAdminBasic(c))
}

func MemberLoginList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, log.ServerIns.MemberLoginList, setAdminBasic(c))
}
