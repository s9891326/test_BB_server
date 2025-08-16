package api

import (
	"engine/server/admin/extractmanager"
	"foundation/grpcutil"
	"github.com/gin-gonic/gin"
)

func ManualExtractList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.ManualExtractList, setAdminBasic(c))
}

func SupplyQuotaDetail(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.SupplyQuotaDetail, setAdminBasic(c))
}

func ManualExtractChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.ManualExtractChange, setAdminBasic(c))
}

func ManualExtractCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.ManualExtractCreate, setAdminBasic(c))
}

func ExtractReviewList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.ExtractReviewList, setAdminBasic(c))
}

func ExtractReviewAction(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.ExtractReviewAction, setAdminBasic(c))
}

func ExtractAutoPassReview(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.ExtractAutoPassReview, setAdminBasic(c))
}

func QuoteRuleList(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.QuoteRuleList, setAdminBasic(c))
}

func QuoteRuleCreate(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.QuoteRuleCreate, setAdminBasic(c))
}

func QuoteRuleChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.QuoteRuleChange, setAdminBasic(c))
}

func QuoteRuleDelete(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.QuoteRuleDelete, setAdminBasic(c))
}

func MatchConditionChange(c *gin.Context) {
	grpcutil.GinToGrpcImplCall(c, extractmanager.ServerIns.MatchConditionChange, setAdminBasic(c))
}
