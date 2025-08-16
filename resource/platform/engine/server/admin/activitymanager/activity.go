package activitymanager

import (
	"context"
	"encoding/json"
	"engine/server/admin"
	"errors"
	"fmt"
	"foundation"
	"foundation/datautil"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/logicatch"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"time"
)

var ServerIns pb.LogicAdminActivityManagementServiceServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminActivityManagementServiceServer
}

type activityDetail struct {
	general.Activity
	TopUpRewards json.RawMessage
}

// ActivityList implements platform_proto.LogicAdminActivityManagementServiceServer
func (Server) ActivityList(_ context.Context, req *pb.LogicAdminActivityListReq) (*pb.AdminActivityListResp, error) {
	resp := &pb.AdminActivityListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminActivityListResp_ActivityList, 0),
	}

	var allActivity []general.Activity
	query := dbutil.DB.Model(general.Activity{})

	if req.Req.GetIsActive() {
		query.Where("is_close = false And NOW() between start_at AND end_at")
	}

	// 排序方式為: 顯示活動頁 -> 不顯示活動頁，顯示活動頁依照排序顯示，不顯示活動頁依照新增日期降序(id大到小)
	query.Order("" +
		"CASE WHEN page_tab != '' THEN 0 ELSE 1 END ASC, " +
		"CASE WHEN page_tab != '' THEN sort ELSE NULL END ASC," +
		"CASE WHEN page_tab = '' THEN id ELSE NULL END ASC").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize))

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.Scan(&allActivity).Error; err != nil {
		return nil, err
	}

	for _, activity := range allActivity {
		resp.Items = append(resp.Items, &pb.AdminActivityListResp_ActivityList{
			Id:      int32(activity.ID),
			Name:    activity.Name,
			Type:    activity.Type,
			StartAt: activity.StartAt.Unix(),
			EndAt:   activity.EndAt.Unix(),
			PageTab: activity.PageTab,
			Status:  getActivityStatus(activity),
			Sort:    int32(activity.Sort),
		})
	}
	return resp, nil
}

// ActivityDetail implements platform_proto.LogicAdminActivityManagementServiceServer.
func (Server) ActivityDetail(_ context.Context, req *pb.LogicIdReq) (*pb.AdminActivityDetailResp, error) {
	resp := &pb.AdminActivityDetailResp{}

	var detail activityDetail
	if err := dbutil.DB.Table(general.Activity{}.TableName()+" da").
		Select(
			`da.*,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT datur.*
					FROM unnest(da.top_up_reward_ids) AS top_up_reward_id
					LEFT JOIN data_activity_top_up_reward AS datur ON datur.id = top_up_reward_id
				) r
			) AS top_up_rewards`).
		Where("da.id = ?", req.Req.Id).
		First(&detail).Error; err != nil {
		return nil, err
	}

	resp.Id = int32(detail.Activity.ID)
	resp.Type = detail.Type
	resp.Name = detail.Name
	resp.StartAt = detail.StartAt.Unix()
	resp.EndAt = detail.EndAt.Unix()
	resp.LimitType = detail.LimitType
	resp.Frequency = &detail.Frequency
	resp.Code = &detail.PageTab
	resp.DescCn = &detail.DescEN
	resp.DescEn = &detail.DescEN
	resp.IsShowCountdown = &detail.IsShowCountdown
	resp.Status = getActivityStatus(detail.Activity)

	if err := json.Unmarshal(detail.TopUpRewards, &resp.Rewards); err != nil {
		return nil, fmt.Errorf("failed to unmarshal topUpReward: %w", err)
	}

	return resp, nil
}

// ActivityCreate implements platform_proto.LogicAdminActivityManagementServiceServer.
func (Server) ActivityCreate(_ context.Context, req *pb.LogicAdminActivityCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Type", "Name", "StartAt", "LimitType")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	maxSort := getMaxSort()
	if maxSort == -1 {
		return nil, errors.New("get max sort error")
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		// 建立活動TopUpRewards
		var rewards []general.ActivityTopUpReward
		for _, r := range req.Req.Rewards {
			rewards = append(rewards, general.ActivityTopUpReward{
				Threshold: int(r.Threshold),
				Reward:    int(r.Reward),
			})
		}
		if err := tx.CreateInBatches(&rewards, 100).Error; err != nil {
			return err
		}

		// 建立活動主體
		activity := general.Activity{
			Name:            req.Req.Name,
			Type:            req.Req.Type,
			StartAt:         time.Unix(req.Req.StartAt, 0),
			EndAt:           time.Unix(req.Req.GetEndAt(), 0),
			PageTab:         req.Req.GetCode(),
			DescCN:          req.Req.GetDescCn(),
			DescEN:          req.Req.GetDescEn(),
			IsShowCountdown: req.Req.GetIsShowCountdown(),
			Sort:            uint(maxSort + 1),
			LimitType:       req.Req.LimitType,
			Frequency:       req.Req.GetFrequency(),
			TopUpRewardIds: foundation.ConvertSlice(rewards, func(r general.ActivityTopUpReward) int64 {
				return int64(r.ID)
			}),
		}
		if err := tx.Create(&activity).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// ActivityChange implements platform_proto.LogicAdminActivityManagementServiceServer.
func (Server) ActivityChange(_ context.Context, req *pb.LogicAdminActivityChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Type", "Name", "StartAt", "LimitType", "Id")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 活動不處於"進行中"時，才能進行編輯
	var activity general.Activity
	if err := dbutil.DB.Where("id = ?", req.Req.Id).First(&activity).Error; err != nil {
		return nil, err
	}
	status := getActivityStatus(activity)
	if status == pb.ActivityStatus_ACTIVITY_IN_PROGRESS {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ACTIVITY_EDIT_FORBIDDEN,
				ErrorMessage: "activity status is in progress",
			},
		}, nil
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		// 刪除再新增活動TopUpRewards
		if err := tx.Where("id IN (?)", activity.TopUpRewardIds.Origin()).
			Delete(&general.ActivityTopUpReward{}).Error; err != nil {
			return err
		}
		// 建立活動TopUpRewards
		var rewards []general.ActivityTopUpReward
		for _, r := range req.Req.Rewards {
			rewards = append(rewards, general.ActivityTopUpReward{
				Threshold: int(r.Threshold),
				Reward:    int(r.Reward),
			})
		}
		if err := tx.CreateInBatches(&rewards, 100).Error; err != nil {
			return err
		}

		// 更新活動主體
		uRewardIds := datautil.UArray(foundation.ConvertSlice(rewards, func(r general.ActivityTopUpReward) uint64 {
			return uint64(r.ID)
		}))
		rewardIds := uRewardIds.GormValue(context.Background(), nil)
		if err := tx.Model(activity).Updates(map[string]any{
			"name":              req.Req.Name,
			"type":              req.Req.Type,
			"start_at":          time.Unix(req.Req.StartAt, 0),
			"end_at":            time.Unix(req.Req.GetEndAt(), 0),
			"page_tab":          req.Req.GetCode(),
			"desc_cn":           req.Req.GetDescCn(),
			"desc_en":           req.Req.GetDescEn(),
			"is_show_countdown": req.Req.GetIsShowCountdown(),
			"is_close":          false, // 可以透過編輯功能來重啟活動
			"top_up_reward_ids": rewardIds,
			"limit_type":        req.Req.LimitType,
			"frequency":         req.Req.GetFrequency(),
		}).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// ActivityClose implements platform_proto.LogicAdminActivityManagementServiceServer.
func (Server) ActivityClose(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	if err := dbutil.DB.
		Model(general.Activity{}).
		Where("id = ?", req.Req.Id).
		Update("is_close", true).Error; err != nil {
		return nil, err
	}

	// 活動關閉時，把該活動對應的資料都砍掉
	if err := logicatch.DeleteActivityTopUpRewardTime(req.Req.Id); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// ActivityDelete implements platform_proto.LogicAdminActivityManagementServiceServer.
func (Server) ActivityDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	var activity general.Activity
	if err := dbutil.DB.Where("id = ?", req.Req.Id).First(&activity).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
					ErrorMessage: "activity id not found",
				},
			}, nil
		}
		return nil, err
	}

	// 只能刪除 "關閉"、"活動結束"兩個狀態的活動
	status := getActivityStatus(activity)
	if status == pb.ActivityStatus_ACTIVITY_NOT_STARTED || status == pb.ActivityStatus_ACTIVITY_COMING_SOON ||
		status == pb.ActivityStatus_ACTIVITY_IN_PROGRESS {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ACTIVITY_INVALID_STATUS,
				ErrorMessage: "activity status is not in close or end",
			},
		}, nil
	}

	if err := dbutil.DB.Model(activity).Delete(&general.Activity{}).Error; err != nil {
		return nil, err
	}

	// 活動關閉時，把該活動對應的資料都砍掉
	if err := logicatch.DeleteActivityTopUpRewardTime(req.Req.Id); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// ActivitySort implements platform_proto.LogicAdminActivityManagementServiceServer.
func (Server) ActivitySort(_ context.Context, req *pb.LogicSortReq) (*pb.Empty, error) {
	items := admin.GetSortItems(req.Req.Items)

	for _, item := range items {
		if err := dbutil.DB.Model(&general.Activity{}).
			Where("id = ?", item.Id).
			Update("sort", item.Sort).Error; err != nil {
			return nil, err
		}
	}
	return &pb.Empty{}, nil
}

func getMaxSort() int {
	var maxSort int
	if err := dbutil.DB.Model(&general.Activity{}).
		Select("COALESCE(MAX(sort), 0)").
		Scan(&maxSort).Error; err != nil {
		foundation.Error("get max sort error: ", err)
		return -1
	}

	return maxSort
}

// getActivityStatus
// 尚未開始：藍色，離活動開始超過24小時顯示尚未開始(ActivityStatus_ACTIVITY_NOT_STARTED)
// 即將開始：黃色，活動開始前24小時內顯示即將開始(ActivityStatus_ACTIVITY_COMING_SOON)
// 進行中：綠色，表示活動正在進行(ActivityStatus_ACTIVITY_IN_PROGRESS)
// 活動結束：灰色，表示活動已結束(ActivityStatus_ACTIVITY_ENDED)
// 關閉：使用關閉功能在活動結束前就關閉活動顯示紅色(ActivityStatus_ACTIVITY_CLOSED)
func getActivityStatus(activity general.Activity) (status pb.ActivityStatus) {
	now := time.Now()
	if activity.IsClose {
		status = pb.ActivityStatus_ACTIVITY_CLOSED
	} else if now.Before(activity.StartAt) {
		if activity.StartAt.Sub(now) > 24*time.Hour {
			status = pb.ActivityStatus_ACTIVITY_NOT_STARTED
		} else {
			status = pb.ActivityStatus_ACTIVITY_COMING_SOON
		}
	} else if !activity.EndAt.IsZero() && now.After(activity.EndAt) {
		status = pb.ActivityStatus_ACTIVITY_ENDED
	} else {
		status = pb.ActivityStatus_ACTIVITY_IN_PROGRESS
	}
	return
}
