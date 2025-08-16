package maintenancesync

import (
	"context"
	"errors"
	"foundation"
	"foundation/redisutil"
	"foundation/redisutil/synchan/synctopic"
	platform_proto "proto/platform/go"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type maintenanceSync struct {
	open              atomic.Bool
	maintenanceStatus platform_proto.MaintenanceOperateType
	internalWriteIp   sync.Map
	mu                sync.RWMutex
}

var general *maintenanceSync = &maintenanceSync{
	open:              atomic.Bool{},
	maintenanceStatus: platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_OPEN,
	internalWriteIp:   sync.Map{},
}

const (
	maintenanceSyncStatus  = "MaintenanceSyncStatus"
	maintenanceSyncWriteIp = "MaintenanceSyncWriteIp"
	initWhiteIp            = "4.216.198.187" // 內部測試IP初始化
)

func syncStatus() error {
	msg, err := redisutil.MaintenanceRDB().Get(context.Background(), maintenanceSyncStatus).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			redisutil.MaintenanceRDB().Set(context.Background(), maintenanceSyncStatus, platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_OPEN, 0).Err()
			msg = strconv.Itoa(int(platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_OPEN))
		} else {
			return err
		}
	}

	status, err := strconv.Atoi(msg)
	if err != nil {
		return err
	}
	general.maintenanceStatus = platform_proto.MaintenanceOperateType(int32(status))
	general.open.Store(general.maintenanceStatus == platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_OPEN)
	return nil
}

func syncWriteIp() error {
	msg, err := redisutil.MaintenanceRDB().Get(context.Background(), maintenanceSyncWriteIp).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			redisutil.MaintenanceRDB().Set(context.Background(), maintenanceSyncWriteIp, initWhiteIp, 0).Err()
			msg = initWhiteIp
		} else {
			return err
		}
	}

	if msg != initWhiteIp {
		redisutil.MaintenanceRDB().Set(context.Background(), maintenanceSyncWriteIp, initWhiteIp, 0)
		msg = initWhiteIp
	}

	for _, ip := range strings.Split(msg, ",") {
		general.internalWriteIp.Store(ip, nil)
	}
	return nil
}

// InitMaintenanceSync 開始初始化並同步維護狀態 此功能依賴於 redis
func InitMaintenanceSync() error {
	if err := syncStatus(); err != nil {
		return err
	}

	if err := syncWriteIp(); err != nil {
		return err
	}

	return nil
}

func PushSyncStatus(maintenanceStatus platform_proto.MaintenanceOperateType) error {
	_, exist := platform_proto.MaintenanceOperateType_name[int32(maintenanceStatus)]
	if !exist {
		return errors.New("maintenanceStatus not exist")
	}
	if err := redisutil.MaintenanceRDB().Set(context.Background(), maintenanceSyncStatus, int32(maintenanceStatus), 0).Err(); err != nil {
		return err
	}

	// 通知前台、WS服務，來更新服務狀態
	if err := synctopic.MaintenanceStatusSync.ChanPush(&maintenanceStatus); err != nil {
		return err
	}
	return nil
}

func SetMaintenance(maintenanceStatus *platform_proto.MaintenanceOperateType) error {
	general.mu.Lock()
	defer general.mu.Unlock()

	general.maintenanceStatus = *maintenanceStatus
	general.open.Store(*maintenanceStatus == platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_OPEN)
	return nil
}

// IsAllowedIp 確認該IP是否在白名單內
// addr example "1.1.1.1:8000"
func IsAllowedIp(addr string) bool {
	ip := strings.Split(addr, ":")[0]
	_, allowed := general.internalWriteIp.Load(ip)
	return allowed
}

//func PushSyncWriteIpList(list []string) error {
//	syncDate := make(map[string]any, len(list))
//	for _, v := range list {
//		syncDate[v] = ""
//	}
//	if len(syncDate) != 0 {
//		if err := redisutil.MaintenanceRDB().HMSet(maintenanceSyncWriteIp, syncDate).Err(); err != nil {
//			return err
//		}
//	} else {
//		if err := redisutil.MaintenanceRDB().Del(maintenanceSyncWriteIp).Err(); err != nil {
//			return err
//		}
//	}
//
//	return redisutil.MaintenanceRDB().Publish(maintenanceSyncWriteIp, "").Err()
//}

func GinMiddleware(ctx *gin.Context) {
	if isAllowedConn(ctx.ClientIP()) {
		ctx.Next()
		return
	}

	foundation.MaintenanceBlock(ctx)
}

func IsAllowedConn(ctx *gin.Context) bool {
	return isAllowedConn(ctx.ClientIP())
}

func isAllowedConn(ip string) bool {
	if general.open.Load() {
		return true
	}

	if general.maintenanceStatus == platform_proto.MaintenanceOperateType_MAINTENANCE_OPERATE_TYPE_INTERNAL_TEST {
		if _, exist := general.internalWriteIp.Load(ip); exist {
			return true
		}
	}

	return false
}
