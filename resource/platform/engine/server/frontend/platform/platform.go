package platform

import (
	"context"
	"engine/server/admin/activitymanager"
	"engine/server/admin/blind_box"
	"engine/server/admin/membermanger"
	"engine/server/controller"
	"errors"
	"fmt"
	"foundation"
	"foundation/azureutil"
	"foundation/datautil"
	"foundation/dbutil"
	"foundation/defaultvalue"
	"foundation/general"
	"foundation/redisutil/synchan/synctopic"
	"math"
	"math/rand/v2"
	platform_proto "proto/platform/go"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var urlRegex = regexp.MustCompile(`^(https?|http)://[^\s/$.?#].[^\s]*$`)
var clientSeedRegex = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

func clientSeedMatch(word []byte) bool {
	return clientSeedRegex.Match(word)
}
func urlRegexMatch(url []byte) bool {
	return urlRegex.Match(url)
}

var ServerIns platform_proto.LogicFrontPlatformServer = Server{}

type Server struct {
	platform_proto.UnimplementedLogicFrontPlatformServer
}

func (Server) NotificationRead(ctx context.Context, req *platform_proto.LogicFrontNotificationReadReq) (
	*platform_proto.FrontNotificationReadResp, error) {
	if req.Req.Readall {
		//err := notifysettingscache.MemberSetReadAllNotifys(context.Background(), general.MemberId(req.MemberBasic.MemberId))
		//if err != nil {
		//	return nil, err
		//}
		return &platform_proto.FrontNotificationReadResp{}, nil
	}
	//nMsg, err := notifysettingscache.MemberReadNotifys(
	//	context.Background(),
	//	general.MemberId(req.MemberBasic.MemberId),
	//	int64(req.Req.ReadId))
	//if err != nil {
	//	return nil, err
	//}
	//return nMsg, nil
	return &platform_proto.FrontNotificationReadResp{}, nil
}

func (Server) SetClientSeed(ctx context.Context, req *platform_proto.LogicFrontSetClientSeedReq) (*platform_proto.Empty, error) {
	if req.Req == nil || len(req.Req.ClientSeed) != 6 || !clientSeedMatch([]byte(req.Req.ClientSeed)) {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_PERSONAL_CLIENT_SEED,
			},
		}, nil
	}
	update := general.PlatformMemberSettings{
		ClientSeed: req.Req.ClientSeed,
	}

	if err := dbutil.DB.Model(update).
		Where("member_id = ?", req.MemberBasic.MemberId).
		Updates(&update).Error; err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}

func (Server) PvpHistoryList(ctx context.Context, req *platform_proto.LogicFrontPvpHistoryListReq) (*platform_proto.FrontPvpHistoryListResp, error) {
	// 最多查90天內
	if time.Unix(req.Req.EarliestTime, 0).Before(time.Now().Add(time.Hour * 24 * -90)) {
		return &platform_proto.FrontPvpHistoryListResp{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
			},
		}, nil
	}

	var recordItems []*platform_proto.FrontPvpHistoryListResp_FrontPvpHistoryListRespItem

	query := dbutil.DB.
		Select("pvp_uuid,extract(epoch from created_at)::int8 start_at,spec_player_num player_num_mod,spec_win_condition win_cond,cost,?=ANY(win_member_ids) is_win", req.MemberBasic.MemberId).
		Model(general.PlatformMemberPvpLog{}).
		Where("created_at>=? AND created_at<=?", time.Unix(req.Req.EarliestTime, 0), time.Unix(req.Req.LatestTime, 0)).
		Where("?=ANY(pvp_member_ids)", req.MemberBasic.MemberId)

	if req.Req.PlayerNumMod != nil {
		query.Where("spec_player_num=?", req.Req.PlayerNumMod)
	}
	if req.Req.WinCond != nil {
		query.Where("spec_win_condition=?", req.Req.WinCond)
	}
	if req.Req.IsWin != nil {
		if *req.Req.IsWin {
			query.Where("? = ANY(win_member_ids)", req.MemberBasic.MemberId)
		} else {
			query.Where("? != ANY(win_member_ids)", req.MemberBasic.MemberId)
		}
	}
	err := query.Find(&recordItems).Error
	if err != nil {
		return nil, err
	}

	return &platform_proto.FrontPvpHistoryListResp{
		Items: recordItems,
	}, nil
}

func (Server) PlayerInformationFind(ctx context.Context, req *platform_proto.LogicPlayerInformationFindReq) (
	*platform_proto.PlayerInformationFindResp, error) {

	itemSelect := dbutil.DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Select("dmis.uuid,dbbs.uuid skin_uuid").
			Table(general.PlatformMemberInventorySkin{}.TableName()+" dmis").
			Joins("LEFT JOIN data_blind_box_skin dbbs ON dbbs.id = skin_id ").
			Joins("JOIN "+general.PlatformMemberAuth{}.TableName()+" dma ON dma.id = dmis.member_id").
			Where("dma.uuid = ? and dmis.deleted_at is null", req.Req.MemberUuid).Find([]struct{}{})
	})

	resp := &platform_proto.PlayerInformationFindResp{
		Resp: &platform_proto.PlayerInformationFindResp_PlayerInformation{},
	}
	err := dbutil.DB.Raw("with pmis as("+itemSelect+") ?",
		dbutil.DB.
			Select("pma.avatar,pma.avatarfull,dms.level member_level,dms.consumption member_level_exp,json_agg(row_to_json(pmis.*)) items").
			Table("pmis,"+general.PlatformMemberAuth{}.TableName()+" pma").
			Joins("LEFT JOIN "+general.PlatformMemberStatistics{}.TableName()+" dms ON pma.id=dms.member_id").
			Where("pma.uuid =?", req.Req.MemberUuid).
			Group("pma.id,dms.member_id"),
	).Find(resp.Resp).Error

	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (Server) SellInventorySkin(ctx context.Context, req *platform_proto.LogicFrontSellInventorySkinReq) (*platform_proto.Empty, error) {
	module := struct {
		general.PlatformMemberInventorySkin
		general.BlindBoxSkin
		ItemIds datautil.UArray
		SkinIds datautil.UArray
	}{}

	var currencyWallet *platform_proto.CurrencyWallet
	err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		qtx := tx.
			Select("currency,SUM(bbs.price) price,array_agg(pis.id::int8) item_ids, array_agg(pis.skin_id::int8) skin_ids").
			Table(module.PlatformMemberInventorySkin.TableName()+" pis").
			Joins("JOIN "+module.BlindBoxSkin.TableName()+" bbs ON pis.skin_id=bbs.id").
			Where("pis.member_id=? AND pis.deleted_at IS NULL", general.MemberId(req.MemberBasic.MemberId))

		if !req.Req.IsSellAll {
			qtx.Where("pis.uuid IN (?)", req.Req.SelectItemsUuid)
		}

		err := qtx.
			Where("sel.id IS NULL").
			Joins("LEFT JOIN " + general.SkinExtractLog{}.TableName() + " sel ON pis.id=sel.inventory_id and sel.status in (1,2,3,6,7)").
			Group("bbs.currency"). // NOTE 如果未來有武器有多種不同的點數售價 這裡要改
			Scan(&module).Error
		if err != nil {
			return err
		}

		if len(module.ItemIds) == 0 {
			return errors.New("no skin to sell")
		}
		delResult := tx.
			Table(module.PlatformMemberInventorySkin.TableName()+" pis").
			Delete(&module.PlatformMemberInventorySkin, "id IN (?)", module.ItemIds.Origin())
		if !req.Req.IsSellAll && delResult.RowsAffected != int64(len(req.Req.SelectItemsUuid)) {
			return errors.New("len(req.Req.SelectItemsUuid) != int(delResult.RowsAffected) not match req.Req.SelectItemsUuid")
		}

		if delResult.Error != nil {
			return err
		}

		if err := tx.Model(general.SkinSellLog{}).Create(&general.SkinSellLog{
			MemberId:    general.MemberId(req.MemberBasic.MemberId),
			SellSkinIds: module.SkinIds.Origin(),
			Amount:      module.Price,
		}).Error; err != nil {
			return err
		}

		currencyWallet, err = controller.UpdateBalanceWallet(
			tx,
			[]general.MemberId{general.MemberId(req.MemberBasic.MemberId)},
			module.Currency,
			module.Price.String())
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := synctopic.WsBalanceSync.ChanCachePush(
		context.Background(),
		synctopic.BalanceMessage{
			MemberId: general.MemberId(req.MemberBasic.MemberId),
			Balance:  currencyWallet,
		},
		0); err != nil {
		foundation.Error("SellInventorySkin sync balance ", "error:", err)
	}
	return &platform_proto.Empty{}, nil
}

func (Server) SetDepositLimit(ctx context.Context, req *platform_proto.LogicFrontSetDepositLimitReq) (
	*platform_proto.Empty, error) {

	iAmount, err := strconv.Atoi(req.Req.Amount)
	if err != nil || iAmount <= 0 {
		return nil, errors.New("invalid amount")
	}
	//seted, err := depositlimitcatch.SetMemberDepositLimit(
	//	general.MemberId(req.MemberBasic.MemberId),
	//	depositlimitcatch.Limit{
	//		Until:  time.Now().Add(time.Hour * 24 * time.Duration(req.Req.DaysNum)),
	//		Amount: int64(iAmount),
	//	},
	//)
	//if err != nil {
	//	return nil, err
	//}
	//if seted {
	//	return &platform_proto.Empty{
	//		Data: &platform_proto.Response{
	//			ErrorCode: platform_proto.ErrorCode_ERRORCODE_WALLET_LIMIT_ALREADY_SET,
	//		},
	//	}, nil
	//}
	return &platform_proto.Empty{}, nil
}

func (Server) BoxOpenFairCheck(ctx context.Context, req *platform_proto.LogicFrontBoxOpenFairCheckReq) (
	*platform_proto.FrontBoxOpenFairCheckResp, error) {
	_, skin, _, err := controller.OpenBoxFair(req.Req.ProbGroupUuid, req.Req.ServerSeed, []string{req.Req.ClientSeed})
	if err != nil {
		return nil, err
	}
	resp := &platform_proto.FrontBoxOpenFairCheckResp{
		Data:     &platform_proto.Response{},
		SkinUuid: skin.UUID,
	}

	return resp, nil
}

// SetSteamTranUrl implements platform_proto.LogicFrontPlatformServer.
func (Server) SetSteamTranUrl(ctx context.Context, req *platform_proto.LogicFrontSetSteamTranUrlReq) (*platform_proto.Empty, error) {
	if req.MemberBasic.SteamId == "" {

	}
	if !urlRegex.Match([]byte(req.Req.TranUrl)) {
		return &platform_proto.Empty{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST,
			},
		}, nil
	}
	err := dbutil.DB.Model(&general.PlatformMemberAuth{}).
		Where("id = ?", req.MemberBasic.MemberId).
		Update("steam_tran_url", req.Req.TranUrl).Error

	if err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil
}

// AuthPasswordReset implements platform_proto.LogicFrontPlatformServer.
func (Server) AuthPasswordReset(ctx context.Context, req *platform_proto.LogicFrontAuthPasswordResetReq) (*platform_proto.Empty, error) {
	//isNotFound, err := verifyutil.PasswordAuthTwoStepVerify(req.MemberBasic.Email, req.Req.PasswordReset.TwoStepCode)
	//if err != nil {
	//	return nil, err
	//}
	//if isNotFound {
	//	return &platform_proto.Empty{
	//		Data: &platform_proto.Response{
	//			ErrorCode: platform_proto.ErrorCode_ERRORCODE_AUTH_TWO_STEP_NOT_MATCH,
	//		},
	//	}, nil
	//}

	if err := controller.MemberPasswordUpdate(
		dbutil.DB,
		general.MemberId(req.MemberBasic.MemberId),
		req.Req.PasswordReset.NewPassword,
	); err != nil {
		return nil, err
	}

	return &platform_proto.Empty{}, nil

}

// AuthPasswordResetSendTwoStepReq implements platform_proto.LogicFrontPlatformServer.
func (Server) AuthPasswordResetSendTwoStepReq(ctx context.Context, req *platform_proto.LogicFrontEmptyReq) (*platform_proto.Empty, error) {
	//twoStepCode, err := verifyutil.PasswordAuthTwoStepSet(req.MemberBasic.Email, "")
	//if err != nil {
	//	return nil, err
	//}
	//
	//err = zohoutil.SendMailTwoStepCode(req.MemberBasic.Email, twoStepCode)
	//if err != nil {
	//	return nil, err
	//}
	//dbutil.DB.Model(general.SendMailLog{}).Create(general.SendMailLog{
	//	Reason:           general.SendMailLogReasonRegister,
	//	Email:            req.MemberBasic.Email,
	//	VerificationCode: twoStepCode,
	//})
	return &platform_proto.Empty{}, nil
}

// BuyBox implements platform_proto.LogicFrontPlatformServer.
func (Server) BuyBox(ctx context.Context, req *platform_proto.LogicFrontBuyBoxReq) (*platform_proto.FrontMemberInventoryResp, error) {
	if req.Req.BoxNum < 1 {
		return nil, errors.New("box num must be greater than 0")
	}
	memberSeed, err := controller.GetMemberClientSeed(
		dbutil.DB, general.MemberId(req.MemberBasic.MemberId))
	if err != nil {
		return nil, err
	}

	items, skins, err := controller.BuyBoxMember(
		general.MemberId(req.MemberBasic.MemberId),
		req.Req.BoxUuid, foundation.MakeRepeat(memberSeed, int(req.Req.BoxNum)),
		platform_proto.BoxSource_BOX_SOURCE_SHOP,
	)
	if err != nil {
		return nil, err
	}
	packOpenBoxToSync(req.Req.BoxUuid, req.MemberBasic.Uuid, skins)

	itemsDto := make([]*platform_proto.FrontMemberInventory, len(items))
	for k := range itemsDto {
		itemsDto[k] = &platform_proto.FrontMemberInventory{
			Uuid:     items[k].UUID,
			SkinUuid: skins[k].UUID,
		}
	}

	return &platform_proto.FrontMemberInventoryResp{
		Item: itemsDto,
	}, nil
}

// DailyBoxInfo implements platform_proto.LogicFrontPlatformServer.
//func (Server) DailyBoxInfo(ctx context.Context, req *platform_proto.LogicFrontEmptyReq) (*platform_proto.FrontDailyBoxInfoResp, error) {
//	res := &platform_proto.FrontDailyBoxInfoResp{
//		DailyBoxInfo: &platform_proto.FrontDailyBoxInfoResp_FrontDailyBoxInfo{},
//	}
//
//	scanData := struct {
//		DailyBoxList string
//		Threshold    bool
//	}{}
//	// TODO 之後要確認這邊是不是要有幣種判斷
//	// 盲盒的領取有限制，用戶每兩週必需存入 4 鎂元(暫定)，才能開啟每日盲盒，兩週內未達4鎂元入金時，無法開啟，(時間金額暫定)
//	var err error
//	dbutil.DB.
//		Select("json_agg(row_to_json(dbl)) daily_box_list,COALESCE((?),false) threshold",
//			dbutil.DB.Table(general.TopUpLog{}.TableName()).
//				Select("SUM(amount)>4").
//				Where("member_id=? AND finished_at>?",
//					req.MemberBasic.MemberId, time.Now().Add(-time.Hour*24*14)).
//				Group("member_id")).
//		Table("(?) dbl",
//			dbutil.DB.Table(general.DailyBox{}.TableName()+" db").
//				Select("level,bb.uuid box_uuid").
//				Joins("JOIN "+general.BlindBox{}.TableName()+" bb ON db.blind_box_id=bb.id"),
//		).Scan(&scanData)
//	res.DailyBoxInfo.DailyBoxList = scanData.DailyBoxList
//	res.DailyBoxInfo.Threshold = scanData.Threshold
//	res.DailyBoxInfo.OpenedUuid, err = dailyboxcatch.GetDailyBoxOpened(general.MemberId(req.MemberBasic.MemberId))
//	if err != nil {
//		return nil, err
//	}
//	return res, nil
//}

// DailyBoxOpen implements platform_proto.LogicFrontPlatformServer.
//func (Server) DailyBoxOpen(ctx context.Context, req *platform_proto.LogicFrontDailyBoxOpenReq) (*platform_proto.FrontMemberInventoryResp, error) {
//	// 先從每日箱子項查找箱子uuid
//	if req.Req == nil {
//		return nil, errors.New("empty uuid")
//	}
//	passThreshold := false
//	err := dbutil.DB.
//		Model(general.TopUpLog{}).
//		Select("COALESCE(SUM(amount)>4,false) pass_tThreshold").
//		Where("member_id=? AND finished_at > ?", req.MemberBasic.MemberId, time.Now().Add(-time.Hour*24*14)).
//		Scan(&passThreshold).Error
//	if err != nil {
//		return nil, err
//	}
//	if !passThreshold {
//		return &platform_proto.FrontMemberInventoryResp{
//			Data: &platform_proto.Response{ErrorCode: platform_proto.ErrorCode_ERRORCODE_BLINDBOX_DAILY_THRESHOLD_NOT_YET},
//		}, nil
//	}
//
//	// TODO OpenBox 再加個每日版本的 直接join查找
//	bBoxUUid := ""
//	err = dbutil.DB.Model(general.DailyBox{}).
//		Table(general.DailyBox{}.TableName()+" db").
//		Select("bb.uuid").
//		Joins("JOIN "+general.BlindBox{}.TableName()+" bb on bb.id=blind_box_id").
//		Joins("JOIN "+general.PlatformMemberStatistics{}.TableName()+" pms on pms.member_id=?", req.MemberBasic.MemberId).
//		Where("db.level=?", req.Req.Level).
//		Where("pms.level >=?", req.Req.Level).
//		First(&bBoxUUid).Error
//	if err != nil {
//		return nil, err
//	}
//	memberSeed, err := controller.GetMemberClientSeed(
//		dbutil.DB, general.MemberId(req.MemberBasic.MemberId))
//	if err != nil {
//		return nil, err
//	}
//	newInventory, skins, err := controller.BuyBoxMember(
//		general.MemberId(req.MemberBasic.MemberId),
//		bBoxUUid, []string{memberSeed},
//		platform_proto.BoxSource_BOX_SOURCE_DAILY,
//		func() error {
//			return dailyboxcatch.SetDailyBoxOpened(general.MemberId(req.MemberBasic.MemberId), req.Req.Level)
//		},
//	)
//	if err != nil {
//		// TODO error改成 直接參考檢查
//		if err.Error() == "dailybox opened already" {
//			return &platform_proto.FrontMemberInventoryResp{
//				Data: &platform_proto.Response{
//					ErrorCode: platform_proto.ErrorCode_ERRORCODE_BLINDBOX_DAILY_ALREADY,
//				},
//			}, nil
//		}
//		return nil, err
//	}
//
//	packOpenBoxToSync(bBoxUUid, req.MemberBasic.Uuid, skins)
//
//	return &platform_proto.FrontMemberInventoryResp{
//		Item: []*platform_proto.FrontMemberInventory{
//			{
//				Uuid:     newInventory[0].UUID,
//				SkinUuid: skins[0].UUID,
//			},
//		},
//	}, nil
//
//}

// GetBoxList implements platform_proto.LogicFrontPlatformServer.
func (Server) GetBoxList(ctx context.Context, req *platform_proto.LogicFrontEmptyReq) (*platform_proto.BlindBoxListResp, error) {
	res, err := blind_box.ServerIns.BlindBoxList(ctx, &platform_proto.LogicBlindBoxListReq{
		AdminBasic: &platform_proto.AdminBasic{
			AdminId: int32(defaultvalue.FrontCall.ID),
		},
		Req: &platform_proto.BlindBoxListReq{
			Page:     0,
			PageSize: 99999,
		},
	})
	if err != nil {
		return nil, err
	}

	for k := range res.Items {
		res.Items[k].Id = 0
	}

	return res, nil
}

// GetInventorySkinList implements platform_proto.LogicFrontPlatformServer.
func (Server) GetInventorySkinList(ctx context.Context, req *platform_proto.LogicFrontEmptyReq) (*platform_proto.FrontGetInventorySkinListResp, error) {
	inventoryInfo, err := controller.GetSkinInventory[controller.MemberInventoryInfo](dbutil.DB, general.MemberId(req.MemberBasic.MemberId))
	if err != nil {
		return nil, err
	}

	resp := &platform_proto.FrontGetInventorySkinListResp{
		Items: make([]*platform_proto.FrontMemberInventory, 0),
	}

	for _, info := range inventoryInfo {
		var tagList []platform_proto.InventoryTag
		for _, t := range info.Tags {
			tagList = append(tagList, platform_proto.InventoryTag(t))
		}

		resp.Items = append(resp.Items, &platform_proto.FrontMemberInventory{
			Uuid:          info.UUID,
			SkinUuid:      info.SkinUUID,
			StatusExtract: &info.StatusExtract,
			Tags:          tagList,
		})
	}

	return resp, nil
}

// GetSkinList implements platform_proto.LogicFrontPlatformServer.
func (Server) GetSkinList(ctx context.Context, req *platform_proto.LogicFrontEmptyReq) (*platform_proto.BlindBoxSkinListResp, error) {
	res, err := blind_box.ServerIns.BlindBoxSkinList(ctx,
		&platform_proto.LogicBlindBoxSkinListReq{
			AdminBasic: &platform_proto.AdminBasic{
				AdminId: int32(defaultvalue.FrontCall.ID),
			},
			Req: &platform_proto.BlindBoxSkinListReq{
				Page:     0,
				PageSize: 99999,
			},
		})
	if err != nil {
		return nil, err
	}

	for k := range res.Items {
		res.Items[k].Id = 0
	}

	return res, nil
}

type selectMix struct {
	general.PlatformMemberInventorySkin
	general.BlindBoxSkin
}

// SkinExchange implements platform_proto.LogicFrontPlatformServer.
func (Server) SkinExchange(ctx context.Context, req *platform_proto.LogicFrontSkinUpgradeReq) (*platform_proto.IsSuccess, error) {
	if len(req.Req.SelectItemsUuid) > 30 || len(req.Req.TargetSkinUuid) > 10 || len(req.Req.TargetSkinUuid) < 1 {
		return &platform_proto.IsSuccess{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BLINDBOX_EXCHANGE_SELECT_LIMIT,
			},
		}, nil
	}

	putinAmount, totalAmount, targetValue, selectItems, targetSkin, code, err := unitSkinUpgrade(ctx, req)
	if code != platform_proto.ErrorCode_ERRORCODE_OK {
		return &platform_proto.IsSuccess{
			Data: &platform_proto.Response{
				ErrorCode: code,
			},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	if totalAmount.LessThanOrEqual(targetValue) {
		return &platform_proto.IsSuccess{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BLINDBOX_EXCHANGE_AMOUNT_INSUFFICIENT,
			},
		}, nil
	}

	err = dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if len(req.Req.SelectItemsUuid) > 0 {
			deleteRes := tx.
				Where("uuid IN (?) AND member_id = ?", req.Req.SelectItemsUuid, req.MemberBasic.MemberId).
				Delete(&general.PlatformMemberInventorySkin{})
			// TX前面的查詢不包含在tx內 所以這裡必須再檢查
			if len(req.Req.SelectItemsUuid) != int(deleteRes.RowsAffected) {
				return fmt.Errorf("len(req.Req.SelectItemsUuid) != int(deleteRes.RowsAffected) not match req.Req.SelectItemsUuid=%v", req.Req.SelectItemsUuid)
			}
		}
		newBalance, err := func() ([]general.PlatformMemberBalance, error) {
			if !putinAmount.IsZero() {
				// TODO 未來優化 合併SQL
				if err := controller.Consumption(tx, []general.MemberId{general.MemberId(req.MemberBasic.MemberId)}, putinAmount.Neg().String()); err != nil {
					return nil, err
				}
				return controller.UpdateBalance(tx, []general.MemberId{general.MemberId(req.MemberBasic.MemberId)}, req.Req.Currency, putinAmount.Neg().String())
			}
			return controller.GetBalance(tx, general.MemberId(req.MemberBasic.MemberId), req.Req.Currency)
		}()
		if err != nil {
			return err
		}

		pushBalanceSync(general.MemberId(req.MemberBasic.MemberId), newBalance)

		newLog := general.SkinExchangeLog{
			MemberId: general.MemberId(req.MemberBasic.MemberId),
			InventoryIds: foundation.ConvertSlice(selectItems, func(s selectMix) uint64 {
				return uint64(s.PlatformMemberInventorySkin.ID)
			}),
			SkinIds:       foundation.ConvertSlice(targetSkin, func(s general.BlindBoxSkin) uint64 { return uint64(s.ID) }),
			PutAmount:     putinAmount,
			Currency:      req.Req.Currency,
			MemberBalance: datatypes.JSON(foundation.JsonString(general.ToPlatformMemberBalanceSub(newBalance))),
		}

		if err = tx.Model(&newLog).Create(&newLog).Error; err != nil {
			return err
		}
		newSkins := make([]general.PlatformMemberInventorySkin, len(targetSkin))
		for k := range targetSkin {
			newSkins[k].MemberId = general.MemberId(req.MemberBasic.MemberId)
			newSkins[k].SkinId = (targetSkin)[k].ID
			newSkins[k].ExLogId = newLog.ID
		}

		if err = tx.Create(&newSkins).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &platform_proto.IsSuccess{
		Success: platform_proto.BoolEnum_BOOL_TRUE,
	}, nil
}

// unitSkinUpgrade 從請求中推出投入點數以及 選擇皮膚 目標皮膚 價值
func unitSkinUpgrade(_ context.Context, req *platform_proto.LogicFrontSkinUpgradeReq) (
	putinAmount, totalAmount, targetValue decimal.Decimal, selectItems []selectMix, targetSkin []general.BlindBoxSkin, code platform_proto.ErrorCode, err error) {
	if req.Req.Amount == "0" && len(req.Req.SelectItemsUuid) == 0 {
		return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_BLINDBOX_EXCHANGE_SELECT_EMPTY, nil
	}

	// TODO 優化 合併查詢
	targetSkin = []general.BlindBoxSkin{}
	if err := dbutil.DB.
		Model(targetSkin).
		Where("uuid IN(?) ", req.Req.TargetSkinUuid).
		Find(&targetSkin).Error; err != nil {
		return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS, err
	}
	if len(targetSkin) != len(req.Req.TargetSkinUuid) {
		return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_BLIND_BOX_SKIN_NUMBER_NOT_FOUND, err
	}
	if req.Req.Amount != "" {
		putinAmount, err = decimal.NewFromString(req.Req.Amount)
		if err != nil {
			return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS, err
		}
		if putinAmount.IsNegative() {
			return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST, nil
		}
	}

	totalAmount = putinAmount

	selectItems = []selectMix{}
	if len(req.Req.SelectItemsUuid) > 0 {
		if err := dbutil.DB.
			Table(general.PlatformMemberInventorySkin{}.TableName()+" pmis").
			Select("pmis.id,bbs.price,pmis.skin_id"). //取得ID是要加入log
			Where("pmis.member_id = ? AND pmis.uuid IN (?) AND sel.id IS NULL",
				req.MemberBasic.MemberId, req.Req.SelectItemsUuid).
			Joins("JOIN " + general.BlindBoxSkin{}.TableName() + " bbs ON bbs.id=pmis.skin_id").
			Joins("LEFT JOIN " + general.SkinExtractLog{}.TableName() + " sel ON sel.inventory_id=pmis.id and sel.status in (1,2,3,6,7)").
			Find(&selectItems).Error; err != nil {
			return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVERS, err
		}
		// 檢查結果和選擇是否匹配
		if len(selectItems) != len(req.Req.SelectItemsUuid) {
			return decimal.Zero, decimal.Zero, decimal.Zero, nil, nil, platform_proto.ErrorCode_ERRORCODE_BLINDBOX_EXCHANGE_STATUS_ERROR, fmt.Errorf("len(*selectItems) != len(req.Req.SelectItemsUuid) not match req.Req.SelectItemsUuid=%v", req.Req.SelectItemsUuid)
		}

		for _, v := range selectItems {
			totalAmount = totalAmount.Add(v.Price)
		}
	}
	for _, v := range targetSkin {
		targetValue = targetValue.Add(v.Price)
	}
	return putinAmount, totalAmount, targetValue, selectItems, targetSkin, platform_proto.ErrorCode_ERRORCODE_OK, nil
}

// SkinUpgrade implements platform_proto.LogicFrontPlatformServer.
func (Server) SkinUpgrade(ctx context.Context, req *platform_proto.LogicFrontSkinUpgradeReq) (*platform_proto.IsSuccess, error) {
	if len(req.Req.SelectItemsUuid) > 6 || len(req.Req.TargetSkinUuid) != 1 {
		return &platform_proto.IsSuccess{
			Data: &platform_proto.Response{
				ErrorCode: platform_proto.ErrorCode_ERRORCODE_BLINDBOX_EXCHANGE_SELECT_LIMIT,
			},
		}, nil
	}

	putinAmount, totalAmount, targetValue, selectItems, targetSkin, code, err := unitSkinUpgrade(ctx, req)
	if code != platform_proto.ErrorCode_ERRORCODE_OK {
		return &platform_proto.IsSuccess{
			Data: &platform_proto.Response{
				ErrorCode: code,
			},
		}, err
	}
	if err != nil {
		return nil, err
	}
	upgradeSuccess, upgradeRate, upgradeDice := upgradeProbability(totalAmount, targetValue)

	err = dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if len(req.Req.SelectItemsUuid) > 0 {
			deleteRes := tx.
				Where("uuid IN (?) AND member_id = ?", req.Req.SelectItemsUuid, req.MemberBasic.MemberId).
				Delete(&general.PlatformMemberInventorySkin{})
			// TX前面的查詢不包含在tx內 所以這裡必須再檢查
			if deleteRes.Error != nil {
				return deleteRes.Error
			}
			if len(req.Req.SelectItemsUuid) != int(deleteRes.RowsAffected) {
				return fmt.Errorf("len(req.Req.SelectItemsUuid) != int(deleteRes.RowsAffected) not match req.Req.SelectItemsUuid=%v", req.Req.SelectItemsUuid)
			}
		}
		newBalance, err := func() ([]general.PlatformMemberBalance, error) {
			if !putinAmount.IsZero() {
				// TODO 未來優化 合併SQL
				if err := controller.Consumption(tx, []general.MemberId{general.MemberId(req.MemberBasic.MemberId)}, putinAmount.Neg().String()); err != nil {
					return nil, err
				}
				return controller.UpdateBalance(tx, []general.MemberId{general.MemberId(req.MemberBasic.MemberId)}, req.Req.Currency, putinAmount.Neg().String())
			}
			return controller.GetBalance(tx, general.MemberId(req.MemberBasic.MemberId), req.Req.Currency)
		}()
		if err != nil {
			return err
		}
		pushBalanceSync(general.MemberId(req.MemberBasic.MemberId), newBalance)

		newLog := general.SkinUpgradeLog{
			MemberId: general.MemberId(req.MemberBasic.MemberId),
			InventoryIds: foundation.ConvertSlice(selectItems, func(s selectMix) uint64 {
				return uint64(s.PlatformMemberInventorySkin.SkinId)
			}),
			SkinIds:       foundation.ConvertSlice(targetSkin, func(s general.BlindBoxSkin) uint64 { return uint64(s.ID) }),
			PutAmount:     putinAmount,
			Currency:      req.Req.Currency,
			MemberBalance: datatypes.JSON(foundation.JsonString(general.ToPlatformMemberBalanceSub(newBalance))),
			UpgradeResult: upgradeSuccess,
			UpgradeRate:   upgradeRate,
			UpgradeDice:   upgradeDice,
		}

		if err = tx.Model(&newLog).Create(&newLog).Error; err != nil {
			return err
		}
		if upgradeSuccess {
			newSkins := make([]general.PlatformMemberInventorySkin, len(targetSkin))
			for k := range targetSkin {
				newSkins[k].MemberId = general.MemberId(req.MemberBasic.MemberId)
				newSkins[k].SkinId = targetSkin[k].ID
				newSkins[k].ExLogId = newLog.ID
				newSkins[k].Tags = []int64{int64(platform_proto.InventoryTag_INVENTORY_UPGRADE_TAG)}
			}

			if err = tx.Create(&newSkins).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &platform_proto.IsSuccess{
		Success: func() platform_proto.BoolEnum {
			if upgradeSuccess {
				return platform_proto.BoolEnum_BOOL_TRUE
			}
			return platform_proto.BoolEnum_BOOL_FALSE
		}(),
	}, nil
}

func upgradeProbability(putValue, targetValue decimal.Decimal) (success bool, rate, dice int64) {
	return upgradeProbabilityCheck(upgradeProbabilityExport(putValue, targetValue))
}

// upgradeProbabilityCheck prob會被乘以1000後 和rand 1000做比較
func upgradeProbabilityCheck(prob decimal.Decimal) (success bool, rate, dice int64) {
	randNumber := decimal.NewFromInt(rand.Int64N(1000) + 1)
	dRate := prob.Mul(decimal.NewFromInt(1000))
	return dRate.GreaterThanOrEqual(randNumber), dRate.IntPart(), randNumber.IntPart()
}

// upgradeProbabilityExport 計算價價值產生的機率值 最低值0.001
// rand時應*1000
func upgradeProbabilityExport(putValue, targetValue decimal.Decimal) decimal.Decimal {
	if putValue.Equal(decimal.Zero) {
		return decimal.Zero
	}
	r := putValue.Div(targetValue)
	if r.GreaterThanOrEqual(decimal.NewFromFloat(1)) {
		return decimal.NewFromFloat(0.8)
	}
	min := decimal.NewFromFloat(0.001)

	pr := r.Pow(decimal.NewFromFloat(0.8))

	res := decimal.NewFromFloat(0.001).Add(
		decimal.NewFromFloat(0.799).
			Mul(pr)).
		Round(4)

	if res.LessThan(min) {
		return min
	}
	return res

}

func (Server) BoxOpenHistory(ctx context.Context, req *platform_proto.LogicFrontPaginationQuery) (*platform_proto.FrontBoxOpenHistoryResp, error) {
	res := &platform_proto.FrontBoxOpenHistoryResp{
		Items: make([]*platform_proto.FrontBoxOpenHistoryResp_FrontBoxOpenHistory, 0),
	}
	query := dbutil.DB.Model(&general.OpenBoxLog{}).
		Table(general.OpenBoxLog{}.TableName()+" ob").
		Joins("JOIN "+general.BlindBox{}.TableName()+" bb ON bb.id=ob.blind_box_id").
		Joins("JOIN "+general.BlindBoxSkin{}.TableName()+" bbs ON bbs.id=ob.skin_id").
		Select(`
		ob.created_at open_at,
		bb.uuid box_uuid,
		bbs.uuid skin_uuid,
		ob.additional,
		ob.server_seed,
		ob.client_seed,
		ob.prob_group_uuid`).
		Where("ob.member_id = ?", req.MemberBasic.MemberId).
		// 最多查六個月
		Where("ob.created_at > ?", time.Now().Add(-time.Hour*24*30*6))

	if req.Req.EarliestTime != 0 {
		query = query.Where("ob.created_at > ?", time.Unix(req.Req.EarliestTime, 0))
	}

	if req.Req.LatestTime != 0 {
		query = query.Where("ob.created_at < ?", time.Unix(req.Req.LatestTime, 0))
	}

	if err := query.Limit(int(req.Req.PageSize)).Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("ob.id DESC").Find(&res.Items).Error; err != nil {
		return nil, err
	}

	return res, nil
}

// BoxProbHistory implements platform_proto.LogicFrontPlatformServer.
func (Server) BoxProbHistory(_ context.Context, req *platform_proto.LogicFrontBoxProbHistoryReq) (*platform_proto.FrontBoxProbHistoryResp, error) {
	var boxProb general.BoxProbHistoryLog
	if req.Req.GetBoxUuid() != "" {
		query := dbutil.DB.Model(boxProb).Where("box_uuid = ?", req.Req.GetBoxUuid())

		if req.Req.GetVersion() != 0 {
			query = query.Where("version = ?", req.Req.GetVersion())
		}

		if err := query.Order("id DESC").First(&boxProb).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &platform_proto.FrontBoxProbHistoryResp{
					Data: &platform_proto.Response{
						ErrorCode:    platform_proto.ErrorCode_ERRORCODE_ID_NOT_EXIST,
						ErrorMessage: "box uuid does not exist",
					},
				}, nil
			}
			return nil, err
		}
	} else if req.Req.GetUuid() != "" {
		if err := dbutil.DB.Model(boxProb).
			Where("uuid = ?", req.Req.GetUuid()).
			Order("id DESC").
			First(&boxProb).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &platform_proto.FrontBoxProbHistoryResp{
					Data: &platform_proto.Response{
						ErrorCode:    platform_proto.ErrorCode_ERRORCODE_ID_NOT_EXIST,
						ErrorMessage: "uuid does not exist",
					},
				}, nil
			}
			return nil, err
		}
	}

	var boxSkinProb []general.BoxSkinProbHistoryLog
	if err := dbutil.DB.Model(boxSkinProb).
		Where("id = ANY(?)", boxProb.SkinProbIds).
		Order("price").
		Find(&boxSkinProb).Error; err != nil {

		return nil, err
	}

	resp := &platform_proto.FrontBoxProbHistoryResp{}
	resp.Uuid = boxProb.UUID
	resp.BoxUuid = boxProb.BoxUUID
	resp.CreatedAt = boxProb.CreatedAt.Unix()
	resp.FinishedAt = boxProb.FinishedAt.Unix()
	resp.Version = int32(boxProb.Version)
	resp.Uuid = boxProb.UUID
	resp.Prob = make([]*platform_proto.FrontBoxProbHistoryResp_SkinProb, 0)
	if boxProb.FinishedAt.IsZero() {
		resp.FinishedAt = 0
	}

	finalProb := getBoxSkinWeightProb(boxSkinProb)
	for _, b := range boxSkinProb {
		prob := finalProb[b.SkinUUID]
		// 機率呈顯小數點後4位
		resp.Prob = append(resp.Prob, &platform_proto.FrontBoxProbHistoryResp_SkinProb{
			SkinUuid:   b.SkinUUID,
			Name:       b.Name,
			Price:      b.Price.String(),
			ImageUrl:   azureutil.GetImageUrl(b.ImageUrl),
			WeightMin:  prob.WeightMin,
			WeightMax:  prob.WeightMax,
			WearDegree: b.WearDegree,
			Prob:       fmt.Sprintf("%.4f", float64(prob.Final)/10000),
		})
	}

	return resp, nil
}

type weightProb struct {
	SkinUuid  string
	Prob      float64
	Final     int
	WeightMin int32
	WeightMax int32
}

// getBoxSkinWeightProb 根據盲盒歷史機率紀錄，
// 透過權重來計算各皮膚的掉落機率，並修正誤差讓機率總合為100
func getBoxSkinWeightProb(probHistory []general.BoxSkinProbHistoryLog) map[string]weightProb {
	var total int32 = 0
	for _, p := range probHistory {
		total += p.Weight
	}

	var probList []weightProb
	sum := 0
	var start int32 = 1
	var end int32 = 0
	for _, p := range probHistory {
		end += p.Weight
		raw := float64(p.Weight) / float64(total) * 1000000
		rounded := int(math.Round(raw))
		sum += rounded
		probList = append(probList, weightProb{p.SkinUUID, raw, rounded, start, end})
		start += p.Weight
	}

	// 修正誤差讓機率總合為100
	diff := 1000000 - sum
	if diff != 0 {
		sort.Slice(probList, func(i, j int) bool {
			// 誤差餘數大的優先調整
			return math.Abs(probList[i].Prob-float64(probList[i].Final)) > math.Abs(probList[j].Prob-float64(probList[j].Final))
		})

		for i := 0; i < int(math.Abs(float64(diff))); i++ {
			if diff > 0 {
				probList[i].Final += 1
			} else {
				probList[i].Final -= 1
			}
		}
	}

	// 把array轉成map
	result := make(map[string]weightProb, len(probList))
	for _, prob := range probList {
		result[prob.SkinUuid] = prob
	}

	return result
}

func packOpenBoxToSync(
	boxUuid string,
	memberUid string,
	skins []general.BlindBoxSkin,
) {
	pushInfo := &platform_proto.CMD_BOX_NEW_OPEN_RESP{
		Box: make([]*platform_proto.BoxInfo, 0),
	}
	for _, v := range skins {
		pushInfo.Box = append(pushInfo.Box, &platform_proto.BoxInfo{
			BoxUuid:    boxUuid,
			SkinUuid:   v.UUID,
			MemberUuid: memberUid,
			Price:      v.Price.InexactFloat64(),
		})
	}
	if err := synctopic.WsBlindBoxOpenSync.ChanPush(pushInfo); err != nil {
		// 推訊息推不過去而已 不用退出
		foundation.Error("BuyBox", "WsBlindBoxOpenSync.ChanPush", err.Error())
	}
}

// ActivityList implements platform_proto.LogicFrontPlatformServer.
func (Server) ActivityList(ctx context.Context, req *platform_proto.LogicFrontPagination) (*platform_proto.AdminActivityListResp, error) {
	isActive := true
	res, err := activitymanager.ServerIns.ActivityList(ctx, &platform_proto.LogicAdminActivityListReq{
		AdminBasic: &platform_proto.AdminBasic{
			AdminId: int32(defaultvalue.FrontCall.ID),
		},
		Req: &platform_proto.AdminActivityListReq{
			Page:     req.Req.Page,
			PageSize: req.Req.PageSize,
			IsActive: &isActive,
		},
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

// GetUpgradeList implements platform_proto.LogicFrontPlatformServer.
func (Server) GetUpgradeList(ctx context.Context, req *platform_proto.LogicFrontUpgradeListReq) (*platform_proto.AdminMemberUpgradeListResp, error) {
	actionType := req.Req.GetType()
	res, err := membermanger.ServerIns.MemberUpgradeList(ctx, &platform_proto.LogicAdminMemberFundReq{
		AdminBasic: &platform_proto.AdminBasic{
			AdminId: int32(defaultvalue.FrontCall.ID),
		},
		Req: &platform_proto.AdminMemberFundReq{
			StartAt:  req.Req.StartAt,
			EndAt:    req.Req.EndAt,
			MemberId: int64(req.MemberBasic.MemberId),
			Type:     &actionType,
		},
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

func pushBalanceSync(memberId general.MemberId, newBalance []general.PlatformMemberBalance) {
	msg := synctopic.BalanceMessage{
		MemberId: general.MemberId(memberId),
		Balance: &platform_proto.CurrencyWallet{
			CurrencyWallet: map[string]string{},
		},
	}
	for _, v := range newBalance {
		msg.Balance.CurrencyWallet[v.Currency] = v.Balance.String()
	}
	err := synctopic.WsBalanceSync.ChanCachePush(
		context.Background(),
		msg,
		0)
	if err != nil {
		foundation.Error("SellInventorySkin sync balance ", "error:", err)
	}
}
