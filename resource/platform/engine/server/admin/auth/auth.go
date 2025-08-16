package auth

import (
	"context"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	platform_proto "proto/platform/go"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

var ServerIns platform_proto.LogicAdminAuthServer = Server{}

type Server struct {
	platform_proto.UnimplementedLogicAdminAuthServer
}

// AdminLogin implements platform_proto.LogicAdminAuthServer.
func (Server) AdminLogin(_ context.Context, req *platform_proto.AdminLoginReq) (*platform_proto.LogicAdminLoginResp, error) {
	if req == nil || req.Account == "" || req.Password == "" {
		return &platform_proto.LogicAdminLoginResp{
			Resp: &platform_proto.AdminLoginResp{
				Data: &platform_proto.Response{
					ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
				},
			},
		}, nil
	}
	res := &platform_proto.LogicAdminLoginResp{
		Resp: &platform_proto.AdminLoginResp{},
	}

	// 同時需要知道是否有啟用TOTP 所以JOIN在同一次查詢
	adminAuth := &struct {
		general.AdminMemberAuth
		general.SysSiteSetting
	}{}
	if err := dbutil.DB.
		Model(adminAuth.AdminMemberAuth).
		Table(adminAuth.AdminMemberAuth.TableName()+" as dma").
		Select("*").
		Where("dma.account = ?", req.Account).
		Joins("left join " + adminAuth.SysSiteSetting.TableName() + " ON TRUE").
		First(adminAuth).Error; err != nil {
		return &platform_proto.LogicAdminLoginResp{
			Resp: &platform_proto.AdminLoginResp{
				Data: &platform_proto.Response{
					ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_ACCOUNT_NOT_FOUND,
				},
			},
		}, nil
	}
	res.AdminId = int64(adminAuth.ID)
	res.Resp = &platform_proto.AdminLoginResp{
		AdminName: adminAuth.Account,
		TotpImg:   adminAuth.TotpSecretQrCode,
	}

	if adminAuth.LoginTotpEnable {
		if req.GetTotpCode() == "" {
			return &platform_proto.LogicAdminLoginResp{
				Resp: &platform_proto.AdminLoginResp{
					Data: &platform_proto.Response{
						ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_TOTP_ENABLE_BUT_NOT_SET,
					},
				},
			}, nil
		}
		if !totp.Validate(req.GetTotpCode(), adminAuth.TotpSecret) {
			return &platform_proto.LogicAdminLoginResp{
				Resp: &platform_proto.AdminLoginResp{
					Data: &platform_proto.Response{
						ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_TOTP_FAIL,
					},
					Permissions: []platform_proto.AdminPermission{},
				},
			}, nil
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(adminAuth.Password), []byte(req.Password)); err != nil {
		return &platform_proto.LogicAdminLoginResp{
			Resp: &platform_proto.AdminLoginResp{
				Data: &platform_proto.Response{
					ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_PASSWORD,
				},
			},
		}, nil
	}

	groupQuery := dbutil.DB.Select("group_id").
		Table(general.PermissionGroupAdminCombo{}.TableName()).
		Where("admin_id=?", adminAuth.ID)

	if err := dbutil.DB.Select("DISTINCT permission_id").
		Table(general.PermissionGroupItem{}.TableName()).
		Where("group_id IN (?)", groupQuery).
		Find(&res.Resp.Permissions).Error; err != nil {
		return nil, err
	}

	return res, nil
}

// AdminLogout implements platform_proto.LogicAdminAuthServer.
func (Server) AdminLogout(context.Context, *platform_proto.LogicEmptyReq) (*platform_proto.Empty, error) {
	return &platform_proto.Empty{}, nil //TODO
}

// AdminAuthPasswordReset implements platform_proto.LogicAdminAuthServer.
func (Server) AdminAuthPasswordReset(_ context.Context, req *platform_proto.LogicPasswordResetReq) (*platform_proto.Empty, error) {
	adminAuth := &general.AdminMemberAuth{}
	if err := dbutil.DB.
		Model(adminAuth).
		Where("id = ?", req.AdminBasic.AdminId).
		First(adminAuth).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_ACCOUNT_NOT_FOUND,
			},
		}, nil
	}
	if err := bcrypt.CompareHashAndPassword([]byte(adminAuth.Password), []byte(req.Req.OldPassword)); err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_PASSWORD,
			},
		}, nil
	}

	if err := dbutil.DB.Model(adminAuth).Update("password", foundation.BPassword(req.Req.NewPassword)).Error; err != nil {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER,
			},
		}, nil
	}
	return &platform_proto.Empty{}, nil
}
