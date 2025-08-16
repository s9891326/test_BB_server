package third_party_pay

import (
	"bytes"
	"crypto/aes"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/httputil"
	"front/config"
	"github.com/shopspring/decimal"
	pb "proto/platform/go"
	"sort"
	"strconv"
	"strings"
	"time"
)

// API文件:https://docs.sanhuohuo.top/doc
const (
	nnsMerchantId = "" // 商户编号
	nnsMd5Key     = "" // MD5密钥
	nnsAesKey     = "" // AES密钥
	nnsBaseURL    = ""
)

type ResponseCode int

const (
	// Success 成功(注意code为全局状态码，代表服务成功响应，业务接口是否成功需要结合subCode判断)
	Success ResponseCode = 1000
	// ParamError 参数错误
	ParamError ResponseCode = 1002
	// RateLimit 操作频率超限
	RateLimit ResponseCode = 1003
	// SignError sign错误
	SignError ResponseCode = 1004
	// AuthError 请求头的auth错误
	AuthError ResponseCode = 1005
	// IPBlacklist ip黑名单
	IPBlacklist ResponseCode = 1006
	// AccountAbnormal 账户异常
	AccountAbnormal ResponseCode = 1007
	// SystemError 其他系统错误
	SystemError ResponseCode = 1999
)

// responseMessages 错误码对应的描述信息
var responseMessages = map[ResponseCode]string{
	Success:         "成功",
	ParamError:      "参数错误",
	RateLimit:       "操作频率超限",
	SignError:       "sign错误",
	AuthError:       "请求头的auth错误",
	IPBlacklist:     "ip黑名单",
	AccountAbnormal: "账户异常",
	SystemError:     "其他系统错误",
}

type sanhuohuoStrategy struct{}

type nnsCreateOrderModel struct {
	Code    int    `json:"code"`
	Ms      int    `json:"ms"`
	SubCode int    `json:"subCode"`
	Msg     string `json:"msg"`
	Data    struct {
		Key     string `json:"key"`
		Mode    int    `json:"mode"`
		OrderId string `json:"orderId"`
		PayUrl  string `json:"payUrl"`
	} `json:"data"`
}

type nnsQueryOrderModel struct {
	Code    int    `json:"code"`
	Ms      int    `json:"ms"`
	SubCode int    `json:"subCode"`
	Msg     string `json:"msg"`
	Data    struct {
		List []struct {
			CreateTime          int     `json:"createTime"`
			NextMerId           string  `json:"nextMerId"`
			NextMerchantOrderId string  `json:"nextMerchantOrderId"`
			OrderStatus         int     `json:"orderStatus"`
			PayMoney            float64 `json:"payMoney"`
			PayOrder            string  `json:"payOrder"`
			PayTypeKey          string  `json:"payTypeKey"`
			UpdateOrderTime     int     `json:"updateOrderTime"`
		} `json:"list,omitempty"`
	} `json:"data"`
}

const qrcodePrefix = "data:image/png;base64,"

var allowAmount = []string{"30", "50", "100", "200", "300", "500", "1000", "2000"}

// CreateOrder 創建sanhuohuo訂單
func (s sanhuohuoStrategy) CreateOrder(req *pb.LogicThirdPartyPayCreateOrderReq, resp *pb.FrontThirdPartyPayCreateOrderResp) {
	if req.Req.Amount == "" {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_MISSING_PARAMETER
		resp.Data.ErrorMessage = "missing amount parameter"
		return
	}

	// 確認是否是允許的支付金額
	allow := false
	for _, amount := range allowAmount {
		if amount == req.Req.Amount {
			allow = true
			break
		}
	}

	if !allow {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_NOT_ALLOW_AMOUNT
		resp.Data.ErrorMessage = "unsupported amount"
		return
	}

	auth, err := aesEncryptECB(nnsMerchantId, nnsAesKey)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	orderId := foundation.GenerateOrderID()
	total, err := decimal.NewFromString(req.Req.Amount)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}
	data := map[string]any{
		"mchOrderId": orderId,
		"type":       13, // 11:支付宝APP;12:支付宝H5;13:支付宝PC扫码; 21:微信APP;22:微信H5;23:微信PC;24:微信小程序;25:微信公众号
		"total":      total.Round(2).StringFixed(2),
		"title":      "訂單",
		"timestamp":  time.Now().UnixNano() / int64(time.Millisecond),
		"qrcode":     true,
		"notifyUrl":  config.Cache.SanHuoHuoPaymentNotifyURL,
	}
	sign := NnsGenerateSign(data)
	data["sign"] = sign

	header := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"auth":         auth,
	}
	foundation.Info("sanhuohuo data: ", data, ", header: ", header)
	result, err := httputil.DoPostRequest[nnsCreateOrderModel](
		fmt.Sprintf("%s/v4/order/create", nnsBaseURL),
		data,
		header,
	)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_CREATE_ORDER
		resp.Data.ErrorMessage = err.Error()
		return
	}

	if result.Code != 1000 || result.Msg != "success" {
		foundation.Error("Sanhuohuo create order failed, result: ", result)
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_CREATE_ORDER
		switch result.Msg {
		case "total error":
			resp.Data.ErrorMessage = "輸入金額錯誤(不可為整數)"
		case "system error":
			resp.Data.ErrorMessage = "系統錯誤"
		default:
			//resp.Data.ErrorMessage = result.Msg
			resp.Data.ErrorMessage = getMessage(result.Code)
		}
		return
	}

	if err := dbutil.DB.Create(&general.TopUpLog{
		MemberId:  general.MemberId(req.MemberBasic.MemberId),
		OrderId:   &orderId,
		ChannelId: uint(req.Req.ChannelId),
		Amount:    total,
		Status:    pb.OrderStatus_ORDER_UNFINISHED,
	}).Error; err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	resp.PayUrl = qrcodePrefix + result.Data.PayUrl
	resp.OrderId = orderId
}

// QueryOrder 查詢sanhuohuo訂單
func (s sanhuohuoStrategy) QueryOrder(orderId string, resp *pb.AdminDepositQueryResp) {
	auth, err := aesEncryptECB(nnsMerchantId, nnsAesKey)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	data := map[string]any{
		"orderIds":  orderId,
		"sType":     1,
		"timestamp": time.Now().UnixNano() / int64(time.Millisecond),
	}
	sign := NnsGenerateSign(data)
	data["sign"] = sign

	header := map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
		"auth":         auth,
	}
	result, err := httputil.DoPostRequest[nnsQueryOrderModel](
		fmt.Sprintf("%s/v4/order/findBatchOrder", nnsBaseURL),
		data,
		header,
	)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_CREATE_ORDER
		resp.Data.ErrorMessage = err.Error()
		return
	}

	if result.Code != 1000 {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_CREATE_ORDER
		resp.Data.ErrorMessage = result.Msg
		return
	}

	dataResult := result.Data.List[0]

	status := pb.OrderStatus_ORDER_UNFINISHED
	if dataResult.OrderStatus == 1 {
		status = pb.OrderStatus_ORDER_FINISHED
	}

	amount := strconv.FormatFloat(dataResult.PayMoney, 'f', 2, 64)
	if err := AfterQuerySuccess(orderId, status, general.CurrencyBullet, amount); err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	if err := loadOrderInfo(orderId, resp); err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}
}

// aesEncryptECB AES ECB 模式 + PKCS5 Padding
func aesEncryptECB(src string, key string) (string, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}

	blockSize := block.BlockSize()
	padding := blockSize - len(src)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	plain := append([]byte(src), padText...)

	encrypted := make([]byte, len(plain))
	for start := 0; start < len(plain); start += blockSize {
		block.Encrypt(encrypted[start:start+blockSize], plain[start:start+blockSize])
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// NnsGenerateSign 生成sign
func NnsGenerateSign(data map[string]any) string {
	// 根據key來排序並排除空值
	var keys []string
	for k, v := range data {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	var result []string
	for _, k := range keys {
		result = append(result, fmt.Sprintf("%s=%v", k, data[k]))
	}
	sorted := strings.Join(result, "&")
	concat := sorted + nnsMd5Key

	// MD5 小寫
	hash := md5.Sum([]byte(concat))
	return hex.EncodeToString(hash[:])
}

// getMessage 獲取錯誤碼對應的描述信息
func getMessage(code int) string {
	if msg, ok := responseMessages[ResponseCode(code)]; ok {
		return msg
	}
	return fmt.Sprintf("未知錯誤碼: %d", code)
}
