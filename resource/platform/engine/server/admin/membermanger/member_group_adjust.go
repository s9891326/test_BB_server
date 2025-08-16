package membermanger

import (
	"context"
	"foundation/dbutil"
	"foundation/general"
	"gorm.io/gorm"
	platform_proto "proto/platform/go"
)

// MemberGroupAdjust implements platform_proto.LogicAdminMemberServer.
func (s Server) MemberGroupAdjust(_ context.Context, req *platform_proto.LogicAdminMemberGroupAdjustReq) (
	*platform_proto.Empty, error) {
	updateData := map[string]any{}
	if req.Req.GetGroupName() != "" {
		updateData["name"] = req.Req.GetGroupName()
	}

	if req.Req.GetGroupDescription() != "" {
		updateData["description"] = req.Req.GetGroupDescription()
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if len(updateData) > 0 {
			if err := tx.Model(&general.MemberGroup{}).
				Where("id = ?", req.Req.GroupId).
				Updates(updateData).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&general.MemberGroupCombo{}).
			Where("group_id = ?", req.Req.GroupId).
			Delete(&general.MemberGroupCombo{}).Error; err != nil {
			return err
		}

		if err := saveMemberGroup(tx, req.Req.AddAccount, uint(req.Req.GroupId)); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}
