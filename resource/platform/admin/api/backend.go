package api

import (
	"engine/server/admin/backend"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func PermissionsGroupList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.PermissionsGroupList, setAdminBasic(c))
}
func PermissionsGroupCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.PermissionsGroupCreate, setAdminBasic(c))
}
func PermissionsGroupDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.PermissionsGroupDelete, setAdminBasic(c))
}
func PermissionsGroupEdit(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.PermissionsGroupEdit, setAdminBasic(c))
}
func PermissionsGroupDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.PermissionsGroupDetail, setAdminBasic(c))
}
func PermissionsGroupAssign(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.PermissionsGroupAssign, setAdminBasic(c))
}
func GetSiteSetting(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.GetSiteSetting, setAdminBasic(c))
}
func SetSiteSetting(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.SetSiteSetting, setAdminBasic(c))
}
func AdminList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.AdminList, setAdminBasic(c))
}
func AdminCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.AdminCreate, setAdminBasic(c))
}
func AdminDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.AdminDelete, setAdminBasic(c))
}
func AdminPasswordReset(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.AdminPasswordReset, setAdminBasic(c))
}
func AdminPermissionsEdit(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.AdminPermissionsEdit, setAdminBasic(c))
}
func AdminTOTPList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, backend.ServerIns.AdminTOTPList, setAdminBasic(c))
}
