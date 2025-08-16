package blind_box

import (
	"context"
	"errors"
	"fmt"
	"foundation"
	"foundation/azureutil"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// GetBlindBoxSkinConfig implements platform_proto.LogicAdminBlindBoxServer.
func (Server) GetBlindBoxSkinConfig(_ context.Context, _ *pb.LogicEmptyReq) (*pb.GetBlindBoxSkinConfigResp, error) {
	resp := &pb.GetBlindBoxSkinConfigResp{
		ImageNames: []*pb.GetBlindBoxSkinConfigResp_ImageName{},
	}

	if err := dbutil.DB.Model(&general.BlindBoxImage{}).Select("id", "name").Find(&resp.ImageNames).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// BlindBoxSkinList implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxSkinList(_ context.Context, req *pb.LogicBlindBoxSkinListReq) (*pb.BlindBoxSkinListResp, error) {
	resp := &pb.BlindBoxSkinListResp{
		Data:  &pb.Response{},
		Items: []*pb.BlindBoxSkinListResp_BlindBoxSkin{},
	}

	query := dbutil.DB.Table(general.BlindBoxSkin{}.TableName() + " bbs").
		Select(`
			bbs.*,
			bbi.id as image_id,
			bbi.name as image_name,
			bbi.url as image_url
		`).
		Joins(fmt.Sprintf("LEFT JOIN %s as bbi ON bbi.id = bbs.image_id", general.BlindBoxImage{}.TableName()))

	if req.Req.Search != "" {
		keyword := "%" + req.Req.Search + "%"
		if number, err := strconv.Atoi(req.Req.Search); err == nil {
			query = query.Where("name LIKE ? OR number = ?", keyword, number)
		} else {
			query = query.Where("name LIKE ?", keyword)
		}
	}

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Order("bbs.number").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	for _, item := range resp.Items {
		item.ImageUrl = azureutil.GetImageUrl(item.ImageUrl)
	}

	return resp, nil
}

// BlindBoxSkinCreate implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxSkinCreate(_ context.Context, req *pb.LogicBlindBoxSkinCreateReq) (*pb.Empty, error) {
	imageIds := foundation.UniqueBy(req.Req.Items, func(item *pb.BlindBoxSkinCreateReq_BlindBoxSkin) int32 {
		return item.ImageId
	})

	missingIds, err := checkBlindBoxImageExist(imageIds)
	if err != nil {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("image id: %d not exist", missingIds),
			},
		}, nil
	}

	blindBoxSkinSave := make(map[int32]map[pb.BlindBoxSkinWearDegree]struct{})
	var blindBoxSkins []general.BlindBoxSkin
	for _, item := range req.Req.Items {
		missing := foundation.CheckMissingFields(item, "Number", "ImageId", "Name", "DescCn", "ProductName",
			"Price", "GroupId", "Quality", "WearDegree")
		if len(missing) > 0 {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
				},
			}, nil
		}

		price, err := decimal.NewFromString(item.Price)
		if err != nil {
			return nil, err
		}

		err = checkDuplicateSkin(dbutil.DB, 0, item.GroupId, item.WearDegree, blindBoxSkinSave)
		if err != nil {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BLIND_BOX_SKIN_DUPLICATE,
					ErrorMessage: err.Error(),
				},
			}, nil
		}

		blindBoxSkins = append(blindBoxSkins, general.BlindBoxSkin{
			Number:      item.Number,
			ImageId:     uint(item.ImageId),
			Name:        item.Name,
			Quality:     item.Quality,
			DescCN:      item.DescCn,
			ProductName: item.ProductName,
			Price:       price,
			Currency:    general.CurrencyBullet,
			WearDegree:  item.WearDegree,
			GroupId:     int(item.GroupId),
		})
	}

	if err := dbutil.DB.CreateInBatches(&blindBoxSkins, 100).Error; err != nil {
		if strings.Contains(err.Error(), "uni_data_blind_box_skin_number") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BLIND_BOX_SKIN_DUPLICATE_NUMBER,
					ErrorMessage: "Duplicate skin number",
				},
			}, nil
		}

		return nil, err
	}

	return &pb.Empty{}, nil
}

// BlindBoxSkinChange implements platform_proto.LogicAdminBlindBoxServer.
func (Server) BlindBoxSkinChange(_ context.Context, req *pb.LogicBlindBoxSkinChangeReq) (*pb.Empty, error) {
	imageIds := foundation.UniqueBy(req.Req.Items, func(item *pb.BlindBoxSkinChangeReq_BlindBoxSkin) int32 {
		return item.ImageId
	})

	missingIds, err := checkBlindBoxImageExist(imageIds)
	if err != nil {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("image id: %d not exist", missingIds),
			},
		}, nil
	}

	blindBoxSkinSave := make(map[int32]map[pb.BlindBoxSkinWearDegree]struct{})
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range req.Req.Items {
			missing := foundation.CheckMissingFields(item, "Id", "Number", "ImageId", "Name", "DescCn", "ProductName",
				"Price", "GroupId", "Quality", "WearDegree")
			if len(missing) > 0 {
				return fmt.Errorf("missing field value: %v", missing)
			}

			price, err := decimal.NewFromString(item.Price)
			if err != nil {
				return err
			}

			err = checkDuplicateSkin(tx, uint(item.Id), item.GroupId, item.WearDegree, blindBoxSkinSave)
			if err != nil {
				return err
			}

			var oldBlindBoxSkin general.BlindBoxSkin
			if err := tx.Model(oldBlindBoxSkin).Where("id = ?", item.Id).First(&oldBlindBoxSkin).Error; err != nil {
				return err
			}

			blindBoxSkin := general.BlindBoxSkin{
				Number:      item.Number,
				ImageId:     uint(item.ImageId),
				Name:        item.Name,
				Quality:     item.Quality,
				DescCN:      item.DescCn,
				ProductName: item.ProductName,
				Price:       price,
				Currency:    general.CurrencyBullet,
				WearDegree:  item.WearDegree,
				GroupId:     int(item.GroupId),
			}
			if err := tx.Model(oldBlindBoxSkin).Updates(&blindBoxSkin).Error; err != nil {
				if strings.Contains(err.Error(), "fk_data_blind_box_skin_image") {
					return errors.New("blind box image not found")
				}
				return err
			}

			// 有更改皮膚價格的話，就會增加對應的盲盒歷史機率
			if oldBlindBoxSkin.Price.Equal(price) {
				continue
			}

			// 確認該皮膚是否有被包在機率群組內
			var probIds []uint
			if err := tx.Table(general.BlindBoxSkinProb{}.TableName()+" bbsp").
				Select("bbp.id").
				Joins(fmt.Sprintf("JOIN %s AS bbp ON bbsp.id = ANY(bbp.skin_prob_ids)", general.BlindBoxProb{}.TableName())).
				Where("bbsp.skin_id = ?", item.Id).
				Find(&probIds).Error; err != nil {
				return err
			}

			// 有對應的機率群組的話，就會根據機率ID創建新的歷史機率紀錄
			for _, probId := range probIds {
				if err := createBoxProbHistories(tx, probId); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		if strings.Contains(err.Error(), "missing field value") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: err.Error(),
				},
			}, nil
		} else if strings.Contains(err.Error(), "blind box image not found") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_FOREIGN_KEY_NOT_FOUND,
					ErrorMessage: err.Error(),
				},
			}, nil
		} else if strings.Contains(err.Error(), "duplicate skin") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_BLIND_BOX_SKIN_DUPLICATE,
					ErrorMessage: err.Error(),
				},
			}, nil
		}
		return nil, err
	}

	return &pb.Empty{}, nil
}

// checkBlindBoxImageExist 確認盲盒圖片是否存在
func checkBlindBoxImageExist(imageIds []int32) ([]int32, error) {
	var existingImageIds []int32
	if err := dbutil.DB.Model(general.BlindBoxImage{}).
		Select("id").
		Where("id IN ?", imageIds).
		Find(&existingImageIds).Error; err != nil {
		return nil, err
	}

	// 建立一個 map 來加速查找
	existMap := make(map[int32]struct{}, len(existingImageIds))
	for _, id := range existingImageIds {
		existMap[id] = struct{}{}
	}

	// 找出缺失的 ID
	var missingIds []int32
	for _, id := range imageIds {
		if _, ok := existMap[id]; !ok {
			missingIds = append(missingIds, id)
		}
	}

	if len(missingIds) > 0 {
		return missingIds, errors.New("have not exist image id")
	}

	return nil, nil
}

// checkDuplicateSkin 確認是否有重複的皮膚(同一個群組內不能有相同的磨損程度)
func checkDuplicateSkin(
	db *gorm.DB,
	skinId uint,
	groupId int32,
	wearDegree pb.BlindBoxSkinWearDegree,
	blindBoxSkinSave map[int32]map[pb.BlindBoxSkinWearDegree]struct{},
) error {
	// 檢查當前輸入中是否有重複的皮膚
	if skin, ok := blindBoxSkinSave[groupId]; ok {
		if _, exists := skin[wearDegree]; exists {
			return fmt.Errorf("duplicate skin group_id: %d with same wear degree %d",
				groupId, wearDegree.Number())
		}
	} else {
		blindBoxSkinSave[groupId] = make(map[pb.BlindBoxSkinWearDegree]struct{})
	}
	blindBoxSkinSave[groupId][wearDegree] = struct{}{}

	// 確認DB中是否已經有一樣的皮膚
	var count int64
	query := db.Model(general.BlindBoxSkin{}).
		Where("group_id = ? AND wear_degree = ?", groupId, wearDegree)

	if skinId != 0 {
		query.Where("id != ?", skinId)
	}

	if err := query.Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("duplicate skin group_id: %d with same wear degree %d",
			groupId, wearDegree.Number())
	}

	return nil
}
