package jwtcookie

import (
	"errors"
	"foundation"
	"net/http"
	platform_proto "proto/platform/go"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JwtCookie 用於管理身分資料編碼與解碼jwt本身是map[string]interface{}
// gob可以結構化的編碼與解碼
type JwtCookie[T any] struct {
	// jwtSecret jwt加密用的密鑰
	jwtSecret []byte
	// cookieKey jwt存放在cookie的key
	cookieKey string
	// infoKey 存入gin.context的key
	infoKey string

	// encodeFunc 將指定類型編碼成jwt的函式
	encodeFunc func(T) jwt.MapClaims
	// ParseFunc 解析jwt的函式
	ParseFunc func(jwt.MapClaims) (T, error)
}

func NewJwtCookie[T any](jwtSecret []byte, cookieKey, mainKey string, encodeFunc func(T) jwt.MapClaims, parseFunc func(jwt.MapClaims) (T, error)) *JwtCookie[T] {
	return &JwtCookie[T]{
		jwtSecret:  jwtSecret,
		cookieKey:  cookieKey,
		infoKey:    mainKey,
		encodeFunc: encodeFunc,
		ParseFunc:  parseFunc,
	}
}

func (j *JwtCookie[T]) JwtBuildToCookieEncode(c *gin.Context, infoToJwt T) (string, error) {
	return j.JwtBuildToCookie(c, j.encodeFunc(infoToJwt))
}

func (j *JwtCookie[T]) BuildToJwt(infoToJwt T) (string, error) {
	return jwt.NewWithClaims(
		jwt.SigningMethodHS512,
		j.encodeFunc(infoToJwt),
	).SignedString(j.jwtSecret)
}

// JwtBuildToCookie 將指定類型編碼成jwt字串 並設置到cookie
// 返回jwt字串
func (j *JwtCookie[T]) JwtBuildToCookie(c *gin.Context, infoToJwt jwt.MapClaims) (string, error) {
	jwtStr, err := jwt.NewWithClaims(
		jwt.SigningMethodHS512,
		infoToJwt,
	).SignedString(j.jwtSecret)

	if err != nil {
		return "", err
	}
	c.SetCookie(j.cookieKey, jwtStr, 86400, "", "", false, true)
	return jwtStr, nil
}

func (j *JwtCookie[T]) Logout(c *gin.Context) {
	c.SetCookie(j.cookieKey, "", -1, "", "", false, true)
}

func (j *JwtCookie[T]) ParseJwt(jwtString string) (T, string, error) {
	var (
		memberInfo T
	)

	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(jwtString, claims, func(token *jwt.Token) (any, error) {
		return j.jwtSecret, nil
	})
	if err != nil {

		return memberInfo, "", err
	}
	memberInfo, err = j.ParseFunc(claims)
	if err != nil {
		return memberInfo, "", err
	}
	return memberInfo, jwtString, nil
}

func (j *JwtCookie[T]) Parse(c *gin.Context) (T, string, error) {
	tokenStr, err := c.Cookie(j.cookieKey)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return *new(T), "", err
		}
		return *new(T), "", err
	}

	return j.ParseJwt(tokenStr)
}

// ParseSet 解析jwt並設置到gin.Context 返回解析後的資料
// err!=nil會回傳錯誤至客戶端 返回error!=nil時應該直接return
func (j *JwtCookie[T]) ParseSet(c *gin.Context) (T, string, error) {
	memberInfo, jwt, err := j.Parse(c)
	if err != nil {
		return memberInfo, "", err
	}
	c.Set(j.infoKey, memberInfo)
	return memberInfo, jwt, nil
}

// GetInfo 從gin.Context取得jwt解析後的資料
func (j *JwtCookie[T]) GetInfo(c *gin.Context) (T, error) {
	memberInfo, exist := c.Get(j.infoKey)
	if !exist {
		return *new(T), errors.New("memberInfo not found")
	}
	return memberInfo.(T), nil
}

// ParseSet 解析jwt並設置到gin.Context 返回解析後的資料
// err!=nil會回傳錯誤至客戶端 返回error!=nil時應該直接return
func (j *JwtCookie[T]) JwtRefresh(c *gin.Context) error {
	tokenStr, err := c.Cookie(j.cookieKey)
	if err != nil {
		foundation.FailResponse(c, platform_proto.ErrorCode_ERRORCODE_MISSING_TOKEN, "", "", err)
		return err
	}
	c.SetCookie(j.cookieKey, tokenStr, 86400, "", "", false, true)
	return nil
}
