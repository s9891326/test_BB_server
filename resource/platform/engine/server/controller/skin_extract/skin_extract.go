package skin_extract

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/defaultvalue"
	"foundation/general"
	"foundation/redisutil/logicatch"
	//"foundation/redisutil/notifysettingscache"
	"foundation/redisutil/synchan/synctopic"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"sync"
	"time"
)

var (
	//go:embed steam_730.json
	jsonData              []byte
	SkinExtractManager    skinExtractCache
	skinMap               = make(map[string]int64)
	_haloSkin             = haloSkin{}
	LisSkin               = lisSkin{}
	SkinExtractHandlerMap = map[string]SkinExtractHandler{
		_haloSkin.Name(): _haloSkin,
		LisSkin.Name():   LisSkin,
	}
	skinWearDegreeMapping = map[pb.BlindBoxSkinWearDegree]string{
		pb.BlindBoxSkinWearDegree_DEGREE_NO:             "",
		pb.BlindBoxSkinWearDegree_DEGREE_FACTORY_NEW:    "Factory New",
		pb.BlindBoxSkinWearDegree_DEGREE_MINIMAL_WEAR:   "Minimal Wear",
		pb.BlindBoxSkinWearDegree_DEGREE_FIELD_TESTED:   "Field-Tested",
		pb.BlindBoxSkinWearDegree_DEGREE_WELL_WORN:      "Well-Worn",
		pb.BlindBoxSkinWearDegree_DEGREE_BATTLE_SCARRED: "Battle-Scarred",
	}
)

type SkinExtractHandler interface {
	GetPriceInfo(req *SkinExtractReq) (skinExtractPriceInfo, error)           // 取得單筆最低價格皮膚
	Extract(req *SkinExtractReq, resp *pb.Empty) error                        // 提取皮膚
	GetBalance() string                                                       // 查詢第三方平台上餘額
	GetSupplyQuotaDetail(req *SkinExtractReq) ([]skinExtractPriceInfo, error) // 取得供應商報價(人工、自動發貨各10筆)
	Name() string                                                             // 取得渠道名稱
}

type Skin struct {
	MarketHashName string `json:"market_hash_name"`
	ID             int64  `json:"id"`
}

type MemberInventorySkin struct {
	general.BlindBoxSkin
	general.PlatformMemberInventorySkin
	LogCount int64
}

type SkinExtractReq struct {
	Member         general.PlatformMemberAuth
	MemberSkin     MemberInventorySkin
	SkinExtractLog *general.SkinExtractLog
	ReviewId       general.AdminId
	Delivery       int64 // 皮膚的發貨類型 1:人工發貨 2:自動發貨
	PriceInfo      *skinExtractPriceInfo
}

type skinExtractPriceInfo struct {
	Price        decimal.Decimal
	DeliveryTime decimal.Decimal // 出貨時間(單位: 秒)
	ProductId    string          // 皮膚販售ID(對應到第三方平台上的ID)
}

type skinExtractCache struct {
	mu       sync.RWMutex
	Channels []general.SkinExtractChannel
}

// init 載入steam csgo皮膚與id mapping
func init() {
	var skins []Skin
	if err := json.Unmarshal(jsonData, &skins); err != nil {
		foundation.Error(err.Error())
	}

	for _, skin := range skins {
		skinMap[skin.MarketHashName] = skin.ID
	}
}

// InitSkinExtractHandler 提取渠道初始化
func InitSkinExtractHandler() {
	for name := range SkinExtractHandlerMap {
		maxSort := getMaxSort()
		if err := dbutil.DB.Where("name = ?", name).FirstOrCreate(&general.SkinExtractChannel{
			Name: name,
			Sort: uint(maxSort + 1),
		}).Error; err != nil {
			foundation.Error("InitSkinExtractHandler error: ", err.Error())
		}
	}

	if err := SkinExtractManager.Reload(); err != nil {
		foundation.Error(err.Error())
	}
}

func (s *skinExtractCache) SetChannel(channel []general.SkinExtractChannel) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Channels = channel
	return nil
}

// Reload 依照sort的順序，重新載入可用的提取渠道
func (s *skinExtractCache) Reload() error {
	if err := dbutil.DB.
		Where("enable = true").
		Order("sort").
		Find(&s.Channels).Error; err != nil {
		return err
	}
	return nil
}

// PushSync 推送chan
func (s *skinExtractCache) PushSync() error {
	if err := synctopic.SkinExtractChannelsSync.ChanPush(s.Channels); err != nil {
		return err
	}
	return nil
}

// GetIdByName 取得暫存的皮膚提取渠道ID
func (s *skinExtractCache) GetIdByName(name string) uint {
	id := uint(0)
	for _, channel := range s.Channels {
		if channel.Name == name {
			id = channel.ID
			break
		}
	}
	return id
}

// GetHandlerByChannelId 取得對應的皮膚處理者
func (s *skinExtractCache) GetHandlerByChannelId(channelId uint) SkinExtractHandler {
	for _, channel := range s.Channels {
		if channel.ID == channelId {
			if handler, ok := SkinExtractHandlerMap[channel.Name]; ok {
				return handler
			}
			break
		}
	}
	return nil
}

// afterSuccess 統一成功買到皮膚後的後處理，增加提取紀錄審核人、審核時間、狀態
func afterSuccess(req *SkinExtractReq) error {
	req.SkinExtractLog.ReviewId = req.ReviewId
	if req.ReviewId == 0 {
		req.SkinExtractLog.ReviewId = general.AdminId(defaultvalue.Root.ID)
	}
	req.SkinExtractLog.ReviewedAt = time.Now()
	req.SkinExtractLog.Status = pb.ExtractReviewStatus_REVIEW_STATUS_REVIEWED
	return nil
}

// getMaxSort 取得當前最大的sort排序
func getMaxSort() int {
	var maxSort int
	if err := dbutil.DB.Model(&general.SkinExtractChannel{}).
		Select("COALESCE(MAX(sort), 0)").
		Scan(&maxSort).Error; err != nil {
		foundation.Error("get max sort error: ", err)
		return -1
	}

	return maxSort
}

/*
SkinExtract 統一處理前後台皮膚提取流程
 0. 確認是否有指定的提供商 => 進行提取
 1. 先抓出所有提取供應商販買該皮膚的價格與出貨時間
 2. 判斷哪些供應商符合規則判斷(ExtractQuoteRule.Rule)
 3. 判斷符合各數，在依照GetMatchCondition()來選擇下面要走哪個流程
    符合條件為單項時，直接進行購買
    符合條件為多項時，以最低價提取(尋找各個平台的皮膚價格，購買最低價格的皮膚)
    符合條件為多項時，以提出管理順序提取(依照後台指定的提取渠道順序來購買符合規則的皮膚)
 4. 如果都沒有符合的規則 => 通知後台有權限的人員，進行人工提取
*/
func SkinExtract(req *SkinExtractReq, resp *pb.Empty) error {
	// 0. 確認是否有指定的提供商 => 進行提取
	if req.SkinExtractLog.ChannelId != 0 {
		// 4. 如果都沒有符合的規則，卻有指定的提供商了 => 去該提供商上購買
		handler := SkinExtractManager.GetHandlerByChannelId(req.SkinExtractLog.ChannelId)
		if handler == nil {
			msg := "can't find SkinExtractHandler"
			foundation.Error(msg)
			return errors.New(msg)
		}

		req.PriceInfo = &skinExtractPriceInfo{
			Price:     req.SkinExtractLog.ProductPrice,
			ProductId: req.SkinExtractLog.ProductId,
		}

		if err := handler.Extract(req, resp); err != nil {
			return err
		}
		return nil
	}

	// 1. 先抓出所有提取供應商販買該皮膚的價格與出貨時間
	allChannelInfo := make(map[string]*skinExtractPriceInfo)
	for channel, handler := range SkinExtractHandlerMap {
		priceInfo, err := handler.GetPriceInfo(req)
		if err != nil {
			foundation.Error("GetPriceInfo err", err)
			return err
		}

		allChannelInfo[channel] = &priceInfo
	}

	// 撈出所有報價規則
	var extractQuoteRules []general.ExtractQuoteRule
	if err := dbutil.DB.Find(&extractQuoteRules).Error; err != nil {
		foundation.Error("ExtractQuoteRule find err:", err)
		return err
	}

	// 2. 判斷哪些供應商符合規則判斷(ExtractQuoteRule.Rule)
	matchChannels, err := getMatchedChannels(extractQuoteRules, allChannelInfo, req)
	if err != nil {
		foundation.Error("getMatchedChannels err:", err)
		return err
	}

	condition, err := logicatch.GetMatchCondition()
	if err != nil {
		foundation.Error("GetMatchCondition err", err)
		return err
	}

	// 3. 判斷符合各數，在依照GetMatchCondition()來選擇下面要走哪個流程
	req.SkinExtractLog.Status = pb.ExtractReviewStatus_REVIEW_STATUS_REVIEWED
	if len(matchChannels) > 1 {
		// 符合條件為多項時，以最低價提取
		if condition == pb.MatchCondition_MATCH_CONDITION_LOWEST_PRICE {
			var selectedChannel string
			minPrice := decimal.NewFromInt(1e10)
			for channel := range matchChannels {
				info := matchChannels[channel]
				if info.Price.LessThan(minPrice) {
					// 把查詢到的皮膚價格加到req中，方便提取時直接處理
					req.PriceInfo = info
					minPrice = info.Price
					selectedChannel = channel
				}
			}

			handler := SkinExtractHandlerMap[selectedChannel]
			if err := handler.Extract(req, resp); err != nil {
				return err
			}
			req.SkinExtractLog.ChannelId = SkinExtractManager.GetIdByName(selectedChannel)
		} else if condition == pb.MatchCondition_MATCH_CONDITION_CHANNEL_SORT {
			// 符合條件為多項時，以提出管理順序提取
			for _, channel := range SkinExtractManager.Channels {
				priceInfo, ok := matchChannels[channel.Name]
				if !ok {
					continue
				}
				// 把查詢到的皮膚價格加到req中，方便提取時直接處理
				req.PriceInfo = priceInfo
				handler := SkinExtractHandlerMap[channel.Name]
				if err := handler.Extract(req, resp); err != nil {
					return err
				}
				req.SkinExtractLog.ChannelId = channel.ID
				break
			}
		} else {
			msg := "can't found condition from MatchCondition"
			foundation.Error(msg)
			return errors.New(msg)
		}
	} else if len(matchChannels) == 1 {
		// 只有一個渠道符合價格規則
		for channel := range matchChannels {
			// 把查詢到的皮膚價格加到req中，方便提取時直接處理
			req.PriceInfo = matchChannels[channel]
			handler := SkinExtractHandlerMap[channel]
			if err := handler.Extract(req, resp); err != nil {
				return err
			}
			req.SkinExtractLog.ChannelId = SkinExtractManager.GetIdByName(channel)
		}
	} else {
		// 5. 如果都沒有符合的規則 => 通知後台有權限的人員，進行人工提取
		req.SkinExtractLog.Status = pb.ExtractReviewStatus_REVIEW_STATUS_MANUAL_REVIEW

		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_WAIT_REVIEW
		resp.Data.ErrorMessage = "Don't search fit skin, change to manual extract"
		//// 通知後台有權限的人員
		//if err := notifysettingscache.SetNotify(pb.AdminPermission_PERMISSION_EXTRACT_MANUAL); err != nil {
		//	return err
		//}
		//return nil
	}

	return nil
}

func getMatchedChannels(
	rules []general.ExtractQuoteRule,
	allChannelInfo map[string]*skinExtractPriceInfo,
	req *SkinExtractReq,
) (map[string]*skinExtractPriceInfo, error) {
	matchChannels := make(map[string]*skinExtractPriceInfo)
	for _, rule := range rules {
		var quoteRules []general.QuoteRuleJSON
		if err := json.Unmarshal(rule.Rule, &quoteRules); err != nil {
			return nil, err
		}

		for channel, info := range allChannelInfo {
			matched := true
			// 如果該渠道在別的報價規則中已經吻合了，就不在進行其他報價規則判斷了
			if _, ok := matchChannels[channel]; ok {
				continue
			}

			for _, quoteRule := range quoteRules {
				switch quoteRule.Field {
				case pb.QuoteRuleField_QUOTE_RULE_FIELD_QUOTE.String():
					// 我方售價: 100塊
					// 供應商售價: 70塊
					// 供應商售價 < 我方售價 * 80% = 0.8
					// 判斷: 70 < (100 * 0.8) = 80 => true
					thresholdRate := decimal.NewFromInt(int64(quoteRule.Value)).Div(decimal.NewFromInt(100))
					targetPrice := req.MemberSkin.BlindBoxSkin.Price.Mul(thresholdRate)
					matched = matched && matchCondition(quoteRule.Condition, info.Price, targetPrice)
				case pb.QuoteRuleField_QUOTE_RULE_FIELD_DELIVERY.String():
					// 預計出貨時間 < x 小時
					expectedDelivery := decimal.NewFromInt(int64(quoteRule.Value))
					matched = matched && matchCondition(quoteRule.Condition, info.DeliveryTime, expectedDelivery)
				default:
					matched = false
					break
				}
			}

			if matched {
				matchChannels[channel] = info
			}
		}
	}
	return matchChannels, nil
}

// matchCondition 比較 value 是否符合條件
func matchCondition(condition string, actual decimal.Decimal, expected decimal.Decimal) bool {
	switch condition {
	case ">":
		return actual.GreaterThan(expected)
	case "<":
		return actual.LessThan(expected)
	case "=":
		return actual.Equal(expected)
	default:
		return false
	}
}

// SuccessExtract 正常提取的話就正常扣除就好，補發的不進行扣除
func SuccessExtract(orderId string) error {
	extractLog := general.SkinExtractLog{}
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("order_id = ? AND finished_at IS NULL", orderId).
			First(&extractLog).Error; err != nil {
			return err
		}

		if err := tx.Model(&extractLog).
			Updates(map[string]interface{}{
				"status":      pb.ExtractReviewStatus_REVIEW_STATUS_COMPLETED,
				"finished_at": time.Now(),
			}).Error; err != nil {
			return err
		}

		// 移除用戶庫存內的皮膚
		if extractLog.ManualStatus == pb.ActionType_ACTION_TYPE_ADD {
			if err := tx.Model(general.PlatformMemberInventorySkin{}).
				Where("id = ?", extractLog.InventoryId).
				Delete(&general.PlatformMemberInventorySkin{}).Error; err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return err
	}
	return nil
}

func getSkinName(req *SkinExtractReq) string {
	// 組合皮膚名稱
	skinBase := req.MemberSkin.ProductName
	skinWearDegree := skinWearDegreeMapping[req.MemberSkin.WearDegree]

	var skinName string
	if skinWearDegree != "" {
		skinName = fmt.Sprintf("%s (%s)", skinBase, skinWearDegree)
	} else {
		skinName = skinBase
	}
	return skinName
}
