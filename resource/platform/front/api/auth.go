package api

import (
	"regexp"
)

var passwordRegex = regexp.MustCompile(`^[a-zA-Z0-9]{8,12}$`)

//func UserLoginForgetSendTwoStep(c *gin.Context) {
//	req, err := foundation.RequestProtoUnmarshal(c, &platform_proto.SendTwoStepReq{})
//	if err != nil {
//		return
//	}
//	res, err := auth.ServerIns.LoginForgetSendTwoStep(c, req)
//	if err != nil {
//		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
//		return
//	}
//	foundation.Success(c, res)
//}
//func LoginPasswordReset(c *gin.Context) {
//	req, err := foundation.RequestProtoUnmarshal(c, &platform_proto.FrontLoginPasswordResetReq{})
//	if err != nil {
//		return
//	}
//	res, err := auth.ServerIns.LoginPasswordReset(c, req)
//	if err != nil {
//		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
//		return
//	}
//	foundation.Success(c, res)
//}
