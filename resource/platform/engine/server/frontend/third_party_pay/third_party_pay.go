package third_party_pay

import (
	"context"
	"engine/server/admin/paymentmanager"
	"engine/server/admin/sitemanager"
	"engine/server/controller/third_party_pay"
	"fmt"
	"foundation"
	"foundation/defaultvalue"
	"foundation/general"
	pb "proto/platform/go"
	"time"
)

var ServerIns pb.LogicThirdPartyPayServiceServer = Server{}

type Server struct {
	pb.UnimplementedLogicThirdPartyPayServiceServer
}

// DepositList implements platform_proto.LogicThirdPartyPayServiceServer.
func (Server) DepositList(_ context.Context, req *pb.LogicFrontDepositListReq) (*pb.AdminDepositListResp, error) {
	// 最多查90天內
	if req.Req.StartAt < time.Now().Add(-time.Hour*24*30*3).Unix() {
		return &pb.AdminDepositListResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
				ErrorMessage: fmt.Sprintf("The query time range is limited to date wintin 90 days"),
			},
		}, nil
	}

	res, err := paymentmanager.ServerIns.DepositList(context.Background(),
		&pb.LogicAdminDepositListReq{
			AdminBasic: &pb.AdminBasic{
				AdminId: int32(defaultvalue.FrontCall.ID),
			},
			Req: &pb.AdminDepositListReq{
				Page:     0,
				PageSize: 99999,
				Status:   req.Req.Status,
				MemberId: &req.MemberBasic.MemberId,
				StartAt:  &req.Req.StartAt,
				EndAt:    &req.Req.EndAt,
			},
		})
	if err != nil {
		return nil, err
	}
	for k := range res.Items {
		res.Items[k].Id = 0
	}
	return res, nil
}

// PaymentChannelList implements platform_proto.LogicThirdPartyPayServiceServer.
func (Server) PaymentChannelList(ctx context.Context, _ *pb.LogicFrontEmptyReq) (*pb.AdminPaymentChannelListResp, error) {
	resp, err := sitemanager.ServerIns.PaymentChannelList(ctx, &pb.LogicAdminPaymentChannelListReq{
		AdminBasic: &pb.AdminBasic{
			AdminId: int32(defaultvalue.FrontCall.ID),
		},
		Req: &pb.AdminPaymentChannelListReq{
			Page:     0,
			PageSize: 1000,
			Status:   pb.ActionType_ACTION_TYPE_ADD,
		},
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// ThirdPartyPayCreateOrder implements platform_proto.LogicThirdPartyPayServiceServer.
// 創建訂單
func (Server) ThirdPartyPayCreateOrder(_ context.Context, req *pb.LogicThirdPartyPayCreateOrderReq) (*pb.FrontThirdPartyPayCreateOrderResp, error) {
	resp := &pb.FrontThirdPartyPayCreateOrderResp{
		Data: &pb.Response{},
	}

	pStrategy, err := third_party_pay.GetPaymentStrategy(req.Req.ChannelId)
	if err != nil {
		return &pb.FrontThirdPartyPayCreateOrderResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: err.Error(),
			},
		}, nil
	}

	pStrategy.CreateOrder(req, resp)
	return resp, nil
}

// ThirdPartyPayQueryOrder implements platform_proto.LogicThirdPartyPayServiceServer.
// 查詢訂單
func (Server) ThirdPartyPayQueryOrder(ctx context.Context, req *pb.LogicThirdPartyPayQueryOrderReq) (*pb.AdminDepositQueryResp, error) {
	resp, err := paymentmanager.ServerIns.DepositQuery(ctx,
		&pb.LogicAdminDepositQueryReq{
			AdminBasic: &pb.AdminBasic{
				AdminId: int32(defaultvalue.FrontCall.ID),
			},
			Req: &pb.AdminDepositQueryReq{
				OrderId:   req.Req.OrderId,
				ChannelId: req.Req.ChannelId,
			},
		})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// ThirdPartyPayFiqhCallback implements platform_proto.LogicThirdPartyPayServiceServer.
// Fiqh callback處理
func (Server) ThirdPartyPayFiqhCallback(_ context.Context, req *pb.LogicFrontThirdPartyPayFiqhCallbackReq) (*pb.EmptyStr, error) {
	// status (0:充值中、1:充值成功、-1:取消)
	foundation.Info("callback req: ", req.Req)
	if req.Req.Status == "1" {
		if err := third_party_pay.AfterQuerySuccess(
			req.Req.MerchantOrderNo,
			pb.OrderStatus_ORDER_FINISHED,
			general.CurrencyBullet, // 儲值進來的都會是以子彈為單位
			req.Req.Amount,
		); err != nil {
			foundation.Error("ThirdPartyPayFiqhCallback error: ", err)
			return &pb.EmptyStr{Message: "ERROR"}, nil
		}
	}

	return &pb.EmptyStr{Message: "SUCCESS"}, nil
}

type SanHuoHuoReq struct {
	OrderStatus int32  `form:"orderStatus"` // 業務狀態碼(Number,0:待支付;1:付款成功;2:已退款;)
	Msg         string `form:"msg"`         // 描述訊息
	Mchid       string `form:"mchid"`       // 商家編號
	PayOrderId  string `form:"payOrderId"`  // 付款通路訂單號
	MchOrderNo  string `form:"mchOrderNo"`  // 商家訂單編號
	Total       string `form:"total"`       // 金額
	PayTime     int64  `form:"payTime"`     // 支付時間(13位數時間戳記)
	Sign        string `form:"sign"`        // MD5加密結果
}

// ThirdPartyPaySanHuoHuoCallback sanhuohuo callback處理
func ThirdPartyPaySanHuoHuoCallback(_ context.Context, req *SanHuoHuoReq) (int, error) {
	foundation.Info("callback req: ", req)

	// verify sign
	data := map[string]any{
		"orderStatus": req.OrderStatus,
		"msg":         req.Msg,
		"mchid":       req.Mchid,
		"payOrderId":  req.PayOrderId,
		"mchOrderNo":  req.MchOrderNo,
		"total":       req.Total,
		"payTime":     req.PayTime,
	}
	sign := third_party_pay.NnsGenerateSign(data)
	if sign != req.Sign {
		foundation.Error("ThirdPartyPaySanHuoHuoCallback error: sign error")
		return 0, nil
	}

	// status (0:充值中、1:充值成功、-1:取消)
	if req.OrderStatus == 1 {
		if err := third_party_pay.AfterQuerySuccess(
			req.MchOrderNo,
			pb.OrderStatus_ORDER_FINISHED,
			general.CurrencyBullet, // 儲值進來的都會是以子彈為單位
			req.Total,
		); err != nil {
			foundation.Error("ThirdPartyPayFiqhCallback error: ", err)
			return 0, nil
		}
	}

	return 1, nil
}
