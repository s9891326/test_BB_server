package api

import (
	//"engine/server/frontend/auth"
	"foundation"
	"front/config"
	"io"
	"net/http"
	"net/url"
	platform_proto "proto/platform/go"
	"strings"

	"github.com/gin-gonic/gin"
)

func SteamOpenidLink(c *gin.Context) {
	req, err := foundation.RequestQueryUnmarshal(c, &platform_proto.FrontSteamLinkReq{})
	if err != nil {
		return
	}

	params := url.Values{}
	params.Set("openid.ns", "http://specs.openid.net/auth/2.0")
	params.Set("openid.claimed_id", "http://specs.openid.net/auth/2.0/identifier_select")
	params.Set("openid.identity", "http://specs.openid.net/auth/2.0/identifier_select")
	params.Set("openid.mode", "checkid_setup")
	params.Set("openid.return_to", req.ReturnTo)
	params.Set("openid.realm", req.Realm)
	steamLink := "https://steamcommunity.com/openid/login?" + params.Encode()

	res := &platform_proto.FrontSteamLinkResp{
		Data:      &platform_proto.Response{},
		SteamLink: steamLink,
	}
	foundation.Success(c, res)
}

func SteamLogin(c *gin.Context) {

	// 設定驗證參數組
	params := url.Values{}
	for k, v := range c.Request.URL.Query() {
		params.Set(k, v[0])
	}
	params.Set("openid.mode", "check_authentication")

	// 驗證參數組請求
	steamAuthReq, err := http.NewRequest("GET", "https://steamcommunity.com/openid/login", nil)
	if err != nil {
		foundation.Error("OpenidCallback Failed to create request:", "err", err)
		return
	}

	steamAuthReq.URL.RawQuery = params.Encode()
	foundation.Debug("OpenidCallback request:", "url", steamAuthReq.URL.String())
	steamAuthRes, err := http.Get(steamAuthReq.URL.String())
	if err != nil {
		foundation.FailResponse(
			c, platform_proto.ErrorCode_ERRORCODE_AUTH,
			"OpenidCallback Failed to send request", "", err)
		return
	}
	defer steamAuthRes.Body.Close()

	bodyData, err := io.ReadAll(steamAuthRes.Body)
	if err != nil {
		foundation.FailResponse(
			c, platform_proto.ErrorCode_ERRORCODE_AUTH,
			"OpenidCallback Failed to read response body", "", err)
		return
	}

	// 驗證成功
	if !strings.Contains(string(bodyData), "is_valid:true") {
		foundation.FailResponse(
			c, platform_proto.ErrorCode_ERRORCODE_AUTH,
			"OpenID validation failed", "", nil)
		return
	}
	idSplit := strings.Split(c.Request.URL.Query().Get("openid.claimed_id"), "/")
	steamId := idSplit[len(idSplit)-1]

	// 檢查是否有Token 如果已有有效的登入token 則表示這是一個再綁定的動作
	steamLoginReq := &platform_proto.LogicSteamLoginReq{
		SteamWebApiKey: config.Cache.SteamApiKey,
		SteamId:        steamId,
	}
	info, _, err := JwtcookieIns.ParseSet(c)
	if err == nil {
		steamLoginReq.MemberId = int32(info.MemberId)
	}

	//loginResp, err := auth.ServerIns.SteamLogin(context.Background(), steamLoginReq)
	//if err != nil {
	//	foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_AUTH, "Steam login failed", "", err)
	//	return
	//}
	//
	//if mac, ok := params["Mac"]; ok {
	//	loginResp.Mac = mac[0]
	//}
	//loginBackPart(c, loginResp)
}
