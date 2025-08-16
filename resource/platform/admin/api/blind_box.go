package api

import (
	"engine/server/admin/blind_box"
	"foundation/grpcutil"

	"github.com/gin-gonic/gin"
)

func BlindBoxImageList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxImageList, setAdminBasic(c))
}

func BlindBoxImageCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxImageCreate, setAdminBasic(c))
}

func BlindBoxImageDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxImageDelete, setAdminBasic(c))
}

func GetBlindBoxSkinConfig(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.GetBlindBoxSkinConfig, setAdminBasic(c))
}

func BlindBoxSkinList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxSkinList, setAdminBasic(c))
}

func BlindBoxSkinCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxSkinCreate, setAdminBasic(c))
}

func BlindBoxSkinChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxSkinChange, setAdminBasic(c))
}

func GetBlindBoxProbConfig(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.GetBlindBoxProbConfig, setAdminBasic(c))
}

func BlindBoxProbList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxProbList, setAdminBasic(c))
}

func BlindBoxProbCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxProbCreate, setAdminBasic(c))
}

func BlindBoxProbChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxProbChange, setAdminBasic(c))
}

func BlindBoxProbDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxProbDelete, setAdminBasic(c))
}

func GetBlindBoxConfig(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.GetBlindBoxConfig, setAdminBasic(c))
}

func BlindBoxList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxList, setAdminBasic(c))
}

func BlindBoxCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxCreate, setAdminBasic(c))
}

func BlindBoxChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxChange, setAdminBasic(c))
}

func BlindBoxNumberConfig(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, blind_box.ServerIns.BlindBoxNumberConfig, setAdminBasic(c))
}
