package logicatch

import (
	"context"
	"fmt"
	"foundation/general"
	"foundation/redisutil"
	"strconv"
	"time"
)

const (
	activityFirstTopUpRewardTimeKey   = "activity_first_top_up_reward_time:%d_%d" // 活動ID_會員ID
	activityFirstTopUpParticipantsKey = "activity_first_top_up_participants:%d"   // 活動ID，用來存放該活動底下有哪些用戶餐與了，可以直接從列表中刪除
)

/*
SetActivityTopUpRewardTime 設定首次充值活動獎勵次數

	{
		"門檻值": "次數",
		"11": 1,
	}
*/
func SetActivityTopUpRewardTime(memberId general.MemberId, activityId uint, rewardList map[string]int, endTime time.Time) error {
	data := make(map[string]interface{})
	for k, v := range rewardList {
		data[k] = v
	}

	// 比活動結束時間晚一天把資料砍掉
	expireTime := endTime.AddDate(0, 0, 1)
	ctx := context.Background()
	rewardTimeKey := fmt.Sprintf(activityFirstTopUpRewardTimeKey, activityId, memberId)
	participantsKey := fmt.Sprintf(activityFirstTopUpParticipantsKey, activityId)
	if err := redisutil.LogicSettingRDB().HSet(ctx, rewardTimeKey, data).Err(); err != nil {
		return err
	}

	if err := redisutil.LogicSettingRDB().ExpireAt(ctx, rewardTimeKey, expireTime).Err(); err != nil {
		return err
	}

	if err := redisutil.LogicSettingRDB().SAdd(ctx, participantsKey, rewardTimeKey).Err(); err != nil {
		return err
	}

	if err := redisutil.LogicSettingRDB().ExpireAt(ctx, rewardTimeKey, expireTime).Err(); err != nil {
		return err
	}

	return nil
}

/*
GetActivityTopUpRewardTime 取得首次充值活動獎勵次數

	{
		"門檻值": "次數",
		"11": 1,
	}
*/
func GetActivityTopUpRewardTime(memberId general.MemberId, activityId uint) (map[string]int, error) {
	result, err := redisutil.LogicSettingRDB().HGetAll(
		context.Background(),
		fmt.Sprintf(activityFirstTopUpRewardTimeKey, activityId, memberId),
	).Result()
	if err != nil {
		return nil, err
	}

	rewardTimes := make(map[string]int)
	for k, v := range result {
		intVal, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid int value for key '%s': %v", k, err)
		}
		rewardTimes[k] = intVal
	}
	return rewardTimes, nil
}

/*
DeleteActivityTopUpRewardTime 把該活動ID底下的所有 活動ID_會員ID 都砍掉，避免下次重啟該活動時，資料重疊問題
*/
func DeleteActivityTopUpRewardTime(activityId int64) error {
	ctx := context.Background()

	participantsKey := fmt.Sprintf(activityFirstTopUpParticipantsKey, activityId)
	result, err := redisutil.LogicSettingRDB().SMembers(ctx, participantsKey).Result()
	if err != nil {
		return err
	}

	for _, key := range result {
		if err := redisutil.LogicSettingRDB().Del(ctx, key).Err(); err != nil {
			return err
		}
	}

	if err := redisutil.LogicSettingRDB().Del(ctx, participantsKey).Err(); err != nil {
		return err
	}

	return nil
}
