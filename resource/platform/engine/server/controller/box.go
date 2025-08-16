package controller

import (
	"context"
	"errors"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	"foundation/redisutil/synchan/synctopic"
	platform_proto "proto/platform/go"
	"provablyfair"

	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// BuyBoxMember
//
// source: 開箱紀錄會寫入 並且來源如果是商店 會對玩家扣款
//
// txCall: 每日開箱的話 redis必須記錄開箱快取 如果有其他類型的紀錄快取回調 都用txCall完成
// txCall執行的時機點會在 box_log InventorySkin 扣款 之後 , 由於是tx執行 如果回調失敗則會回滾
func BuyBoxMember(memberId general.MemberId, boxUid string, clientSeed []string, source platform_proto.BoxSource, txCall ...func() error) (
	probRes []general.PlatformMemberInventorySkin, boxRes []general.BlindBoxSkin, err error) {

	for _, v := range txCall {
		if err := v(); err != nil {
			return nil, nil, err
		}
	}

	fmRes, boxResult, group, err := OpenBox(boxUid, "", clientSeed)
	if err != nil {
		return nil, nil, err
	}
	probRes = []general.PlatformMemberInventorySkin{}

	logMix := struct {
		general.BlindBox
		JsonBalance string
	}{}

	err = dbutil.DB.Table(general.BlindBox{}.TableName()+" bb,(?) b",
		dbutil.DB.Select("currency,balance").
			Model(general.PlatformMemberBalance{}).
			Where("member_id=?", memberId)).
		Select("bb.*,json_agg(row_to_json(b)) json_balance").
		Where("bb.uuid=?", boxUid).
		Group("bb.id").
		Scan(&logMix).Error
	if err != nil {
		return nil, nil, err
	}

	boxLog := []general.OpenBoxLog{}
	for k, v := range boxResult {
		boxLog = append(boxLog, general.OpenBoxLog{
			MemberId:        memberId,
			BlindBoxId:      logMix.ID,
			SkinId:          v.ID,
			OpenBoxPrice:    logMix.Price,
			OpenBoxCurrency: logMix.Currency,
			BoxSource:       source,
			ServerSeed:      fmRes[k].SeedStringBase64(),
			ClientSeed:      fmRes[k].ClientSeedStringBase64(),
			ProbGroupUid:    group.UUID,
		})
	}
	err = dbutil.DB.Transaction(func(tx *gorm.DB) error {
		switch source {
		case platform_proto.BoxSource_BOX_SOURCE_SHOP:
			// 扣錢
			amount := logMix.Price.Mul(decimal.NewFromInt(int64(len(clientSeed)))).Neg().String()
			newBalance, err := UpdateBalance(tx, []general.MemberId{memberId}, logMix.Currency, amount)
			if err != nil {
				return err
			}
			if err = ConsumptionBox(tx, []general.MemberId{memberId}, amount); err != nil {
				return err
			}

			msg := synctopic.BalanceMessage{
				MemberId: memberId,
				Balance:  synctopic.BalanceToWallet(newBalance),
			}

			if err := synctopic.WsBalanceSync.ChanCachePush(
				context.Background(),
				msg,
				0,
			); err != nil {
				return err
			}
			// 扣款 用 newBalance紀錄餘額
			for k := range boxLog {
				boxLog[k].MemberBalance = datatypes.JSON(general.ToPlatformMemberBalanceSubJosnString(newBalance))
			}
		default:
			// 不扣款 用原來撈到的 Balance 做餘額
			for k := range boxLog {
				boxLog[k].MemberBalance = datatypes.JSON(logMix.JsonBalance)
			}
		}

		// 建立log
		if err = tx.Model(boxLog).
			Create(&boxLog).Error; err != nil {
			return err
		}
		// 建立玩家庫存物品
		// TODO 未來有空優化 用CTE 插入LOG的時候插入物品
		for k := range boxLog {
			probRes = append(probRes, general.PlatformMemberInventorySkin{
				MemberId:  memberId,
				SkinId:    boxLog[k].SkinId,
				OpenLogId: boxLog[k].ID,
			})
		}

		if err = tx.Model(probRes).Create(probRes).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return probRes, boxResult, nil
}

// OpenBox 從指定ID到盲盒中隨機一個物品
// serverSeed:留空會產生隨機 該參數主要使驗證api與開箱邏輯一致
// fmRes:記錄隨機過程的資訊 resSkim:最終選擇的物品資訊
func OpenBox(boxUid, serverSeed string, clientSeed []string) (
	fmRes []*provablyfair.FairnessManager,
	resSkim []general.BlindBoxSkin,
	group *general.BoxProbHistoryLog,
	err error) {

	return openBox(boxUid, "", serverSeed, clientSeed)
}

func OpenBoxFair(groupUid, serverSeed string, clientSeed []string) (
	*provablyfair.FairnessManager,
	general.BlindBoxSkin,
	*general.BoxProbHistoryLog,
	error,
) {
	fmRes, resSkim, group, err := openBox("", groupUid, serverSeed, clientSeed)
	if err != nil {
		return nil, general.BlindBoxSkin{}, nil, err
	}
	return fmRes[0], resSkim[0], group, nil
}

// 開箱的核心邏輯
func openBox(boxUid, groupUid, serverSeed string, clientSeed []string) (
	fmRes []*provablyfair.FairnessManager,
	resSkim []general.BlindBoxSkin,
	group *general.BoxProbHistoryLog,
	err error) {
	// TODO 未來應該會有性能瓶頸 目前規劃未來在機率群組設定有變動 則分布式編譯skinRool快取

	if len(clientSeed) == 0 {
		return nil, nil, nil, errors.New("OpenBox client empty")
	}
	type skinRool struct {
		Weight       int32
		WeightAddend int32
		general.BlindBoxSkin
	}
	WeightModule := []skinRool{}

	group = &general.BoxProbHistoryLog{}
	groupQuery := dbutil.DB.Model(general.BoxProbHistoryLog{}).
		Select("uuid,skin_prob_ids")

	if groupUid != "" {
		if err = groupQuery.
			Where("uuid=?", groupUid).
			Last(&group).Error; err != nil {
			return nil, nil, nil, err
		}
	} else {
		if err = groupQuery.
			Where("box_uuid=?", boxUid).
			Last(&group).Error; err != nil {
			return nil, nil, nil, err
		}
	}

	err = dbutil.DB.
		Table(general.BoxSkinProbHistoryLog{}.TableName()+" bbsp").
		Select("bbsp.weight,bbs.*").
		Joins("JOIN "+general.BlindBoxSkin{}.TableName()+" bbs ON bbs.uuid=bbsp.skin_uuid").
		Where("bbsp.id = ANY(?)", group.SkinProbIds).
		Find(&WeightModule).Error
	if err != nil {
		return nil, nil, nil, err
	}
	if len(WeightModule) == 0 {
		return nil, nil, nil, fmt.Errorf("no skin found for boxUid: %s", boxUid)
	}

	for _, seed := range clientSeed {
		fm, err := func() (*provablyfair.FairnessManager, error) {
			if serverSeed == "" {
				return provablyfair.NewV1ClientSeed(seed), nil
			}
			return provablyfair.NewV1WithSeedFromBase64(serverSeed, seed)
		}()
		if err != nil {
			return nil, nil, nil, err
		}
		fmRes = append(fmRes, fm)
		// TODO 之後有開箱hash fair
		var maxWeight int32 = 0
		for k, v := range WeightModule {
			maxWeight += v.Weight
			WeightModule[k].WeightAddend = maxWeight
		}
		rNumber := fm.DiceOne(0, int(maxWeight))

		for _, v := range WeightModule {
			if rNumber <= int(v.WeightAddend) {
				resSkim = append(resSkim, v.BlindBoxSkin)
				break
			}
		}
		// TODO 箱子的資訊也可以做分布式編譯來做快取
	}

	// TODO LOG插入資料 優化方向 insert select

	return fmRes, resSkim, group, nil
}
