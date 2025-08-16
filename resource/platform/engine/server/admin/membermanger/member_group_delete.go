package membermanger

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

// MemberGroupDelete implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberGroupDelete(ctx context.Context, req *platform_proto.LogicIdReq) (*platform_proto.Empty, error) {

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.
			Model(&general.MemberGroup{}).
			Delete(&general.MemberGroup{}, req.Req.Id).Error
		if err != nil {
			return err
		}

		err = tx.
			Model(&general.MemberGroupCombo{}).
			Delete(&general.MemberGroupCombo{}, req.Req.Id).Error
		if err != nil {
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
