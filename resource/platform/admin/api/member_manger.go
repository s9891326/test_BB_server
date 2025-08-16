package api

import (
	"engine/server/admin/membermanger"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func MemberList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberList, setAdminBasic(c))
}
func MemberListDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberListDetail, setAdminBasic(c))
}

func MemberBlockOperate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberBlockOperate, setAdminBasic(c))
}
func MemberBlockedList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberBlockList, setAdminBasic(c))
}
func MemberBlockedDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberBlockedDetail, setAdminBasic(c))
}

func MemberActionDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberAccountDelete, setAdminBasic(c))
}

func MemberBlacklistList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberBlacklistList, setAdminBasic(c))
}

func MemberBlacklistDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberBlacklistDetail, setAdminBasic(c))
}
func MemberBlacklistOperate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberBlacklistOperate, setAdminBasic(c))
}

func MemberGroupDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberGroupDetail, setAdminBasic(c))
}
func MemberGroupCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberGroupCreate, setAdminBasic(c))
}
func MemberGroupDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberGroupDelete, setAdminBasic(c))
}

func MemberAccountCreation(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberAccountCreation, setAdminBasic(c))
}
func MemberGroupAdjust(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberGroupAdjust, setAdminBasic(c))
}
func MemberGroupList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberGroupList, setAdminBasic(c))
}

func OpenBoxRecord(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.OpenBoxRecord, setAdminBasic(c))
}

func SkinExtractRecord(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.SkinExtractRecord, setAdminBasic(c))
}

func MemberUpgradeList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberUpgradeList, setAdminBasic(c))
}

func MemberExchangeList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberExchangeList, setAdminBasic(c))
}

func MemberSellList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberSellList, setAdminBasic(c))
}

func MemberActivityList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, membermanger.ServerIns.MemberActivityList, setAdminBasic(c))
}
