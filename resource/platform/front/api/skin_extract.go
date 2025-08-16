package api

import (
	"engine/server/frontend/skin_extract"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func SkinExtract(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, skin_extract.ServerIns.SkinExtract, setMemberBasic(c))
}

// HaloSkinCallback 為了要接收對方傳進來的全部資料，不使用proto欄位定義
func HaloSkinCallback(c *gin.Context) {
	skin_extract.HaloSkinCallback(c)
}

func SkinExtractRecord(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, skin_extract.ServerIns.SkinExtractRecord, setMemberBasic(c))
}
