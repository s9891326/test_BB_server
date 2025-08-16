package sitemanager

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	//"foundation/redisutil/notifysettingscache"
	pb "proto/platform/go"
	"time"

	"gorm.io/gorm"
)

type NotifyMemberGroupGetter interface {
	GetGroupNames() []string
	GetAccounts() []string
}

// NotifyList implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) NotifyList(_ context.Context, req *pb.LogicAdminNotifyListReq) (*pb.AdminNotifyListResp, error) {
	resp := &pb.AdminNotifyListResp{
		Items: make([]*pb.AdminNotifyListResp_NotifyList, 0),
	}

	query := dbutil.DB.Model(general.Notify{}).
		Table(general.Notify{}.TableName() + " da").
		Select(`
			da.id,
			da.title,
			da.content,
			da.status,
			EXTRACT(EPOCH FROM da.at)::bigint AS at,
			(
				SELECT string_agg(dma.account, ',')
				FROM unnest(da.member_ids) as member_id
				LEFT JOIN data_members_auth as dma ON dma.id = member_id
			) AS accounts,
			(
				SELECT string_agg(dmg.name, ',')
				FROM unnest(da.group_ids) as group_id
				LEFT JOIN data_member_group as dmg ON dmg.id = group_id
			) AS group_names`)

	if req.Req.GetSearchKeyword() != "" {
		query.Where("da.title LIKE ?", "%"+req.Req.GetSearchKeyword()+"%")
	}

	if req.Req.GetStatus() != pb.NotifyStatus_NOTIFY_STATUS_ZERO {
		query.Where("dma.status = ?", req.Req.GetStatus())
	}

	if err := query.
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("da.id").
		Scan(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// NotifyCreate implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) NotifyCreate(_ context.Context, req *pb.LogicAdminNotifyCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Title", "Content", "At")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	var groupIds, memberIds []uint64
	if err := getMemberIdsAndGroupIds(req.Req, &groupIds, &memberIds); err != nil {
		return nil, err
	}

	if len(groupIds) == 0 && len(memberIds) == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("No group id or member id found in request"),
			},
		}, nil
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		newNotify := &general.Notify{
			Title:     req.Req.Title,
			Content:   req.Req.Content,
			MemberIds: memberIds,
			GroupIds:  groupIds,
			At:        time.Unix(req.Req.At, 0),
		}
		if err := tx.Create(&newNotify).Error; err != nil {
			return err
		}

		//return notifysettingscache.AddNotificationSchedule([]notifysettingscache.NotificationSchedule{
		//	{
		//		Id: int64(newNotify.ID),
		//		At: newNotify.At,
		//	},
		//})
		return nil

	}); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// NotifyUpdate implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) NotifyUpdate(_ context.Context, req *pb.LogicAdminNotifyUpdateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Title", "Content", "At", "Id")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	var notify general.Notify
	if err := dbutil.DB.Model(general.Notify{}).
		Where("id = ?", req.Req.Id).
		First(&notify).Error; err != nil {
		return nil, err
	}

	// 已發送的通知無法編輯
	if notify.Status == pb.NotifyStatus_NOTIFY_STATUS_DONE {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("Sent notifications can't be update"),
			},
		}, nil
	}

	// 發送/編輯通知的時間，不能選得比當前時間還早
	if req.Req.At < time.Now().Unix() {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_PARAMETER,
				ErrorMessage: fmt.Sprintf("At parameter must be greater than now"),
			},
		}, nil
	}

	var groupIds, memberIds []uint64
	if err := getMemberIdsAndGroupIds(req.Req, &groupIds, &memberIds); err != nil {
		return nil, err
	}
	if len(groupIds) == 0 && len(memberIds) == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("No group id or member id found in request"),
			},
		}, nil
	}
	dbutil.DB.Model(notify).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(notify).Updates(&general.Notify{
			Title:     req.Req.Title,
			Content:   req.Req.Content,
			MemberIds: memberIds,
			GroupIds:  groupIds,
			At:        time.Unix(req.Req.At, 0),
		}).Error; err != nil {
			return err
		}

		//return notifysettingscache.AddNotificationSchedule([]notifysettingscache.NotificationSchedule{
		//	{
		//		Id: int64(notify.ID),
		//		At: notify.At,
		//	},
		//})
		return nil
	})

	return &pb.Empty{}, nil
}

// NotifyDelete implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) NotifyDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.Notify{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "notify id not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}

func getMemberIdsAndGroupIds(req NotifyMemberGroupGetter, groupIds, memberIds *[]uint64) error {
	if len(req.GetGroupNames()) != 0 {
		if err := dbutil.DB.Model(general.MemberGroup{}).
			Select(`id`).
			Where("name IN (?)", req.GetGroupNames()).
			Find(&groupIds).Error; err != nil {
			return err
		}
	}

	if len(req.GetAccounts()) != 0 {
		if err := dbutil.DB.Model(general.PlatformMemberAuth{}).
			Select(`id`).
			Where("account IN (?)", req.GetAccounts()).
			Find(&memberIds).Error; err != nil {
			return err
		}
	}
	return nil
}
