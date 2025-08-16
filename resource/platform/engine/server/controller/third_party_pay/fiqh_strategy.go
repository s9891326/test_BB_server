package third_party_pay

import (
	"crypto/md5"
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

const (
	fiqhMerchantId = ""
	fiqhKey        = ""
	fiqhChannelId  = ""
)

// API文件:http://47.242.174.23/payment-docs/#/pay_in/pay_in
type fiqhStrategy struct{}

type fiqhCreateOrderModel struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		RespHandler     int     `json:"respHandler"`
		Result          string  `json:"result"`
		PlatformOrderNo int     `json:"platformOrderNo"`
		MerchantOrderNo string  `json:"merchantOrderNo"`
		Amount          float64 `json:"amount"`
		CreatedAt       string  `json:"createdAt"`
	} `json:"data"`
}

type fiqhQueryOrderModel struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		PlatformOrderNo string  `json:"platformOrderNo"`
		MerchantId      int     `json:"merchantId"`
		MerchantOrderNo string  `json:"merchantOrderNo"`
		Currency        string  `json:"currency"`
		Amount          float64 `json:"amount"`
		Status          int     `json:"status"`
		Type            int     `json:"type"`
	} `json:"data"`
}

// CreateOrder 創建FiqhStrategy訂單
func (s fiqhStrategy) CreateOrder(req *pb.LogicThirdPartyPayCreateOrderReq, resp *pb.FrontThirdPartyPayCreateOrderResp) {
	if req.Req.Amount == "" || req.ClientIp == "" {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_MISSING_PARAMETER
		resp.Data.ErrorMessage = "missing amount or client_ip parameter"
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
		"merchantOrderNo": orderId,
		"type":            "1", // 1：支付 2：代付
		"amount":          total.Round(2).StringFixed(2),
		"timestamp":       strconv.FormatInt(time.Now().UnixMilli(), 10),
		"clientIp":        req.ClientIp,
		"channelId":       fiqhChannelId,
		"notifyUrl":       config.Cache.FiqhPaymentNotifyURL,
	}
	sign := fiqhGenerateSign(data, fiqhKey)

	header := map[string]string{
		"Content-Type": "application/json",
		"sign":         sign,
		"merchantId":   fiqhMerchantId,
	}
	foundation.Info("data: ", data, ", header: ", header)
	result, err := httputil.DoPostRequest[fiqhCreateOrderModel](
		"https://oqnxafq.fiqhf9mqwpf.com/payment-api/merchant/create",
		data,
		header,
	)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	if result.Code != 200 || result.Msg != "成功" {
		foundation.Error("FiqhCreateOrder error: ", result)
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_CREATE_ORDER
		resp.Data.ErrorMessage = result.Msg
		return
	}

	if err := dbutil.DB.Create(&general.TopUpLog{
		MemberId:  general.MemberId(req.MemberBasic.MemberId),
		OrderId:   &result.Data.MerchantOrderNo,
		ChannelId: uint(req.Req.ChannelId),
		Amount:    decimal.NewFromFloat(result.Data.Amount),
		Status:    pb.OrderStatus_ORDER_UNFINISHED,
	}).Error; err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	resp.PayUrl = result.Data.Result
	resp.OrderId = result.Data.MerchantOrderNo
}

func (s fiqhStrategy) QueryOrder(orderId string, resp *pb.AdminDepositQueryResp) {
	data := map[string]any{
		"merchantOrderNo": orderId,
		"timestamp":       strconv.FormatInt(time.Now().UnixMilli(), 10),
		"type":            "1",
	}
	sign := fiqhGenerateSign(data, fiqhKey)
	foundation.Info("data: ", data)

	header := map[string]string{
		"Content-Type": "application/json",
		"sign":         sign,
		"merchantId":   fiqhMerchantId,
	}
	result, err := httputil.DoPostRequest[fiqhQueryOrderModel](
		"https://oqnxafq.fiqhf9mqwpf.com/payment-api/merchant/detail",
		data,
		header,
	)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	if result.Code != 200 || result.Msg != "成功" {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_THIRDPARTYPAY_CREATE_ORDER
		resp.Data.ErrorMessage = result.Msg
		return
	}

	status := pb.OrderStatus_ORDER_UNFINISHED
	if result.Data.Status == 1 {
		status = pb.OrderStatus_ORDER_FINISHED
	}

	amount := strconv.FormatFloat(result.Data.Amount, 'f', 2, 64)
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

// fiqhGenerateSign 生成sign
func fiqhGenerateSign(data map[string]any, key string) string {
	// 1. 排序 keys
	var keys []string
	for k, v := range data {
		// 2. 排除值為空的欄位
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	// 3. 拼接 value
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(fmt.Sprintf("%s", data[k]))
	}

	// 4. 加上密鑰
	sb.WriteString(key)

	// 5. MD5 加密
	hash := md5.Sum([]byte(sb.String()))
	signature := strings.ToUpper(hex.EncodeToString(hash[:]))

	return signature
}
