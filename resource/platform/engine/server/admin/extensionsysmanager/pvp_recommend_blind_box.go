package extensionsysmanager

import (
	"context"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"strings"
)

// PvpRecommendBlindBoxList implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) PvpRecommendBlindBoxList(context.Context, *pb.LogicEmptyReq) (*pb.AdminPvpRecommendBlindBoxListResp, error) {
	resp := &pb.AdminPvpRecommendBlindBoxListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminPvpRecommendBlindBoxListResp_RecommendBlindBox, 0),
	}

	const querySql = `SELECT
prb.id,
prb.min_amount,
prb.max_amount,
prb.win_condition,
prb.participant_mode,
(
	SELECT json_agg(row_to_json(o))
	FROM (
		SELECT 
			bb.id,
			bb.number,
			item.quantity
		FROM data_pvp_recommend_blind_box_item AS item
		LEFT JOIN data_blind_box AS bb ON bb.id = item.blind_box_id
		WHERE item.pvp_recommend_blind_box_id = prb.id
	) o
) blind_box
FROM data_pvp_recommend_blind_box prb
WHERE prb.deleted_at is NULL`

	if err := dbutil.DB.Raw(querySql).
		Order("prb.id").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// PvpRecommendBlindBoxCreate implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) PvpRecommendBlindBoxCreate(_ context.Context, req *pb.LogicAdminPvpRecommendBlindBoxCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "MinAmount", "MaxAmount", "ParticipantMode", "WinCondition")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	empty, err := preValidate(req.Req.BlindBox)
	if empty != nil || err != nil {
		return empty, err
	}

	pvpRecommendBlindBox := general.PvpRecommendBlindBox{
		MinAmount:       int(req.Req.MinAmount),
		MaxAmount:       int(req.Req.MaxAmount),
		WinCond:         req.Req.WinCondition,
		ParticipantMode: req.Req.ParticipantMode,
	}
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&pvpRecommendBlindBox).Error; err != nil {
			return err
		}

		var pvpRecommendBlindBoxItems []general.PvpRecommendBlindBoxItem
		for _, blindBox := range req.Req.BlindBox {
			pvpRecommendBlindBoxItems = append(pvpRecommendBlindBoxItems, general.PvpRecommendBlindBoxItem{
				PvpRecommendBlindBoxId: pvpRecommendBlindBox.ID,
				BlindBoxId:             uint(blindBox.Id),
				Quantity:               uint(blindBox.Quantity),
			})
		}
		if err := tx.CreateInBatches(pvpRecommendBlindBoxItems, 100).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// PvpRecommendBlindBoxChange implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) PvpRecommendBlindBoxChange(_ context.Context, req *pb.LogicAdminPvpRecommendBlindBoxChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "MinAmount", "MaxAmount", "ParticipantMode", "WinCondition", "Id")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	empty, err := preValidate(req.Req.BlindBox)
	if empty != nil || err != nil {
		return empty, err
	}

	pvpRecommendBlindBox := general.PvpRecommendBlindBox{
		MinAmount:       int(req.Req.MinAmount),
		MaxAmount:       int(req.Req.MaxAmount),
		WinCond:         req.Req.WinCondition,
		ParticipantMode: req.Req.ParticipantMode,
	}
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		// 更新PVP推薦盲盒主體
		if err := tx.Where("id = ?", req.Req.Id).Updates(&pvpRecommendBlindBox).Error; err != nil {
			return err
		}

		// 移除全部PVP推薦盲盒與盲盒1對多關係
		if err := tx.Where("pvp_recommend_blind_box_id = ?", req.Req.Id).Delete(&general.PvpRecommendBlindBoxItem{}).Error; err != nil {
			return err
		}

		// 重新建立PVP推薦盲盒與盲盒1對多關係
		var pvpRecommendBlindBoxItems []general.PvpRecommendBlindBoxItem
		for _, blindBox := range req.Req.BlindBox {
			pvpRecommendBlindBoxItems = append(pvpRecommendBlindBoxItems, general.PvpRecommendBlindBoxItem{
				PvpRecommendBlindBoxId: uint(req.Req.Id),
				BlindBoxId:             uint(blindBox.Id),
				Quantity:               uint(blindBox.Quantity),
			})
		}
		if err := tx.CreateInBatches(pvpRecommendBlindBoxItems, 100).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// PvpRecommendBlindBoxDelete implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) PvpRecommendBlindBoxDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("id = ?", req.Req.Id).Delete(&general.PvpRecommendBlindBox{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("PvpRecommendBlindBox id not found")
		}

		result = tx.Where("pvp_recommend_blind_box_id = ?", req.Req.Id).Delete(&general.PvpRecommendBlindBoxItem{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("PvpRecommendBlindBoxItem id not found")
		}

		return nil
	}); err != nil {
		if strings.Contains(err.Error(), "id not found") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
					ErrorMessage: err.Error(),
				},
			}, nil
		}

		return nil, err
	}

	return &pb.Empty{}, nil
}

// preValidate 統一create、update的前處理
func preValidate(blindBoxes []*pb.PvpRecommendBlindBox) (*pb.Empty, error) {
	// 判斷blind box quantity數量>30
	var quantity int32
	for _, blindBox := range blindBoxes {
		quantity += blindBox.Quantity
	}
	if quantity > 30 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_REQUEST,
				ErrorMessage: "blind box total quantity is more than 30",
			},
		}, nil
	}

	// 判斷blind box id 是否重複且存在
	blindBoxIdList := foundation.UniqueBy(blindBoxes, func(item *pb.PvpRecommendBlindBox) int32 {
		return item.Id
	})

	var count int64
	if err := dbutil.DB.Model(&general.BlindBox{}).Where("id IN ?", blindBoxIdList).Count(&count).Error; err != nil {
		return nil, err
	}

	if count != int64(len(blindBoxIdList)) {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("can't found blind box id: %v", blindBoxIdList),
			},
		}, nil
	}

	return nil, nil
}
