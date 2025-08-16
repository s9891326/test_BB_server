package api

import (
	"engine/server/admin/sitemanager"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func HomeBannerList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeBannerList, setAdminBasic(c))
}

func HomeBannerCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeBannerCreate, setAdminBasic(c))
}

func HomeBannerChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeBannerChange, setAdminBasic(c))
}

func HomeBannerDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeBannerDelete, setAdminBasic(c))
}

func HomeBannerSort(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeBannerSort, setAdminBasic(c))
}

func HomeCustomList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomList, setAdminBasic(c))
}

func HomeCustomDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomDetail, setAdminBasic(c))
}

func HomeCustomCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomCreate, setAdminBasic(c))
}

func HomeCustomChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomChange, setAdminBasic(c))
}

func HomeCustomDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomDelete, setAdminBasic(c))
}

func HomeCustomSort(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.HomeCustomSort, setAdminBasic(c))
}

func PaymentChannelList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.PaymentChannelList, setAdminBasic(c))
}

func PaymentChannelChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.PaymentChannelChange, setAdminBasic(c))
}

func PaymentChannelSort(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.PaymentChannelSort, setAdminBasic(c))
}

func ExtractChannelList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.ExtractChannelList, setAdminBasic(c))
}

func ExtractChannelChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.ExtractChannelChange, setAdminBasic(c))
}

func ExtractChannelSort(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.ExtractChannelSort, setAdminBasic(c))
}

func NotifyList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.NotifyList, setAdminBasic(c))
}

func NotifyCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.NotifyCreate, setAdminBasic(c))
}

func NotifyUpdate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.NotifyUpdate, setAdminBasic(c))
}

func NotifyDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, sitemanager.ServerIns.NotifyDelete, setAdminBasic(c))
}
