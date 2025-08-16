package api

import (
	"engine/server/admin/activitymanager"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func ActivityList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityList, setAdminBasic(c))
}

func ActivityDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityDetail, setAdminBasic(c))
}

func ActivityCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityCreate, setAdminBasic(c))
}

func ActivityChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityChange, setAdminBasic(c))
}

func ActivityClose(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityClose, setAdminBasic(c))
}

func ActivityDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivityDelete, setAdminBasic(c))
}

func ActivitySort(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, activitymanager.ServerIns.ActivitySort, setAdminBasic(c))
}
