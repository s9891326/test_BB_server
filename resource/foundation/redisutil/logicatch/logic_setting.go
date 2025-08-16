package logicatch

import (
	"context"
	"errors"
	"fmt"
	"foundation/redisutil"
	pb "proto/platform/go"

	"github.com/redis/go-redis/v9"
)

const (
	extractAutoPassReviewKey = "extract_auto_pass_review_enable"
	matchConditionKey        = "match_condition"
)

func GetTOTPEnable() bool {
	return redisutil.LogicSettingRDB().Get(context.Background(), "totp_enable").Err() == redis.Nil
}

func SetTOTPEnable(enable bool) error {
	if enable {
		return redisutil.LogicSettingRDB().Set(context.Background(), "totp_enable", "", 0).Err()
	}
	return redisutil.LogicSettingRDB().Del(context.Background(), "totp_enable").Err()
}

func SetExtractAutoPassReview(enable bool) error {
	if enable {
		return redisutil.LogicSettingRDB().Set(context.Background(), extractAutoPassReviewKey, "", 0).Err()
	}
	return redisutil.LogicSettingRDB().Del(context.Background(), extractAutoPassReviewKey).Err()
}

func GetExtractAutoPassReview() bool {
	return redisutil.LogicSettingRDB().Get(context.Background(), extractAutoPassReviewKey).Err() == nil
}

func SetMatchCondition(condition pb.MatchCondition) error {
	return redisutil.LogicSettingRDB().Set(context.Background(), matchConditionKey, int32(condition.Number()), 0).Err()
}

func GetMatchCondition() (pb.MatchCondition, error) {
	val, err := redisutil.LogicSettingRDB().Get(context.Background(), matchConditionKey).Int()
	if err != nil && !errors.Is(err, redis.Nil) {
		return pb.MatchCondition_MATCH_CONDITION_ZERO, err
	}

	condition := pb.MatchCondition(val)
	if _, ok := pb.MatchCondition_name[int32(condition)]; !ok {
		return pb.MatchCondition_MATCH_CONDITION_ZERO, fmt.Errorf("invalid match condition value: %d", val)
	}

	return condition, nil
}
