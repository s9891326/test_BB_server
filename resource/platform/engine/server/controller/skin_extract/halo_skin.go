package skin_extract

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"foundation"
	"foundation/httputil"
	"github.com/shopspring/decimal"
	pb "proto/platform/go"
	"sort"
	"strconv"
	"strings"
)

// API文件: https://apifox.com/apidoc/shared/6807e0a6-f20c-4fd3-a3fd-862b11806d8f/api-265845194
const (
	haloApiDomain = "https://openapi.cs2dt.com"
	haloAppKey    = ""
	haloAppSecret = ""
)

// haloQueryModel 查詢價格結果
type haloQueryModel struct {
	Data struct {
		Limit int64 `json:"limit"`
		List  []struct {
			// 遊戲id
			AppID int64 `json:"appId"`
			// 遊戲名稱
			AppName string `json:"appName"`
			// 商品特殊id
			ClassInfoID string `json:"classInfoId"`
			// 人民幣價格（人民幣）
			CnyPrice float64 `json:"cnyPrice"`
			// 出貨類型 1 人工出貨 2 自動出貨
			Delivery int64 `json:"delivery"`
			// 商品描述
			Description string `json:"description"`
			// 在售 id
			ID string `json:"id"`
			// 飾品id
			ItemID string `json:"itemId"`
			// 飾品名稱
			ItemName string `json:"itemName"`
			// steam官方唯一名稱（英文）
			MarketHashName string `json:"marketHashName"`
			// 在售飾品價格
			Price string `json:"price"`
			// 賣家資訊
			SellerInfo struct {
				Avatar       string `json:"avatar"`
				DeliveryInfo struct {
					Day15 haloDeliveryStatsItem `json:"day15,omitempty"`
					Day7  haloDeliveryStatsItem `json:"day7,omitempty"`
				} `json:"deliveryInfo,omitempty"`
				LastActive  int64  `json:"lastActive"`
				Nickname    string `json:"nickname"`
				PlatformID  int64  `json:"platformId"`
				ThirdUserID string `json:"thirdUserId"`
				UserID      string `json:"userId"`
				Verified    int64  `json:"verified"`
			} `json:"sellerInfo,omitempty"`
			SevenAvgDeliverTime   float64 `json:"sevenAvgDeliverTime"`
			FifteenAvgDeliverTime float64 `json:"fifteenAvgDeliverTime"`
		} `json:"list"`
	} `json:"data,omitempty"`
	ErrorCode int64                  `json:"errorCode"`
	ErrorData map[string]interface{} `json:"errorData,omitempty"`
	ErrorMsg  string                 `json:"errorMsg"`
	Success   bool                   `json:"success"`
}

// haloDeliveryStatsItem
type haloDeliveryStatsItem struct {
	DeliveryAvgTime     string `json:"deliveryAvgTime"`
	DeliveryNoneNum     int64  `json:"deliveryNoneNum"`
	DeliverySuccessRate string `json:"deliverySuccessRate"`
}

// haloQuickBuyModel 購買結果
type haloQuickBuyModel struct {
	Data struct {
		// 購買實際支付金額（T幣）
		BuyPrice float64 `json:"buyPrice"`
		// 出貨模式，1=人工，2自動
		Delivery int64 `json:"delivery"`
		// 如果購買自動出貨物品時選擇了立即傳送報價，則會傳回這個offerId，可以使用報價詳情介面查看
		OfferID string `json:"offerId"`
		// 訂單id
		OrderID string `json:"orderId"`
	} `json:"data,omitempty"`
	ErrorCode int64                  `json:"errorCode"`
	ErrorData map[string]interface{} `json:"errorData,omitempty"`
	ErrorMsg  string                 `json:"errorMsg"`
	Success   bool                   `json:"success"`
}

// haloBalanceModel 會員餘額
type haloBalanceModel struct {
	Data struct {
		Data   string `json:"data"`
		Name   string `json:"name"`
		UserID string `json:"userId"`
	} `json:"data,omitempty"`
	ErrorCode int64                  `json:"errorCode"`
	ErrorData map[string]interface{} `json:"errorData,omitempty"`
	ErrorMsg  string                 `json:"errorMsg"`
	Success   bool                   `json:"success"`
}

type haloSkin struct{}

// Extract
// 先打查詢API，來抓最低價格，然後進行價格判斷(是否為0、是否大於我們皮膚的定價)
// 確定沒問題後，進行皮膚購買
func (h haloSkin) Extract(req *SkinExtractReq, resp *pb.Empty) error {
	if req.PriceInfo == nil {
		priceInfo, err := h.GetPriceInfo(req)
		if err != nil {
			resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SEARCH_SKIN_ERROR
			resp.Data.ErrorMessage = err.Error()
			return err
		}
		req.PriceInfo = &priceInfo
	}

	// 判斷當前價格是否大於皮膚定價(不進行購買，通知後台人員)
	if req.PriceInfo.Price.IsZero() {
		msg := fmt.Sprintf("Can't find this skin price. skin:%s, price: %s",
			req.MemberSkin.Name, req.PriceInfo.Price)
		foundation.Error(msg)
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_CANNOT_FIND_THIS_SKIN_PRICE
		resp.Data.ErrorMessage = msg
		return errors.New(msg)
	}

	// 大於我們的定價時，通知後台用戶採取後台人員發貨(可能是從其他第三找相同的皮膚給該用戶)
	if req.PriceInfo.Price.GreaterThan(req.MemberSkin.Price) {
		msg := fmt.Sprintf("skin name: %s current price: %s greater than minimum price: %s",
			req.MemberSkin.Name, req.MemberSkin.Price.String(), req.PriceInfo.Price.String())
		foundation.Error(msg)
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SEARCH_SKIN_PRICE_GREATER_THAN_PRICE
		resp.Data.ErrorMessage = msg
		return errors.New(msg)
	}

	// call第三方 購買API(幫用戶買對應的皮膚，並自動發貨給用戶)
	data := map[string]any{
		"outTradeNo": req.SkinExtractLog.OrderId,
		"tradeUrl":   req.Member.SteamTranUrl,
		"productId":  req.PriceInfo.ProductId,
		"buyPrice":   req.PriceInfo.Price,
	}
	foundation.Info("HaloSkin Extract data:", data)
	buyResp, err := httputil.PostJsonBody[haloQuickBuyModel](
		fmt.Sprintf("%s/v2/trade/v2/buy?app-key=%s", haloApiDomain, haloAppKey),
		data,
	)
	if err != nil {
		foundation.Error(fmt.Sprintf("Haloskin buy skin error: %+v", buyResp))
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return err
	}

	// 處理失敗邏輯
	if !buyResp.Success {
		foundation.Error(fmt.Sprintf("Haloskin buy skin error: %+v", buyResp))
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SEARCH_SKIN_ERROR
		resp.Data.ErrorMessage = buyResp.ErrorMsg
		return errors.New(buyResp.ErrorMsg)
	}

	req.SkinExtractLog.PurchasePrice = decimal.NewFromFloat(buyResp.Data.BuyPrice)
	if err := afterSuccess(req); err != nil {
		foundation.Error(fmt.Sprintf("Haloskin buy skin error: %+v", buyResp))
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SEARCH_SKIN_ERROR
		resp.Data.ErrorMessage = err.Error()
		return err
	}

	return nil
}

// GetPriceInfo 取得單筆皮膚價格
func (h haloSkin) GetPriceInfo(req *SkinExtractReq) (skinExtractPriceInfo, error) {
	skinName := getSkinName(req)
	itemId, ok := skinMap[skinName]
	if !ok {
		msg := fmt.Sprintf("Can't find this skin name: %s", skinName)
		foundation.Error(msg)
		return skinExtractPriceInfo{}, errors.New(msg)
	}

	// call第三方 查詢當前皮膚價格(人工、自動發貨)
	queryResp, err := httputil.GetJsonBody[haloQueryModel](
		fmt.Sprintf("%s/v2/product/v1/sell/list?app-key=%s&itemId=%d",
			haloApiDomain, haloAppKey, itemId),
	)
	if err != nil {
		return skinExtractPriceInfo{}, err
	}

	if queryResp.Data.List == nil {
		msg := fmt.Sprintf("This skin name: %s don't have price", skinName)
		foundation.Error(msg)
		return skinExtractPriceInfo{}, nil
	}

	// 去找最低價格中是否有自動發貨的皮膚
	queryData := queryResp.Data.List[0]
	req.Delivery = queryData.Delivery
	minPrice := queryData.Price
	for _, data := range queryResp.Data.List {
		if data.Price == minPrice && data.Delivery == 2 {
			// 有相同價格自動發貨的話就選擇自動發貨
			queryData = data
			req.Delivery = 2
			break
		} else if data.Price > minPrice {
			break
		}
	}

	price, _ := decimal.NewFromString(minPrice)
	// fixme: 暫定用7天平均發貨時間當發貨時間
	// 轉換7天平均發貨時間為小時，並無條件進位
	priceInfo := skinExtractPriceInfo{
		Price:        price,
		DeliveryTime: decimal.NewFromFloat(queryData.SevenAvgDeliverTime / 60 / 60).Ceil(),
	}
	req.PriceInfo = &priceInfo

	return priceInfo, nil
}

// GetBalance 查詢在haloSkin上的餘額
func (h haloSkin) GetBalance() string {
	balanceResp, err := httputil.GetJsonBody[haloBalanceModel](
		fmt.Sprintf("%s/v2/user/v1/t-coin/balance?app-key=%s",
			haloApiDomain, haloAppKey),
	)
	if err != nil {
		foundation.Error(err.Error())
		return ""
	}
	if balanceResp.ErrorCode != 0 {
		foundation.Error(balanceResp.ErrorMsg)
		return ""
	}

	return balanceResp.Data.Data
}

// GetSupplyQuotaDetail 增加人工、自動發貨各10筆方法
func (h haloSkin) GetSupplyQuotaDetail(req *SkinExtractReq) ([]skinExtractPriceInfo, error) {
	skinName := getSkinName(req)
	itemId, ok := skinMap[skinName]
	if !ok {
		msg := fmt.Sprintf("Can't find this skin name: %s", skinName)
		foundation.Error(msg)
		return []skinExtractPriceInfo{}, errors.New(msg)
	}

	// 取得10筆自動發貨皮膚價格
	autoQueryResp, err := httputil.GetJsonBody[haloQueryModel](
		fmt.Sprintf("%s/v2/product/v1/sell/list?app-key=%s&itemId=%d&delivery=2&limit=10",
			haloApiDomain, haloAppKey, itemId),
	)
	if err != nil {
		foundation.Error(fmt.Sprintf("This skin name: %s get supply quota detail error: %s", skinName, err))
		return []skinExtractPriceInfo{}, err
	}

	// 取得10筆人工發貨皮膚價格
	manualQueryResp, err := httputil.GetJsonBody[haloQueryModel](
		fmt.Sprintf("%s/v2/product/v1/sell/list?app-key=%s&itemId=%d&delivery=1&limit=10",
			haloApiDomain, haloAppKey, itemId),
	)
	if err != nil {
		foundation.Error(fmt.Sprintf("This skin name: %s get supply quota detail error: %s", skinName, err))
		return []skinExtractPriceInfo{}, err
	}

	result := make([]skinExtractPriceInfo, 0)
	for _, data := range append(autoQueryResp.Data.List, manualQueryResp.Data.List...) {
		price, _ := decimal.NewFromString(data.Price)

		deliveryTime := decimal.Zero
		if data.Delivery == 1 {
			deliveryTime = decimal.NewFromFloat(data.SevenAvgDeliverTime / 60 / 60).Ceil()
		}
		result = append(result, skinExtractPriceInfo{
			Price:        price,
			DeliveryTime: deliveryTime,
			ProductId:    data.ID,
		})
	}

	return result, nil
}

func (h haloSkin) Name() string {
	return "haloSkin"
}

// VerifyHaloSkinSign 驗證haloSkin callback sign是否正確
func VerifyHaloSkinSign(params map[string]interface{}) bool {
	// 排除 sign 字段
	var sign string
	signParams := make(map[string]string)
	for k, v := range params {
		if k == "sign" {
			sign = fmt.Sprintf("%v", v)
			continue
		}
		switch val := v.(type) {
		case string:
			signParams[k] = val
		case int:
			signParams[k] = strconv.Itoa(val)
		case float64:
			if float64(int(val)) == val {
				signParams[k] = fmt.Sprintf("%d", int(val))
			}
		default:
			signParams[k] = fmt.Sprintf("%v", val)
		}
	}

	// 字典排序 (key 按照 ASCII 升序排列)
	keys := make([]string, 0, len(signParams))
	for k := range signParams {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 組成簽名原始字串
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(fmt.Sprintf("%s=%s&", k, signParams[k]))
	}

	// 加上 haloAppSecret
	sb.WriteString("sign=")
	sb.WriteString(haloAppSecret)

	// MD5 並轉大寫
	hash := md5.Sum([]byte(sb.String()))
	calculatedSign := strings.ToUpper(hex.EncodeToString(hash[:]))

	return calculatedSign == strings.ToUpper(sign)
}
