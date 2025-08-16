package membermanger

import (
	"context"
	"engine/server/controller"
	"foundation"
	"foundation/dbutil"
	platform_proto "proto/platform/go"
)

// MemberAccountCreation implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberAccountCreation(_ context.Context, req *platform_proto.LogicAdminMemberAccountCreationReq) (
	*platform_proto.Empty, error) {
	if req.Req == nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}

	if code, err := controller.CreateMember(
		dbutil.DB,
		req.Req.Account,
		req.Req.Password,
		req.Req.IsTrial); err != nil {
		foundation.Error("MemberAccountCreation Failed to create member account:", err)
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: code,
			},
		}, nil
	}

	return &platform_proto.Empty{}, nil
}
