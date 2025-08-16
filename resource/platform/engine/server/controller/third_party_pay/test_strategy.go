package third_party_pay

import (
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"front/config"
	"github.com/shopspring/decimal"
	pb "proto/platform/go"
)

// testStrategy 模擬充值邏輯的測試渠道
type testStrategy struct{}

// CreateOrder 創建testStrategy訂單
func (t testStrategy) CreateOrder(req *pb.LogicThirdPartyPayCreateOrderReq, resp *pb.FrontThirdPartyPayCreateOrderResp) {
	total, _ := decimal.NewFromString(req.Req.Amount)

	orderId := foundation.GenerateOrderID()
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

	if err := AfterQuerySuccess(orderId, pb.OrderStatus_ORDER_FINISHED, general.CurrencyBullet, req.Req.Amount); err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}

	resp.PayUrl = config.Cache.FrontendURL
	resp.OrderId = orderId
}

// QueryOrder 創建testStrategy訂單
func (t testStrategy) QueryOrder(orderId string, resp *pb.AdminDepositQueryResp) {
	if err := loadOrderInfo(orderId, resp); err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return
	}
}
