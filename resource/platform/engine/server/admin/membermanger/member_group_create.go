package membermanger

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

// MemberGroupCreate implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberGroupCreate(_ context.Context, req *platform_proto.LogicAdminMemberGroupCreateReq) (
	*platform_proto.Empty, error) {
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		newGroup := general.MemberGroup{
			Name:        req.Req.GroupName,
			Description: req.Req.GroupDescription,
		}
		if err := tx.Model(general.MemberGroup{}).Create(&newGroup).Error; err != nil {
			return err
		}

		if err := saveMemberGroup(tx, req.Req.AccountList, newGroup.ID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}

	return &platform_proto.Empty{}, nil
}
