package blind_box

import (
	"context"
	"errors"
	"fmt"
	"foundation"
	"foundation/azureutil"
	"foundation/datautil"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var ServerIns pb.LogicAdminBlindBoxServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminBlindBoxServer
}

type BlindBoxModel struct {
	ID            int32
	Number        int32
	NameCN        string
	NameEN        string
	ImageID       int32
	ImageURL      string
	ProbID        int32
	ProbNumber    int32
	Price         string
	Currency      string
	Tags          datautil.UArray
	Uuid          string
	Skins         string
	HoverImageId  int32
	HoverImageURL string
}

// GetBlindBoxConfig implements platform_proto.LogicAdminBlindBoxServer.
func (Server) GetBlindBoxConfig(context.Context, *pb.LogicEmptyReq) (*pb.GetBlindBoxConfigResp, error) {
	resp := &pb.GetBlindBoxConfigResp{
		ProbGroup:  []*pb.GetBlindBoxConfigResp_ProbGroup{},
		ImageNames: []*pb.GetBlindBoxConfigResp_ImageName{},
	}

	if err := dbutil.DB.Model(&general.BlindBoxProb{}).Select("id", "number").Find(&resp.ProbGroup).Error; err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(&general.BlindBoxImage{}).Select("id", "name").Find(&resp.ImageNames).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// BlindBoxList implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxList(_ context.Context, req *pb.LogicBlindBoxListReq) (*pb.BlindBoxListResp, error) {
	resp := &pb.BlindBoxListResp{
		Data:  &pb.Response{},
		Items: []*pb.BlindBox{},
	}

	query := dbutil.DB.Table(general.BlindBox{}.TableName() + " bb")

	if req.Req.Search != "" {
		keyword := "%" + req.Req.Search + "%"
		query = query.Where("bb.name_cn LIKE ? OR bb.name_en LIKE ?", keyword, keyword)
	}

	if req.Req.ProbId != 0 {
		query = query.Where("bb.prob_id = ?", req.Req.ProbId)
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	var dbResults []BlindBoxModel
	if err := query.
		Select(`bb.id,
			bb.number,
			bb.name_cn,
			bb.name_en,
			bbi.id as image_id,
			bbi.url as image_url,
			bbi2.id as hover_image_id,
			bbi2.url as hover_image_url,
			bbp.id as prob_id,
			bbp.number as prob_number,
			bb.price,
			bb.currency,
			bb.tags,
			bb.uuid,
			(
				SELECT json_agg(bbs.uuid)
				FROM unnest(bbp.skin_prob_ids) AS skin_prob_id
				LEFT JOIN data_blind_box_skin_prob AS bbsp ON bbsp.id = skin_prob_id
				LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = bbsp.skin_id
			) AS skins`).
		Joins(fmt.Sprintf("LEFT JOIN %s AS bbi on bb.image_id = bbi.id", general.BlindBoxImage{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS bbp on bb.prob_id = bbp.id", general.BlindBoxProb{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS bbi2 on bb.hover_image_id = bbi2.id", general.BlindBoxImage{}.TableName())).
		Order("bb.number").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Scan(&dbResults).
		Error; err != nil {
		return nil, err
	}

	for _, item := range dbResults {
		var tagList []pb.BlindBoxTag
		for _, t := range item.Tags {
			tagList = append(tagList, pb.BlindBoxTag(t))
		}

		blindBox := &pb.BlindBox{
			Id:         item.ID,
			Number:     item.Number,
			NameCn:     item.NameCN,
			NameEn:     item.NameEN,
			ImageId:    item.ImageID,
			ImageUrl:   azureutil.GetImageUrl(item.ImageURL),
			ProbId:     item.ProbID,
			ProbNumber: item.ProbNumber,
			Price:      item.Price,
			Currency:   item.Currency,
			Tags:       tagList,
			Uuid:       item.Uuid,
			Skins:      item.Skins,
		}

		if item.HoverImageId != 0 {
			blindBox.HoverImageId = item.HoverImageId
			blindBox.HoverImageUrl = azureutil.GetImageUrl(item.HoverImageURL)
		}

		resp.Items = append(resp.Items, blindBox)
	}

	return resp, nil
}

// BlindBoxCreate implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxCreate(_ context.Context, req *pb.LogicBlindBoxCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Number", "NameCn", "NameEn", "Price")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 確認是否有對應的盲盒icon
	imageIds := []int32{req.Req.ImageId}
	if req.Req.GetHoverImageId() != 0 {
		imageIds = append(imageIds, req.Req.GetHoverImageId())
	}

	if resp, err := checkImageIsExist(imageIds); err != nil {
		return resp, nil
	}

	price, err := decimal.NewFromString(req.Req.Price)
	if err != nil {
		return nil, err
	}

	tags, err := getBlindBoxTag(req.Req.Tags)
	if err != nil {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: err.Error(),
			},
		}, nil
	}

	if err = dbutil.DB.Transaction(func(tx *gorm.DB) error {
		blindBox := general.BlindBox{
			Number:       req.Req.Number,
			NameCN:       req.Req.NameCn,
			NameEN:       req.Req.NameEn,
			ProbId:       uint(req.Req.ProbId),
			ImageId:      uint(req.Req.ImageId),
			HoverImageId: uint(req.Req.GetHoverImageId()),
			Price:        price,
			Currency:     general.CurrencyBullet,
			Tags:         tags,
		}

		if err = tx.Create(&blindBox).Error; err != nil {
			return err
		}

		// 抓出並存取盲盒歷史皮膚權重紀錄
		boxSkinProbHistoryData, err := getBoxProbHistoryData(tx, uint(req.Req.ProbId))
		if err != nil {
			return err
		}
		if err := tx.CreateInBatches(&boxSkinProbHistoryData, 100).Error; err != nil {
			return err
		}

		// 增加盲盒歷史機率
		boxProbHistory := general.BoxProbHistoryLog{
			BoxUUID: blindBox.UUID,
			SkinProbIds: foundation.ConvertSlice(boxSkinProbHistoryData, func(d general.BoxSkinProbHistoryLog) uint64 {
				return uint64(d.ID)
			}),
		}
		if err := tx.Create(&boxProbHistory).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		if strings.Contains(err.Error(), "foreign key") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_FOREIGN_KEY_NOT_FOUND,
					ErrorMessage: "can't found image_id or prob_id foreign key",
				},
			}, nil
		} else if strings.Contains(err.Error(), "duplicate") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_DUPLICATE_KEY,
					ErrorMessage: "duplicate blind box number key",
				},
			}, nil
		}
		return nil, err
	}

	return &pb.Empty{}, nil
}

// BlindBoxChange implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxChange(_ context.Context, req *pb.LogicBlindBoxChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Id", "Number", "NameCn", "NameEn", "Price")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 確認是否有對應的盲盒icon
	imageIds := []int32{req.Req.ImageId}
	if req.Req.GetHoverImageId() != 0 {
		imageIds = append(imageIds, req.Req.GetHoverImageId())
	}
	if resp, err := checkImageIsExist(imageIds); err != nil {
		return resp, nil
	}

	price, err := decimal.NewFromString(req.Req.Price)
	if err != nil {
		return nil, err
	}

	tags, err := getBlindBoxTag(req.Req.Tags)
	if err != nil {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: err.Error(),
			},
		}, nil
	}

	uarrayTags := datautil.UArray(tags)
	expr := uarrayTags.GormValue(context.Background(), nil)

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		var blindBox general.BlindBox
		if err := tx.Model(blindBox).
			Where("id = ?", req.Req.Id).
			First(&blindBox).Error; err != nil {
			return err
		}

		if err := tx.Model(blindBox).
			Updates(map[string]interface{}{
				"number":         req.Req.Number,
				"name_cn":        req.Req.NameCn,
				"name_en":        req.Req.NameEn,
				"prob_id":        uint(req.Req.ProbId),
				"image_id":       uint(req.Req.ImageId),
				"hover_image_id": uint(req.Req.GetHoverImageId()), // 即使是 0，也會更新
				"price":          price,
				"currency":       general.CurrencyBullet,
				"tags":           expr,
			}).Error; err != nil {
			return err
		}

		// 如果這次更新的機率群組跟之前一樣就不盲盒的歷史機率紀錄
		if uint(req.Req.ProbId) != blindBox.ProbId {
			if err := createBoxProbHistory(tx, blindBox.UUID, uint(req.Req.ProbId)); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// BlindBoxNumberConfig implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxNumberConfig(context.Context, *pb.LogicEmptyReq) (*pb.AdminBlindBoxNumberConfigResp, error) {
	resp := &pb.AdminBlindBoxNumberConfigResp{
		BlindBoxes: make([]*pb.AdminBlindBoxNumberConfigResp_BlindBox, 0),
	}

	if err := dbutil.DB.Model(general.BlindBox{}).Select("id, number").Find(&resp.BlindBoxes).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// getBlindBoxTag 轉換Tag成uint64
func getBlindBoxTag(blindBoxTags []pb.BlindBoxTag) ([]uint64, error) {
	tags := make([]uint64, len(blindBoxTags))
	for i, tag := range blindBoxTags {
		if tag == pb.BlindBoxTag_BLIND_BOX_TAG_ZERO {
			continue
		}

		if _, exists := pb.BlindBoxTag_name[int32(tag)]; !exists {
			return nil, errors.New("invalid blind box tag")
		}
		tags[i] = uint64(tag)
	}
	return tags, nil
}

// getBoxProbHistoryData 取得該機率ID對應的皮膚與權重
func getBoxProbHistoryData(db *gorm.DB, probId uint) ([]general.BoxSkinProbHistoryLog, error) {
	var data []general.BoxSkinProbHistoryLog
	searchSQL :=
		`SELECT 
    		bbs.uuid AS skin_uuid,
			bbs.name,
			bbi.url AS image_url,
			bbs.price,
			bbsp.weight,
			bbs.wear_degree
		FROM data_blind_box_prob bbp, unnest(bbp.skin_prob_ids) AS skin_prob_id
		JOIN data_blind_box_skin_prob AS bbsp ON bbsp.id = skin_prob_id
		LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = bbsp.skin_id
		LEFT JOIN data_blind_box_image AS bbi ON bbi.id = bbs.image_id
		WHERE bbp.id = ?
		  AND bbsp.deleted_at IS NULL`

	if err := db.Raw(searchSQL, probId).Find(&data).Error; err != nil {
		return nil, err
	}

	return data, nil
}

// checkImageIsExist 確認是否有對應的盲盒icon
func checkImageIsExist(imageIds []int32) (*pb.Empty, error) {
	uniqueImageIds := foundation.UniqueBy(imageIds, func(id int32) int32 {
		return id
	})

	var count int64
	if err := dbutil.DB.Model(general.BlindBoxImage{}).
		Where("id IN ?", uniqueImageIds).
		Count(&count).Error; err != nil {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_INTERNAL_SERVERS,
				ErrorMessage: err.Error(),
			},
		}, err
	}

	if count != int64(len(uniqueImageIds)) {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("image not exist: image_id: %d", uniqueImageIds),
			},
		}, errors.New("image not exist")
	}
	return &pb.Empty{}, nil
}

// createBoxProbHistory 根據boxUuid、probId來更新對應盲盒的歷史機率紀錄
func createBoxProbHistory(tx *gorm.DB, boxUuid string, probId uint) error {
	var lastBoxProbHistory general.BoxProbHistoryLog
	if err := tx.Model(&lastBoxProbHistory).
		Where("box_uuid = ?", boxUuid).
		Order("id DESC").
		First(&lastBoxProbHistory).Error; err != nil {
		return err
	}
	if err := tx.Model(&lastBoxProbHistory).Update("finished_at", time.Now()).Error; err != nil {
		return err
	}

	// 抓出並存取盲盒歷史皮膚權重紀錄
	boxSkinProbHistoryData, err := getBoxProbHistoryData(tx, probId)
	if err != nil {
		return err
	}
	if err := tx.CreateInBatches(&boxSkinProbHistoryData, 100).Error; err != nil {
		return err
	}

	// 創建新的盲盒歷史機率紀錄
	boxProbHistory := general.BoxProbHistoryLog{
		BoxUUID: boxUuid,
		Version: lastBoxProbHistory.Version + 1,
		SkinProbIds: foundation.ConvertSlice(boxSkinProbHistoryData, func(d general.BoxSkinProbHistoryLog) uint64 {
			return uint64(d.ID)
		}),
	}
	if err := tx.Create(&boxProbHistory).Error; err != nil {
		return err
	}
	return nil
}
