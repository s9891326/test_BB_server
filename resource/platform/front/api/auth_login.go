package api

import (
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/activecatch"
	//"foundation/redisutil/depositlimitcatch"
	"foundation/redisutil/synchan/synctopic"
	//"foundation/verifyutil"
	"front/config"
	platform_proto "proto/platform/go"
	"time"

	"github.com/gin-gonic/gin"
)

func LoginAccountGetOtp(c *gin.Context) {
	//otpNumber, code, codeImageB64, err := verifyutil.CaptchaOTPGen()
	//if err != nil {
	//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
	//	return
	//}
	//if config.Cache.TestEnable {
	//	code := strings.Join(strings.Split(fmt.Sprint(code), " "), ",")
	//	foundation.Success(c, &platform_proto.LoginAccountGetOtpResp{
	//		OtpNumber:  otpNumber,
	//		OtpCodeImg: codeImageB64,
	//		OtpCode:    &code,
	//	})
	//} else {
	//	foundation.Success(c, &platform_proto.LoginAccountGetOtpResp{
	//		OtpNumber:  otpNumber,
	//		OtpCodeImg: codeImageB64,
	//	})
	//}

}

func LoginAccount(c *gin.Context) {
	req, err := foundation.RequestProtoUnmarshal(c, &platform_proto.FrontLoginAccountReq{})
	if err != nil {
		return
	}

	if config.Cache.TestEnable { // 測試時 指定number可以跳過code檢查
		if req.OtpNumber != "0000" {
			//isNotFound, err := verifyutil.CaptchaOTPVerify(req.OtpNumber, req.OtpCode)
			//if err != nil {
			//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
			//	return
			//}
			//if isNotFound {
			//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH_CODE, "", "", nil)
			//	return
			//}
		}
	} else {
		//isNotFound, err := verifyutil.CaptchaOTPVerify(req.OtpNumber, req.OtpCode)
		//if err != nil {
		//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		//	return
		//}
		//if isNotFound {
		//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH_CODE, "", "", nil)
		//	return
		//}
	}

	//loginResp, err := auth.ServerIns.LoginAccount(c, &platform_proto.LogicFrontLoginAccountReq{
	//	Req:            req,
	//	SteamWebApiKey: config.Cache.SteamApiKey,
	//})
	//if err != nil {
	//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH, "", "", err)
	//	return
	//}
	//loginBackPart(c, loginResp)
}

func loginBackPart(c *gin.Context, loginResp *platform_proto.LogicFrontAuthRes) {

	if loginResp.Data != nil && loginResp.Data.ErrorCode != platform_proto.ErrorCode_ERRORCODE_OK {
		foundation.FailResponse(c, loginResp.Data.ErrorCode, "", "", nil)
		return
	}

	// JWT程序
	jwtStr, err := JwtcookieIns.JwtBuildToCookieEncode(c, ContextMemberInfo{
		SteamId:          loginResp.SteamId,
		Unix:             time.Now().Unix(),
		MemberId:         general.MemberId(loginResp.MemberId),
		Account:          loginResp.Email,
		EnableTwoStep:    loginResp.EnableTwoStep,
		PersonastateName: loginResp.PersonanameName,
		AvatarUrl:        loginResp.AvatarUrl,
		Number12:         loginResp.Number12,
	})
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	// 確保同一個帳戶只能在一個設備上登入，剔除該用戶舊有的登入
	if exist := activecatch.IsJwtMemberExist(general.MemberId(loginResp.MemberId)); exist {
		if err := synctopic.WsLogoutSync.ChanPush(
			synctopic.MemberMessage{
				MemberId: general.MemberId(loginResp.MemberId),
				Msg:      "Duplicate login with different device",
			}); err != nil {
			foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
			return
		}
	}

	// 會員登入紀錄
	browser, device := foundation.GetBrowserDeviceInfo(c)
	if err := dbutil.DB.Create(&general.MemberLoginLog{
		MemberId: general.MemberId(loginResp.MemberId),
		Ip:       c.ClientIP(),
		Browser:  browser,
		Device:   device,
		Mac:      loginResp.Mac,
	}).Error; err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	// 啟用jwt替換舊快取
	if err := activecatch.JwtMemberActive(general.MemberId(loginResp.MemberId), jwtStr); err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	//depositLimit, err := depositlimitcatch.GetMemberDepositLimitPb(general.MemberId(loginResp.MemberId))
	//if err != nil {
	//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
	//	return
	//}

	// 初始化header取得時間 使檢查時初次可以取得header
	setHeaderLastUpdateTime(c, 0)

	wsJwt, err := JwtcookieIns.BuildToJwt(ContextMemberInfo{
		SteamId:          loginResp.SteamId,
		Unix:             time.Now().Unix(),
		MemberId:         general.MemberId(loginResp.MemberId),
		Account:          loginResp.Email,
		PersonastateName: loginResp.PersonanameName,
		AvatarUrl:        loginResp.AvatarUrl,
		Number12:         loginResp.Number12,
	})
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
		return
	}

	go activecatch.JwtMemberActiveWs(general.MemberId(loginResp.MemberId), wsJwt)

	// 轉換錢包資訊格式
	wallet := &platform_proto.CurrencyWallet{
		CurrencyWallet: make(map[string]string),
	}
	for _, v := range loginResp.CurrencyPackage {
		wallet.CurrencyWallet[v.Currency] = v.Amount
	}

	foundation.Success(c, &platform_proto.LoginResp{
		WsToken:        wsJwt,
		Avatar:         loginResp.AvatarUrl,
		Avatarfull:     loginResp.AvatarfullUrl,
		CurrencyWallet: wallet,
		SteamTranUrl:   loginResp.SteamTranUrl,
		Personaname:    loginResp.PersonanameName,
		MemberUuid:     loginResp.MemberUuid,
		//DepositLimit:       depositLimit,
		MemberNumber:       loginResp.MemberNumber,
		MemberLevel:        loginResp.MemberLevel,
		MemberLevelExp:     loginResp.MemberLevelExp,
		MemberLevelExpNext: loginResp.MemberLevelExpNext,
		ClientSeed:         loginResp.ClientSeed,
	})
}

func UserLoginSendTwoStep(c *gin.Context) {
	//req, err := foundation.RequestProtoUnmarshal(c, &platform_proto.SendTwoStepReq{})
	//if err != nil {
	//	return
	//}
	//resp, err := auth.ServerIns.LoginSendTwoStep(c, req)
	//if err != nil {
	//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH, "", "", err)
	//	return
	//}
	//foundation.Success(c, resp)
}
