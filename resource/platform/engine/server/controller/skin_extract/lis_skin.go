package skin_extract

import (
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"foundation/httputil"
	"github.com/shopspring/decimal"
	"net/url"
	pb "proto/platform/go"
	"strconv"
)

// API文件: https://lis-skins.stoplight.io/docs/lis-skins/f50c0w3odutep-buy-a-skin-s-for-a-specific-user
const (
	lisAppDomain = "https://api.lis-skins.com/v1"
	LisAppKey    = ""
)

// lisBalanceModel 會員餘額
type lisBalanceModel struct {
	Data struct {
		Balance float64 `json:"balance"`
	} `json:"data,omitempty"`
	Error string `json:"error"`
}

// lisQueryModel 查詢價格結果
type lisQueryModel struct {
	Data []struct {
		Id          int64   `json:"id"`            // Skin ID (used for purchase)
		Name        string  `json:"name"`          // Skin Name
		Price       float64 `json:"price"`         // Sin Price
		UnlockAt    *string `json:"unlock_at"`     // Skin unlock date
		ItemClassId string  `json:"item_class_id"` // Class ID from Steam Inventory. Can be used to get a skin image
		CreatedAt   string  `json:"created_at"`    // Date the skin was added to our database
		ItemFloat   string  `json:"item_float"`    // Skin Float value
		NameTag     *string `json:"name_tag"`      // Skin Name Tag value
		ItemAssetId string  `json:"item_asset_id"`
		GameId      string  `json:"game_id"`
	} `json:"data"`
	Meta struct {
		NextCursor string `json:"next_cursor"`
		PerPage    int64  `json:"per_page"`
	}
	Error string `json:"error"`
}

// lisBuyModel 購買結果
type lisBuyModel struct {
	Data struct {
		PurchaseId int     `json:"purchase_id"`
		SteamId    string  `json:"steam_id"`
		CreatedAt  string  `json:"created_at"`
		CustomId   *string `json:"custom_id"`
		Skins      []struct {
			Id        int      `json:"id"`
			Name      string   `json:"name"`
			ItemFloat *float64 `json:"item_float"`
			UnlockAt  *string  `json:"unlock_at"`
			Price     float64  `json:"price"`
			// wait_unlock: 等待解鎖
			// wait_accept: 等待用戶接受
			// accepted: 用戶以接受
			// return: 取消購買，返還給平台
			// processing: 平台發送給用戶中
			// wait_withdraw: 等待我們提取給用戶
			Status string `json:"status"`
			// null wait_withdraw_timeout manual_cancel trade_timeout trade_create_error trade_canceled rollback_user rollback_supplier
			ReturnReason              string   `json:"return_reason"`
			ReturnChargedCommission   *float64 `json:"return_charged_commission"`
			Error                     string   `json:"error"`
			SteamTradeOfferId         *string  `json:"steam_trade_offer_id"`
			SteamTradeOfferCreatedAt  *string  `json:"steam_trade_offer_created_at"`
			SteamTradeOfferExpiryAt   *string  `json:"steam_trade_offer_expiry_at"`
			SteamTradeOfferFinishedAt *string  `json:"steam_trade_offer_finished_at"`
		} `json:"skins"`
	} `json:"data,omitempty"`
	Error string `json:"error"`
}

// lisWithdrawModel 提領結果
type lisWithdrawModel struct {
	Data []struct {
		PurchaseId int     `json:"purchase_id"`
		SteamId    string  `json:"steam_id"`
		CreatedAt  string  `json:"created_at"`
		CustomId   *string `json:"custom_id"`
		Skins      []struct {
			Id                        int      `json:"id"`
			Name                      string   `json:"name"`
			ItemFloat                 *float64 `json:"item_float"`
			UnlockAt                  *string  `json:"unlock_at"`
			Price                     float64  `json:"price"`
			Status                    string   `json:"status"`
			ReturnReason              string   `json:"return_reason"`
			ReturnChargedCommission   *float64 `json:"return_charged_commission"`
			Error                     string   `json:"error"`
			SteamTradeOfferId         *string  `json:"steam_trade_offer_id"`
			SteamTradeOfferCreatedAt  *string  `json:"steam_trade_offer_created_at"`
			SteamTradeOfferExpiryAt   *string  `json:"steam_trade_offer_expiry_at"`
			SteamTradeOfferFinishedAt *string  `json:"steam_trade_offer_finished_at"`
		} `json:"skins"`
	} `json:"data,omitempty"`
	Error string `json:"error"`
}

type lisSkin struct{}

// GetPriceInfo 取得單筆解鎖的皮膚價格
func (l lisSkin) GetPriceInfo(req *SkinExtractReq) (skinExtractPriceInfo, error) {
	// 組合皮膚名稱
	skinName := getSkinName(req)
	values := url.Values{}
	values.Add("game", "csgo")
	values.Add("name", skinName)
	values.Add("only_unlocked", "1")
	values.Add("sort_by", "lowest_price")

	queryResp, err := httputil.GetJsonBody[lisQueryModel](
		fmt.Sprintf("%s/market/search?%s", lisAppDomain, values.Encode()),
		httputil.SetJwtToken(LisAppKey))
	if err != nil {
		foundation.Error(fmt.Sprintf("This skin name: %s get price error: %s", skinName, err))
		return skinExtractPriceInfo{}, err
	}

	if queryResp.Error != "" || queryResp.Data == nil {
		foundation.Error(fmt.Sprintf("This skin name: %s don't have price, error: %s", skinName, queryResp.Error))
		return skinExtractPriceInfo{}, errors.New(queryResp.Error)
	}

	data := queryResp.Data[0]

	return skinExtractPriceInfo{
		Price:        decimal.NewFromFloat(data.Price),
		DeliveryTime: decimal.Zero,
		ProductId:    strconv.Itoa(int(data.Id)),
	}, nil
}

// Extract 提取皮膚
func (l lisSkin) Extract(req *SkinExtractReq, resp *pb.Empty) error {
	if req.PriceInfo == nil {
		priceInfo, err := l.GetPriceInfo(req)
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

	// fixme: 確定partner、token代表的意思
	data := map[string]any{
		"ids":       []string{req.PriceInfo.ProductId},
		"partner":   req.Member.SteamTranUrl,
		"token":     req.Member.SteamTranUrl,
		"custom_id": req.SkinExtractLog.OrderId,
	}
	foundation.Info("LisSkin Extract data:", data)
	header := map[string]string{
		"Content-Type": "application/json",
	}
	buyResp, err := httputil.DoPostRequest[lisBuyModel](
		fmt.Sprintf("%s/market/buy", lisAppDomain),
		data,
		header,
		httputil.SetJwtToken(LisAppKey),
	)
	if err != nil {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
		resp.Data.ErrorMessage = err.Error()
		return err
	}

	if buyResp.Error != "" {
		foundation.Error(fmt.Sprintf("LisSkin buy skin error: %+v", buyResp))
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SEARCH_SKIN_ERROR
		resp.Data.ErrorMessage = buyResp.Error
		return errors.New(buyResp.Error)
	}

	req.SkinExtractLog.PurchasePrice = decimal.NewFromFloat(buyResp.Data.Skins[0].Price)
	req.SkinExtractLog.ProductId = strconv.Itoa(buyResp.Data.Skins[0].Id)
	if err := afterSuccess(req); err != nil {
		foundation.Error(fmt.Sprintf("LisSkin buy skin error: %+v", buyResp))
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SEARCH_SKIN_ERROR
		resp.Data.ErrorMessage = err.Error()
		return err
	}

	// 如果皮膚狀態已經是 "processing" 代表是已解鎖，會立即的發送給用戶，就做成功提取的流程
	if buyResp.Data.Skins[0].Status == "processing" {
		if err := SuccessExtract(req.SkinExtractLog.OrderId); err != nil {
			foundation.Error("LisSkin extract error: ", err.Error())
		}
	}

	return nil
}

// GetBalance 取得該平台當前餘額
func (l lisSkin) GetBalance() string {
	balanceResp, err := httputil.GetJsonBody[lisBalanceModel](
		fmt.Sprintf("%s/user/balance", lisAppDomain),
		httputil.SetJwtToken(LisAppKey),
	)
	if err != nil {
		foundation.Error("lisSkin GetBalance: ", err.Error())
		return ""
	}
	if balanceResp.Error != "" {
		foundation.Error("lisSkin GetBalance: ", balanceResp.Error)
		return ""
	}

	return strconv.FormatFloat(balanceResp.Data.Balance, 'f', -1, 64)
}

// GetSupplyQuotaDetail 增加人工、自動發貨各10筆方法
func (l lisSkin) GetSupplyQuotaDetail(req *SkinExtractReq) ([]skinExtractPriceInfo, error) {
	skinName := getSkinName(req)
	values := url.Values{}
	values.Add("game", "csgo")
	values.Add("name", skinName)
	values.Add("only_unlocked", "1")
	values.Add("sort_by", "lowest_price")

	unlockResp, err := l.getSkinPrice(values)
	if err != nil {
		foundation.Error(fmt.Sprintf("This skin name: %s get supply quota detail error: %s", skinName, err))
		return []skinExtractPriceInfo{}, err
	}

	values.Set("only_unlocked", "0")
	lockResp, err := l.getSkinPrice(values)
	if err != nil {
		foundation.Error(fmt.Sprintf("This skin name: %s get supply quota detail error: %s", skinName, err))
		return []skinExtractPriceInfo{}, err
	}

	result := make([]skinExtractPriceInfo, 0)
	for _, data := range append(unlockResp.Data, lockResp.Data...) {
		result = append(result, skinExtractPriceInfo{
			Price:        decimal.NewFromFloat(data.Price),
			DeliveryTime: decimal.Zero,
			ProductId:    strconv.Itoa(int(data.Id)),
		})
	}

	return result, nil
}

func (l lisSkin) getSkinPrice(values url.Values) (lisQueryModel, error) {
	queryResp, err := httputil.GetJsonBody[lisQueryModel](
		fmt.Sprintf("%s/market/search?%s", lisAppDomain, values.Encode()),
		httputil.SetJwtToken(LisAppKey))
	if err != nil {
		return lisQueryModel{}, err
	}

	if queryResp.Error != "" {
		return lisQueryModel{}, errors.New(queryResp.Error)
	}
	return *queryResp, nil
}

func (l lisSkin) Name() string {
	return "lisSkin"
}

// WithdrawAllUnlockSkins 從第三方庫存中提取所有已經解鎖的皮膚給用戶
func (l lisSkin) WithdrawAllUnlockSkins() error {
	channelId := SkinExtractManager.GetIdByName(l.Name())

	// 抓出渠道是lisSkin + 已審核 + product_id不是null
	var orderIds []general.SkinExtractLog
	if err := dbutil.DB.Model(orderIds).
		Select(`order_id`).
		Where("channel_id = ? AND status = ? AND product_id IS NOT NULL", channelId, pb.ExtractReviewStatus_REVIEW_STATUS_REVIEWED).
		Find(&orderIds).Error; err != nil {
		return err
	}

	// fixme: 不確定是否可以這樣帶輸入參數
	data := map[string]any{
		"custom_id": orderIds,
	}
	foundation.Info("LisSkin WithdrawAllUnlockSkins data:", data)
	header := map[string]string{
		"Content-Type": "application/json",
	}
	withdrawResp, err := httputil.DoPostRequest[lisWithdrawModel](
		fmt.Sprintf("%s/market/withdraw-all", lisAppDomain),
		data,
		header,
		httputil.SetJwtToken(LisAppKey),
	)
	if err != nil {
		return err
	}

	for _, data := range withdrawResp.Data {
		if len(data.Skins) == 0 {
			foundation.Error("LisSkin withdraw don't have any skins: ", data)
			continue
		}

		skin := data.Skins[0]
		if skin.Status == "wait_withdraw" {
			if err := SuccessExtract(*data.CustomId); err != nil {
				foundation.Error("LisSkin extract error: ", err.Error())
			}
		}
		foundation.Info(fmt.Sprintf("LisSkin order_id: %s status: %s is not unlocked", *data.CustomId, skin.Status))
	}

	return nil
}
