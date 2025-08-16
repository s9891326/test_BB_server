package backend

import (
	"context"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/totputil"
	platform_proto "proto/platform/go"

	"gorm.io/gorm"
)

var ServerIns platform_proto.LogicBackendManagementServiceServer = Server{}

type Server struct {
	platform_proto.UnimplementedLogicBackendManagementServiceServer
}

// AdminDelete implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) AdminDelete(ctx context.Context, req *platform_proto.LogicIdReq) (*platform_proto.Empty, error) {
	err := dbutil.DB.Model(&general.AdminMemberAuth{}).Where("id = ?", req.Req.Id).Delete(&general.AdminMemberAuth{}).Error
	if err != nil {
		return nil, err
	}
	return &platform_proto.Empty{}, nil
}

// AdminPermissionsEdit implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) AdminPermissionsEdit(ctx context.Context, req *platform_proto.LogicAdminPermissionsEditReq) (*platform_proto.Empty, error) {
	err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("admin_id = ?", req.Req.Id).Delete(&general.PermissionGroupAdminCombo{}).Error; err != nil {
			return err
		}
		var combos []general.PermissionGroupAdminCombo
		for _, v := range req.Req.PermissionsGroupIds {
			combos = append(combos, general.PermissionGroupAdminCombo{
				AdminId: general.AdminId(req.Req.Id),
				GroupId: uint(v),
			})
		}
		if err := tx.CreateInBatches(&combos, 500).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &platform_proto.Empty{}, nil
}

// AdminPasswordReset implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) AdminPasswordReset(ctx context.Context, req *platform_proto.LogicAdminSitePasswordResetReq) (*platform_proto.Empty, error) {
	if err := dbutil.DB.Model(&general.AdminMemberAuth{}).
		Where("id = ?", req.Req.Id).
		Update("password", foundation.BPassword(req.Req.NewPassword)).Error; err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}

// AdminCreate implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) AdminCreate(ctx context.Context, req *platform_proto.LogicAdminCreateReq) (*platform_proto.Empty, error) {
	key, pngQrCode, err := totputil.Generate(req.Req.Account)
	if err != nil {
		return nil, err
	}
	newAdmin := general.AdminMemberAuth{
		Account:          req.Req.Account,
		Password:         foundation.BPassword(req.Req.Password),
		TotpSecretQrCode: pngQrCode,
		TotpSecret:       key,
	}

	var groupCount int64
	err = dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&newAdmin).Error; err != nil {
			return err
		}

		if err := tx.Model(general.PermissionGroup{}).Where("id in ?", req.Req.PermissionsGroupIds).Count(&groupCount).Error; err != nil {
			return err
		}

		if int(groupCount) != len(req.Req.PermissionsGroupIds) {
			return errors.New("permission group count not match")
		}

		var combos []general.PermissionGroupAdminCombo
		for _, v := range req.Req.PermissionsGroupIds {
			combos = append(combos, general.PermissionGroupAdminCombo{
				AdminId: general.AdminId(newAdmin.ID),
				GroupId: uint(v),
			})
		}

		if err := tx.CreateInBatches(&combos, 500).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}

// AdminList implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) AdminList(ctx context.Context, req *platform_proto.LogicAdminListReq) (*platform_proto.AdminListResp, error) {
	res := &platform_proto.AdminListResp{
		Data:  &platform_proto.Response{},
		Items: []*platform_proto.AdminListResp_Admin{},
	}

	if err := dbutil.DB.Model(&general.AdminMemberAuth{}).
		Count(&res.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	err := dbutil.DB.Model(&general.AdminMemberAuth{}).Table(general.AdminMemberAuth{}.TableName() + " daa").
		Select("daa.id, daa.account, string_agg(pg.name,',') as permissions_groups").
		Joins(fmt.Sprintf("LEFT JOIN %s pgc ON pgc.admin_id=daa.id", general.PermissionGroupAdminCombo{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s pg ON pgc.group_id=pg.id", general.PermissionGroup{}.TableName())).
		Group("daa.id, daa.account").
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Limit(int(req.Req.PageSize)).Find(&res.Items).Error
	if err != nil {
		return nil, err
	}

	return res, nil
}

// AdminTOTPList implements platform_proto.LogicBackendManagementServiceServer.
func (s Server) AdminTOTPList(ctx context.Context, req *platform_proto.LogicIdReq) (*platform_proto.AdminTOTPListResp, error) {
	var member *general.AdminMemberAuth
	if err := dbutil.DB.Model(member).
		Where("id = ?", req.Req.Id).
		Select("totp_secret_qr_code", "totp_secret").
		First(&member).Error; err != nil {
		return nil, err
	}
	password := totputil.GenerateTOTPCode(member.TotpSecret)
	return &platform_proto.AdminTOTPListResp{
		TotpImg:  member.TotpSecretQrCode,
		TotpCode: password,
	}, nil
}
