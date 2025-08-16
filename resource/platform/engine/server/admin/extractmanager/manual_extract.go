package extractmanager

import (
	"context"
	"engine/server/controller/skin_extract"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/defaultvalue"
	"foundation/general"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"sort"
	"time"
)

var manualExtractCreateType = map[pb.ActionType]struct{}{
	pb.ActionType_ACTION_TYPE_ADD:    {},
	pb.ActionType_ACTION_TYPE_REMOVE: {},
}

// ManualExtractList implements platform_proto.LogicAdminExtractManagementServer.
func (Server) ManualExtractList(_ context.Context, req *pb.LogicAdminManualExtractListReq) (*pb.AdminManualExtractListResp, error) {
	resp := &pb.AdminManualExtractListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminManualExtractListResp_ManualExtract, 0),
	}

	query := dbutil.DB.Table(general.SkinExtractLog{}.TableName()+" lse").
		Select(
			`lse.id,
			lse.applicant,
			lse.status,
			lse.manual_status as type,
			dma.id as member_id,
			dma.account as user_account,
			dma.steam_id,
			bbs.id as skin_id,
			bbs.name as skin_name,
			bbs.price as price,
			EXTRACT(EPOCH FROM lse.created_at)::bigint AS at`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS dma ON dma.id = lse.member_id", general.PlatformMemberAuth{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS bbs ON bbs.id = lse.skin_id", general.BlindBoxSkin{}.TableName())).
		Where("lse.status = ?", pb.ExtractReviewStatus_REVIEW_STATUS_MANUAL_REVIEW)

	if req.Req.GetSearchKeyword() != "" {
		key := "%" + req.Req.GetSearchKeyword() + "%"
		query.Where("dma.account LIKE ? OR dma.steam_id LIKE ? OR dma.steam_id LIKE ?", key, key, key)
	}

	if req.Req.GetStartAt() != 0 && req.Req.GetEndAt() != 0 {
		start := time.Unix(req.Req.GetStartAt(), 0)
		end := time.Unix(req.Req.GetEndAt(), 0)
		if !foundation.IsMoreThanXMonth(start, end, 2) {
			return &pb.AdminManualExtractListResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
					ErrorMessage: fmt.Sprintf("time range error more than two month start: %s ~ end: %s", start, end),
				},
			}, nil
		}
		query.Where("lse.created_at >= ? AND lse.created_at <= ?", start, end)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Order("lse.id DESC").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// SupplyQuotaDetail implements platform_proto.LogicAdminExtractManagementServer.
func (Server) SupplyQuotaDetail(_ context.Context, req *pb.LogicIdReq) (*pb.AdminSupplyQuotaDetailResp, error) {
	resp := &pb.AdminSupplyQuotaDetailResp{
		Sources: make([]*pb.AdminSupplyQuotaDetailResp_ExtractSource, 0),
	}

	var memberSkin skin_extract.MemberInventorySkin
	if err := dbutil.DB.Table(general.BlindBoxSkin{}.TableName()+" bbs").
		Select(`bbs.*`).
		Where("id = ?", req.Req.Id).
		First(&memberSkin).Error; err != nil {
		return nil, err
	}

	skinExtractReq := skin_extract.SkinExtractReq{
		MemberSkin: memberSkin,
	}

	for _, channel := range skin_extract.SkinExtractManager.Channels {
		handler := skin_extract.SkinExtractHandlerMap[channel.Name]
		priceInfo, err := handler.GetSupplyQuotaDetail(&skinExtractReq)
		if err != nil {
			foundation.Error("GetSupplyQuotaDetail err", err)
			continue
		}

		if len(priceInfo) == 0 {
			continue
		}

		balance := handler.GetBalance()
		for _, info := range priceInfo {
			// 代表第三方目前沒有此物品
			if info.Price.IsZero() {
				continue
			}

			resp.Sources = append(resp.Sources, &pb.AdminSupplyQuotaDetailResp_ExtractSource{
				ChannelId:    int32(channel.ID),
				ChannelName:  channel.Name,
				Price:        info.Price.String(),
				DeliveryTime: int32(info.DeliveryTime.IntPart()),
				Balance:      balance,
				ProductId:    info.ProductId,
			})
		}
	}

	// 排序: 價格由小到大，發貨時間由小到大
	sort.Slice(resp.Sources, func(i, j int) bool {
		// 轉換 Price 字串為 decimal
		priceI, errI := decimal.NewFromString(resp.Sources[i].Price)
		priceJ, errJ := decimal.NewFromString(resp.Sources[j].Price)

		// 若轉換失敗，視為 0
		if errI != nil {
			priceI = decimal.Zero
		}
		if errJ != nil {
			priceJ = decimal.Zero
		}

		// 價格小的排前面
		if !priceI.Equal(priceJ) {
			return priceI.LessThan(priceJ)
		}

		// 價格相同，依照 DeliveryTime 小的排前面
		return resp.Sources[i].DeliveryTime < resp.Sources[j].DeliveryTime
	})

	return resp, nil
}

// ManualExtractCreate implements platform_proto.LogicAdminExtractManagementServer.
func (Server) ManualExtractCreate(_ context.Context, req *pb.LogicAdminManualExtractCreateReq) (*pb.Empty, error) {
	resp := &pb.Empty{
		Data: &pb.Response{},
	}

	missing := foundation.CheckMissingFields(req.Req, "Account", "ProductId", "ChannelId", "SkinId", "Price")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	if _, ok := manualExtractCreateType[req.Req.Type]; !ok {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Type don't support: %v, just support 1 or 2", req.Req),
			},
		}, nil
	}

	member := general.PlatformMemberAuth{}
	if err := dbutil.DB.Model(member).
		Where("account = ? OR steam_id = ?", req.Req.Account, req.Req.Account).
		First(&member).Error; err != nil {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("Member not found: %s", req.Req.Account),
			},
		}, nil
	}

	productPrice, _ := decimal.NewFromString(req.Req.Price)
	log := general.SkinExtractLog{
		OrderId:      foundation.GenerateOrderID(),
		MemberId:     general.MemberId(member.ID),
		SkinId:       uint(req.Req.SkinId),
		ChannelId:    uint(req.Req.ChannelId),
		Applicant:    defaultvalue.Root.Account,
		ManualStatus: req.Req.Type,
		ProductId:    req.Req.ProductId,
		ProductPrice: productPrice,
	}

	if err := checkSkinIdInInventory(req.Req.Type, req.Req.SkinId, member.ID, &log, resp); err != nil {
		return resp, nil
	}

	if err := dbutil.DB.Create(&log).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// ManualExtractChange implements platform_proto.LogicAdminExtractManagementServer.
func (Server) ManualExtractChange(_ context.Context, req *pb.LogicAdminManualExtractChangeReq) (*pb.Empty, error) {
	resp := &pb.Empty{
		Data: &pb.Response{},
	}

	missing := foundation.CheckMissingFields(req.Req, "Id", "SkinId", "ProductId", "ChannelId", "Price")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	if _, ok := manualExtractCreateType[req.Req.Type]; !ok {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Type don't support: %v, just support 1 or 2", req.Req),
			},
		}, nil
	}

	extractLog := general.SkinExtractLog{}
	if err := dbutil.DB.
		Model(extractLog).
		Where("id = ?", req.Req.Id).
		First(&extractLog).Error; err != nil {
		return nil, err
	}

	productPrice, _ := decimal.NewFromString(req.Req.Price)
	log := general.SkinExtractLog{
		ChannelId:    uint(req.Req.ChannelId),
		SkinId:       uint(req.Req.GetSkinId()),
		Status:       pb.ExtractReviewStatus_REVIEW_STATUS_PENDING_REVIEW,
		ManualStatus: req.Req.Type,
		Applicant:    defaultvalue.Root.Account, // 人工提取的單，申請人會是後台人員
		ProductId:    req.Req.ProductId,
		ProductPrice: productPrice,
	}

	if err := checkSkinIdInInventory(req.Req.Type, req.Req.GetSkinId(), uint(extractLog.MemberId), &log, resp); err != nil {
		return resp, nil
	}

	if err := dbutil.DB.
		Model(general.SkinExtractLog{}).
		Where("id = ?", req.Req.Id).
		Updates(log).
		Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

func checkSkinIdInInventory(
	action pb.ActionType,
	skinId int32,
	memberID uint,
	log *general.SkinExtractLog,
	resp *pb.Empty,
) error {
	// 正常提出，需要確認用戶庫存內是否有該皮膚，沒有的話無法提出
	if action == pb.ActionType_ACTION_TYPE_ADD {
		inventorySkin := skin_extract.MemberInventorySkin{}
		if err := dbutil.DB.Table(general.PlatformMemberInventorySkin{}.TableName()+" pmis").
			Select("bbs.*, pmis.*, COUNT(sel.id) AS log_count").
			Joins(fmt.Sprintf("LEFT JOIN %s AS bbs ON bbs.id = pmis.skin_id", general.BlindBoxSkin{}.TableName())).
			Joins(fmt.Sprintf("LEFT JOIN %s AS sel ON sel.inventory_id = pmis.id AND sel.status IN (1,2,3,6,7)", general.SkinExtractLog{}.TableName())).
			Where("pmis.skin_id = ? AND pmis.member_id = ? AND sel.id IS NULL", skinId, memberID).
			Group("bbs.id, pmis.id").
			First(&inventorySkin).Error; err != nil {
			resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS
			if errors.Is(err, gorm.ErrRecordNotFound) {
				resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_ID_NOT_EXIST
				resp.Data.ErrorMessage = fmt.Sprintf("inventory don't have this skin_id : %d", skinId)
			}
			return err
		}

		if inventorySkin.LogCount > 0 {
			resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SKIN_EXTRACT_DUPLICATE
			resp.Data.ErrorMessage = fmt.Sprintf("This skin_id: %d is already extract", skinId)
			return errors.New(resp.Data.ErrorMessage)
		}

		log.InventoryId = inventorySkin.PlatformMemberInventorySkin.ID
	}
	return nil
}
