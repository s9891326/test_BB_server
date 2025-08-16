package membermanger

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"
)

// MemberAccountDelete implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberAccountDelete(ctx context.Context, req *platform_proto.LogicIdReq) (*platform_proto.Empty, error) {
	member := general.PlatformMemberAuth{}
	find := dbutil.DB.Model(&member).Where("id = ?", req.Req.Id)
	if err := find.Find(&member).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}
	if find.RowsAffected == 0 {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_ACCOUNT_NOT_FOUND,
			},
		}, nil
	}
	if !member.IsTrial {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_MEMBER_ACCOUNT_DELETE_IS_NOT_TRIAL,
			},
		}, nil
	}
	if err := dbutil.DB.Model(&member).Unscoped().Delete("id=?", req.Req.Id).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode:    platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
				ErrorMessage: err.Error(),
			},
		}, nil
	}
	return &platform_proto.Empty{}, nil
}
