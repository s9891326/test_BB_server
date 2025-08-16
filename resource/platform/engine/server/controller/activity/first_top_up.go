package activity

import (
	"context"
	"encoding/json"
	"engine/server/controller"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/logicatch"
	"foundation/redisutil/synchan/synctopic"
	pb "proto/platform/go"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TopUpPayload struct {
	MemberId general.MemberId
	Currency string
	Amount   string
}

type FirstTopUpActivityHandler struct{}

type activityMix struct {
	general.Activity
	TopUpRewards json.RawMessage
}

func (*FirstTopUpActivityHandler) EventType() EventType {
	return EventFirstTopUp
}

func (*FirstTopUpActivityHandler) Handle(event Event) error {
	payload, ok := event.Payload.(TopUpPayload)
	if !ok {
		return errors.New("FirstTopUpActivityHandler.Handle: invalid payload")
	}

	// 確認是否有活動中的活動
	now := time.Now()
	var activeActivities []activityMix
	if err := dbutil.DB.Table(general.Activity{}.TableName()+" da").
		Select(
			`da.*,
			(
				SELECT json_agg(row_to_json(r))
				FROM (
					SELECT datur.*
					FROM unnest(da.top_up_reward_ids) AS top_up_reward_id
					LEFT JOIN data_activity_top_up_reward AS datur ON datur.id = top_up_reward_id
					ORDER BY datur.id desc
				) r
			) AS top_up_rewards`).
		Where("type = ? AND is_close = false AND start_at <= ? AND end_at >= ?",
			pb.ActivityType_ACTIVITY_TYPE_FIRST_TIME_RECHARGE, now, now).
		Scan(&activeActivities).Error; err != nil {
		return err
	}

	amount, _ := decimal.NewFromString(payload.Amount)

	for _, activity := range activeActivities {
		var topUpRewards []general.ActivityTopUpReward
		if err := json.Unmarshal(activity.TopUpRewards, &topUpRewards); err != nil {
			return fmt.Errorf("failed to unmarshal topUpReward: %w", err)
		}

		// 確認活動次數限制
		rewardTimes, err := logicatch.GetActivityTopUpRewardTime(payload.MemberId, activity.Activity.ID)
		if err != nil {
			return err
		}

		var (
			totalReward       int
			checkRemainTimes  func(threshold int) bool
			deductRemainTimes func(threshold int)
		)
		switch activity.LimitType {
		case pb.ActivityLimitType_ACTIVITY_LIMIT_ALL:
			totalRewardTimes := foundation.SumValues(rewardTimes)
			if int32(totalRewardTimes) >= activity.Frequency {
				return nil
			}
			remainTimes := activity.Frequency - int32(totalRewardTimes)

			checkRemainTimes = func(threshold int) bool {
				return remainTimes <= 0
			}

			deductRemainTimes = func(threshold int) {
				remainTimes--
			}
		case pb.ActivityLimitType_ACTIVITY_LIMIT_EACH:
			remainTimes := make(map[int]int32)
			// 初始化活動對應的次數
			if len(rewardTimes) == 0 {
				for _, reward := range topUpRewards {
					remainTimes[reward.Threshold] = activity.Frequency
				}
			} else {
				for thresholdStr, times := range rewardTimes {
					t, _ := strconv.Atoi(thresholdStr)
					if remain := activity.Frequency - int32(times); remain >= 0 {
						remainTimes[t] = remain
					}
				}

				// 新增新的門檻值剩餘次數
				for _, reward := range topUpRewards {
					if _, ok := remainTimes[reward.Threshold]; !ok {
						remainTimes[reward.Threshold] = activity.Frequency
					}
				}
			}

			checkRemainTimes = func(threshold int) bool {
				return remainTimes[threshold] <= 0
			}

			deductRemainTimes = func(threshold int) {
				remainTimes[threshold]--
			}
		default:
			checkRemainTimes = func(threshold int) bool {
				return false
			}
			deductRemainTimes = func(threshold int) {}
		}

		// 統一確認活動門檻
		for _, reward := range topUpRewards {
			if amount.LessThan(decimal.NewFromInt(int64(reward.Threshold))) || checkRemainTimes(reward.Threshold) {
				continue
			}

			rewardTimes[strconv.Itoa(reward.Threshold)] += 1
			deductRemainTimes(reward.Threshold)
			totalReward += reward.Reward
		}

		if totalReward == 0 {
			continue
		}

		// 發放獎勵(推WS給前端)、紀錄發放獎勵
		if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(general.ActivityLog{}).
				Create(&general.ActivityLog{
					MemberId:   payload.MemberId,
					ActivityId: activity.Activity.ID,
					Reward:     totalReward,
				}).Error; err != nil {
				return err
			}

			if err := logicatch.SetActivityTopUpRewardTime(
				payload.MemberId,
				activity.Activity.ID,
				rewardTimes,
				activity.EndAt,
			); err != nil {
				return err
			}

			newBalance, err := controller.UpdateBalance(
				tx,
				[]general.MemberId{payload.MemberId},
				general.CurrencyBullet,
				strconv.Itoa(totalReward),
			)
			if err != nil {
				return err
			}

			synctopic.WsBalanceSync.ChanCachePush(
				context.Background(),
				synctopic.BalanceMessage{
					MemberId: payload.MemberId,
					Balance:  synctopic.BalanceToWallet(newBalance),
				},
				0,
			)
			return nil
		}); err != nil {
			return err
		}

	}

	return nil
}
