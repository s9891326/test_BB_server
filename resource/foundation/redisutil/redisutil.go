package redisutil

import (
	"context"
	"fmt"
	"foundation"

	"github.com/redis/go-redis/v9"
	"gitlab.com/am0314/gfig"
)

const (
	verifyDB          = 0
	notifySettingDB   = 1
	activeDB          = 2 // token有效性db
	openBoxQueueDB    = 2 // 開箱實況快取db 用於重啟時資訊填充
	depositLimit      = 2 // 儲值限制
	ipBreak           = 2
	dailyboxcatchDB   = 3 // 每日會定時清除的db
	syncChanDB        = 4
	consumptionlockDB = 4
	logicDB           = 6
	maintenanceDB     = 6
)

type RedistSetKey string

func (r RedistSetKey) Spf(key ...any) string {
	return fmt.Sprintf(string(r), key)
}

var comparisonCache map[string]string
var rdb []*redis.Client = make([]*redis.Client, 16)

func RDB(db int) *redis.Client {
	if rdb[db] != nil {
		return rdb[db]
	}
	redisInitKernel(comparisonCache, db)
	return rdb[db]
}

func IpBreakDB() *redis.Client {
	return RDB(ipBreak)
}

func VerifyRDB() *redis.Client {
	return RDB(verifyDB)
}

func ActiveRDB() *redis.Client {
	return RDB(activeDB)
}

func OpenBoxQueueRDB() *redis.Client {
	return RDB(openBoxQueueDB)
}

func DepositLimitRDB() *redis.Client {
	return RDB(depositLimit)
}

func DailyboxcatchRDB() *redis.Client {
	return RDB(dailyboxcatchDB)
}

func SyncChanDB() *redis.Client {
	return RDB(syncChanDB)
}

func ConsumptionLockDB() *redis.Client {
	return RDB(consumptionlockDB)
}

func NotifySettingRDB() *redis.Client {
	return RDB(notifySettingDB)
}
func LogicSettingRDB() *redis.Client {
	return RDB(logicDB)
}

func MaintenanceRDB() *redis.Client {
	return RDB(maintenanceDB)
}

type redisConfig struct {
	RedisHost string `gfig:"REDIS_HOST"`
	RedisPort string `gfig:"REDIS_PORT"`
	RedisPass string `gfig:"REDIS_PASSWORD"`
}

func redisInitKernel(comparison map[string]string, db int) {
	conf, err := gfig.ConfigInitExport(redisConfig{})
	if err != nil {
		foundation.Panic("RedisInit", "Failed to init redis", err)
	}

	rdb[db] = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", conf.RedisHost, conf.RedisPort),
		Password: conf.RedisPass,
		DB:       db,
	})
	if err := rdb[db].Ping(context.Background()).Err(); err != nil {
		foundation.Panic("RedisInit", "Failed to connect to redis", err)
	}
}

func RedisInit(comparison map[string]string, db int) {
	comparisonCache = comparison
	redisInitKernel(comparison, db)
}

func RdbGetAndClear(db *redis.Client, key string) (getValue string, isNotFound bool, err error) {

	getValue, err = db.GetDel(context.Background(), key).Result()
	if err != nil {
		if err != redis.Nil {
			return getValue, false, err
		}
		return getValue, true, nil
	}
	return getValue, false, nil
}
