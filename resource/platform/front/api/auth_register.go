package api

//func UserRegisterSendTwoStep(c *gin.Context) {
//	req, err := foundation.RequestProtoUnmarshal(c, &platform_proto.SendTwoStepReq{})
//	if err != nil {
//		return
//	}
//	res, err := auth.ServerIns.RegisterSendTwoStep(c, req)
//	if err != nil {
//		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "send two-step verification code failed", "", err)
//		return
//	}
//	foundation.Success(c, res)
//}

//func RegisterAccount(c *gin.Context) {
//	req, err := foundation.RequestProtoUnmarshal(c, &platform_proto.FrontRegisterAccountReq{})
//	if err != nil {
//		return
//	}
//	res, err := auth.ServerIns.RegisterAccount(c, req)
//	if err != nil {
//		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "registration failed", "", err)
//		return
//	}
//	foundation.Success(c, res)
//}
