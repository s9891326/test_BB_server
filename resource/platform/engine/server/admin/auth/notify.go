package auth

import (
	"context"
	"fmt"
	//"foundation/redisutil/notifysettingscache"
	pb "proto/platform/go"
)

var (
	notifyRedirectUrl = map[pb.AdminPermission]string{
		// 通知跳轉到後台的帳變審核
		pb.AdminPermission_PERMISSION_PAYMENT_BALANCE_CHANGE_REVIEW: "/fund/mutate-approval",
	}
)

// GetNotify implements platform_proto.LogicAdminAuthServer
func (Server) GetNotify(_ context.Context, req *pb.LogicEmptyReq) (*pb.AdminNotifyResp, error) {
	resp := &pb.AdminNotifyResp{
		Notify: make([]*pb.AdminNotifyResp_Notify, 0),
	}

	//result, err := notifysettingscache.GetAdminNotify(general.AdminId(req.AdminBasic.AdminId))
	//if err != nil {
	//	return nil, err
	//}
	//for k, v := range result {
	//	resp.Notify = append(resp.Notify, &pb.AdminNotifyResp_Notify{
	//		Id:    k,
	//		Count: v,
	//	})
	//}

	return resp, nil
}

// ReadNotify implements platform_proto.LogicAdminAuthServer
func (Server) ReadNotify(_ context.Context, req *pb.LogicIdReq) (*pb.AdminReadNotifyResp, error) {
	adminPermission := pb.AdminPermission(req.Req.Id)
	resp := &pb.AdminReadNotifyResp{}

	if resp.RedirectUrl = notifyRedirectUrl[adminPermission]; resp.RedirectUrl == "" {
		return &pb.AdminReadNotifyResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("Id: %d not in notify redirect url mapping.", req.Req.Id),
			},
		}, nil
	}

	//if err := notifysettingscache.ReadNotify(general.AdminId(req.AdminBasic.AdminId), adminPermission); err != nil {
	//	return nil, err
	//}

	return resp, nil
}
