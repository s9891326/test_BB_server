package sitemanager

import (
	"context"
	"engine/server/admin"
	"engine/server/controller/third_party_pay"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
)

// PaymentChannelList implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) PaymentChannelList(_ context.Context, req *pb.LogicAdminPaymentChannelListReq) (*pb.AdminPaymentChannelListResp, error) {
	resp := &pb.AdminPaymentChannelListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminPaymentChannelListResp_PaymentChannel, 0),
	}

	query := dbutil.DB.Model(general.PaymentChannel{})
	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if req.Req.Status != pb.ActionType_ACTION_TYPE_UNDEFINED {
		query = query.Where("enable = ?", req.Req.Status == pb.ActionType_ACTION_TYPE_ADD)
	}

	if err := query.
		Order("sort").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// PaymentChannelChange implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) PaymentChannelChange(_ context.Context, req *pb.LogicAdminPaymentChannelChangeReq) (*pb.Empty, error) {
	if req.Req.Id == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing id value: %v", req.Req),
			},
		}, nil
	}

	paymentChannel := &general.PaymentChannel{}
	if err := dbutil.DB.First(&paymentChannel, req.Req.Id).Error; err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(paymentChannel).Update("enable", req.Req.Enable).Error; err != nil {
		return nil, err
	}

	third_party_pay.ChangePaymentStrategy(req.Req.Enable, req.Req.Id, paymentChannel.Name)

	return &pb.Empty{}, nil
}

// PaymentChannelSort implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) PaymentChannelSort(_ context.Context, req *pb.LogicSortReq) (*pb.Empty, error) {
	items := admin.GetSortItems(req.Req.Items)

	for _, item := range items {
		if err := dbutil.DB.Model(&general.PaymentChannel{}).
			Where("id = ?", item.Id).
			Update("sort", item.Sort).Error; err != nil {
			return nil, err
		}
	}
	return &pb.Empty{}, nil
}
