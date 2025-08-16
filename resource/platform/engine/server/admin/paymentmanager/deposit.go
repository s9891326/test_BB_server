package paymentmanager

import (
	"context"
	"engine/server/controller/third_party_pay"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"time"
)

var ServerIns pb.LogicAdminPaymentManagementServiceServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminPaymentManagementServiceServer
}

// DepositList implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (s Server) DepositList(_ context.Context, req *pb.LogicAdminDepositListReq) (*pb.AdminDepositListResp, error) {
	resp := &pb.AdminDepositListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.Deposit, 0),
	}

	query := dbutil.DB.Table(general.TopUpLog{}.TableName() + " ltu").
		Select(`
			ltu.id,
			ltu.order_id,
			ltu.channel_id,
			dpc.name as channel_name,
			ltu.amount,
			mda.account,
			mda.steam_id,
			EXTRACT(EPOCH FROM ltu.created_at)::bigint AS create_at,
			GREATEST(EXTRACT(EPOCH FROM ltu.finished_at)::bigint, 0) AS finish_at,
			ltu.status`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS mda ON mda.id = ltu.member_id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dpc ON dpc.id = ltu.channel_id", general.PaymentChannel{}.TableName()))

	if req.Req.GetSearchKeyword() != "" {
		key := "%" + req.Req.GetSearchKeyword() + "%"
		query.Where(
			"mda.account LIKE ? OR mda.steam_id LIKE ? OR mda.number LIKE ? OR ltu.order_id = ?",
			key, key, key, req.Req.GetSearchKeyword())
	}

	if req.Req.GetMemberId() != 0 {
		query.Where("ltu.member_id = ?", req.Req.GetMemberId())
	}

	if req.Req.Status != pb.OrderStatus_ORDER_STATUS_ZERO {
		query.Where("status = ?", req.Req.Status)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminDepositListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("ltu.created_at >= ? AND ltu.created_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("ltu.id DESC").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// DepositQuery implements platform_proto.LogicAdminPaymentManagementServiceServer.
func (s Server) DepositQuery(_ context.Context, req *pb.LogicAdminDepositQueryReq) (*pb.AdminDepositQueryResp, error) {
	if req.Req.OrderId == "" {
		return &pb.AdminDepositQueryResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing order_id value: %v", req.Req),
			},
		}, nil
	}

	resp := &pb.AdminDepositQueryResp{
		Data: &pb.Response{},
		Item: &pb.Deposit{},
	}

	pStrategy, err := third_party_pay.GetPaymentStrategy(req.Req.ChannelId)
	if err != nil {
		return &pb.AdminDepositQueryResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("unsupported channel id: %v", req.Req.ChannelId),
			},
		}, nil
	}

	pStrategy.QueryOrder(req.Req.OrderId, resp)
	return resp, nil
}
