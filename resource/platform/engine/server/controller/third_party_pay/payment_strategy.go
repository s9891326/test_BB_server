package third_party_pay

import (
	"context"
	"engine/server/controller"
	"engine/server/controller/activity"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil"
	"foundation/redisutil/synchan/synctopic"
	pb "proto/platform/go"
	"strconv"
	"time"

	"gorm.io/gorm"
)

type PaymentStrategy interface {
	CreateOrder(req *pb.LogicThirdPartyPayCreateOrderReq, resp *pb.FrontThirdPartyPayCreateOrderResp)
	QueryOrder(orderId string, resp *pb.AdminDepositQueryResp)
}

const paymentStrategyKey = "payment_strategy"

var channelStrategyMap = map[string]PaymentStrategy{
	"Fiqh_34000007": fiqhStrategy{},
	"Sanhuohuo":     sanhuohuoStrategy{},
	"Test":          testStrategy{},
}

// InitPaymentStrategy 支付渠道初始化
func InitPaymentStrategy() {
	// 每次都先清除redis內的支付紀錄之後再存
	redisutil.LogicSettingRDB().Del(context.Background(), paymentStrategyKey)

	// 確保 channelStrategyMap 都存在於 DB 中
	for name := range channelStrategyMap {
		var paymentChannel general.PaymentChannel

		if err := dbutil.DB.Where("name = ?", name).First(&paymentChannel).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				maxSort := getMaxSort()
				// 不存在就新增
				newPaymentChannel := general.PaymentChannel{
					Name: name,
					Sort: uint(maxSort + 1),
				}
				if err := dbutil.DB.Create(&newPaymentChannel).Error; err != nil {
					fmt.Println("Failed to create new payment channel")
					continue
				}
				redisutil.LogicSettingRDB().HSet(context.Background(), paymentStrategyKey, strconv.Itoa(int(newPaymentChannel.ID)), name)
			} else {
				fmt.Println("Failed to query payment channel")
			}
		} else if paymentChannel.Enable {
			redisutil.LogicSettingRDB().HSet(context.Background(), paymentStrategyKey, strconv.Itoa(int(paymentChannel.ID)), name)
		}
	}
}

// GetPaymentStrategy 取得paymentStrategies內channel對應的支付方式
func GetPaymentStrategy(channelId int32) (PaymentStrategy, error) {
	paymentChannelName, err := redisutil.LogicSettingRDB().HGet(context.Background(), paymentStrategyKey, strconv.Itoa(int(channelId))).Result()
	if err != nil {
		msg := fmt.Sprintf("Failed to get payment strategy from redis by channel id %d", channelId)
		foundation.Error(msg)
		return nil, errors.New(msg)
	}

	pStrategy, ok := channelStrategyMap[paymentChannelName]
	if !ok {
		return nil, fmt.Errorf("unsupported channel id: %d", channelId)
	}
	return pStrategy, nil
}

// ChangePaymentStrategy 根據後台(入金管理)來決定是否支援該支付方式
func ChangePaymentStrategy(enable bool, channelId int32, channelName string) {
	if enable {
		redisutil.LogicSettingRDB().HSet(context.Background(), paymentStrategyKey, strconv.Itoa(int(channelId)), channelName)
	} else {
		redisutil.LogicSettingRDB().HDel(context.Background(), paymentStrategyKey, strconv.Itoa(int(channelId)))
	}
}

// getMaxSort 取得當前最大的sort排序
func getMaxSort() int {
	var maxSort int
	if err := dbutil.DB.Model(&general.PaymentChannel{}).
		Select("COALESCE(MAX(sort), 0)").
		Scan(&maxSort).Error; err != nil {
		foundation.Error("get max sort error: ", err)
		return -1
	}

	return maxSort
}

// AfterQuerySuccess 各支付查詢成功後統一要做的事情
func AfterQuerySuccess(orderId string, status pb.OrderStatus, currency string, amount string) error {
	if status != pb.OrderStatus_ORDER_FINISHED {
		return nil
	}

	var topUpLog general.TopUpLog
	if err := dbutil.DB.Where("order_id = ?", orderId).First(&topUpLog).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("order id not found")
		}
		return err
	}

	// 檢查之前是否已經上過分了
	if !topUpLog.FinishAt.IsZero() || topUpLog.Status == pb.OrderStatus_ORDER_FINISHED {
		return fmt.Errorf("order id %s has already finished", orderId)
	}

	// 如果訂單完成，且未上分，就增加用戶金額、儲值紀錄
	var (
		newBalance []general.PlatformMemberBalance
		err        error
	)
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&topUpLog).
			Updates(general.TopUpLog{
				Status:   pb.OrderStatus_ORDER_FINISHED,
				FinishAt: time.Now(),
			}).Error; err != nil {
			return err
		}

		if newBalance, err = controller.UpdateBalance(
			tx,
			[]general.MemberId{topUpLog.MemberId},
			currency,
			amount,
		); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	currencyWallet := map[string]string{}
	for _, newBalance := range newBalance {
		currencyWallet[newBalance.Currency] = newBalance.Balance.String()
	}

	synctopic.WsBalanceSync.ChanCachePush(
		context.Background(),
		synctopic.BalanceMessage{
			MemberId: topUpLog.MemberId,
			Balance: &pb.CurrencyWallet{
				CurrencyWallet: currencyWallet,
			},
		},
		0,
	)

	synctopic.WsThirdPartyPaySync.ChanPush(synctopic.MemberMessage{
		MemberId: topUpLog.MemberId,
		Success:  pb.BoolEnum_BOOL_TRUE,
	})

	activity.DispatchEvent(activity.Event{
		Type: activity.EventFirstTopUp,
		Payload: activity.TopUpPayload{
			MemberId: topUpLog.MemberId,
			Currency: currency,
			Amount:   amount,
		},
	})

	return nil
}

// loadOrderInfo 顯示訂單資料
func loadOrderInfo(orderId string, resp *pb.AdminDepositQueryResp) error {
	return dbutil.DB.Table(general.TopUpLog{}.TableName()+" ltu").
		Select(`
			ltu.order_id,
			ltu.channel_id,
			dpc.name as channel_name,
			ltu.amount,
			mda.account,
			mda.steam_id,
			EXTRACT(EPOCH FROM ltu.created_at)::bigint AS create_at,
			GREATEST(EXTRACT(EPOCH FROM ltu.finished_at)::bigint, 0) AS finish_at,
			ltu.status`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS mda ON mda.id = ltu.member_id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dpc ON dpc.id = ltu.channel_id", general.PaymentChannel{}.TableName())).
		Where("order_id = ?", orderId).
		Find(&resp.Item).Error
}
