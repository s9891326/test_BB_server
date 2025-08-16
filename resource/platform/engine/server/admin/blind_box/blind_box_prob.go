package blind_box

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	"gorm.io/gorm"
	pb "proto/platform/go"
	"strconv"
	"strings"
)

type BlindBoxProbRaw struct {
	ID             uint
	Number         int32
	Description    string
	Skins          json.RawMessage
	BlindBoxNumber string
}

// GetBlindBoxProbConfig implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) GetBlindBoxProbConfig(context.Context, *pb.LogicEmptyReq) (*pb.GetBlindBoxProbConfigResp, error) {
	resp := &pb.GetBlindBoxProbConfigResp{
		Skins: []*pb.GetBlindBoxProbConfigResp_Skin{},
	}

	if err := dbutil.DB.Model(&general.BlindBoxSkin{}).
		Select("id", "number", "name").
		Find(&resp.Skins).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// BlindBoxProbList implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxProbList(_ context.Context, req *pb.LogicBlindBoxProbListReq) (*pb.BlindBoxProbListResp, error) {
	resp := &pb.BlindBoxProbListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.BlindBoxProbListResp_BlindBoxProb, 0),
	}

	var blindBoxProb []*BlindBoxProbRaw
	countQuery := dbutil.DB.Model(general.BlindBoxProb{})
	query := dbutil.DB.Table(general.BlindBoxProb{}.TableName() + " bbp").
		Select(`
			bbp.id,
			bbp.number,
			bbp.description,
			(
				SELECT json_agg(row_to_json(w))
				FROM (
					SELECT 
						bbsp.id,
						bbs.id AS skin_id,
						bbs.number AS skin_number,
						bbsp.weight,
						bbs.name AS skin_name
					FROM unnest(bbp.skin_prob_ids) AS skin_prob_id
					LEFT JOIN data_blind_box_skin_prob AS bbsp ON bbsp.id = skin_prob_id
					LEFT JOIN data_blind_box_skin AS bbs ON bbs.id = bbsp.skin_id
				) w
			) AS skins,
			(
				SELECT string_agg(COALESCE(bb.number::text, ''), ',')
				FROM data_blind_box AS bb
				WHERE bb.prob_id = bbp.id
			) AS blind_box_number
		`)

	if req.Req.Search != "" {
		keyword := "%" + req.Req.Search + "%"
		if number, err := strconv.Atoi(req.Req.Search); err == nil {
			query = query.Where("description LIKE ? OR number = ?", keyword, number)
			countQuery = countQuery.Where("description LIKE ? OR number = ?", keyword, number)
		} else {
			query = query.Where("description LIKE ?", keyword)
			countQuery = countQuery.Where("description LIKE ?", keyword)
		}
	}

	if err := countQuery.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Order("bbp.number").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Scan(&blindBoxProb).Error; err != nil {
		return nil, err
	}

	for _, raw := range blindBoxProb {
		var skins []*pb.BlindBoxProbListResp_BlindBoxSkinProb
		if err := json.Unmarshal(raw.Skins, &skins); err != nil {
			return nil, fmt.Errorf("failed to unmarshal skins: %w", err)
		}

		resp.Items = append(resp.Items, &pb.BlindBoxProbListResp_BlindBoxProb{
			Id:              int32(raw.ID),
			Number:          raw.Number,
			Description:     raw.Description,
			SkinProbs:       skins,
			TotalSkinAmount: int32(len(skins)),
			BlindBoxNumber:  raw.BlindBoxNumber,
		})
	}

	return resp, nil
}

// BlindBoxProbCreate implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxProbCreate(_ context.Context, req *pb.LogicBlindBoxProbCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Number", "Description")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 確認皮膚是否都存在
	skinIdList := foundation.UniqueBy(req.Req.Items, func(item *pb.BlindBoxProbCreateReq_BlindBoxSkinProb) int32 {
		return item.SkinId
	})
	empty, err := validateSkinIdsExist(skinIdList)
	if empty != nil || err != nil {
		return empty, err
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		var blindBoxSkinProbs []general.BlindBoxSkinProb
		for _, item := range req.Req.Items {
			blindBoxSkinProbs = append(blindBoxSkinProbs, general.BlindBoxSkinProb{
				SkinId: item.SkinId,
				Weight: item.Weight,
			})
		}
		if err := tx.CreateInBatches(&blindBoxSkinProbs, 100).Error; err != nil {
			return err
		}

		blindBoxProb := general.BlindBoxProb{
			Number:      req.Req.Number,
			Description: req.Req.Description,
			SkinProbIds: foundation.ConvertSlice(blindBoxSkinProbs, func(p general.BlindBoxSkinProb) uint64 {
				return uint64(p.ID)
			}),
		}

		if err := tx.Create(&blindBoxProb).Error; err != nil {
			return err
		}

		return nil
	}); err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_DUPLICATE_KEY,
					ErrorMessage: "duplicate blind box prob number key",
				},
			}, nil
		}
		return nil, err
	}

	return &pb.Empty{}, nil
}

// BlindBoxProbChange implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxProbChange(_ context.Context, req *pb.LogicBlindBoxProbChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Id", "Number", "Description")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 確認皮膚是否都存在
	skinIdList := foundation.UniqueBy(req.Req.Items, func(item *pb.BlindBoxProbChangeReq_BlindBoxSkinProb) int32 {
		return item.SkinId
	})

	empty, err := validateSkinIdsExist(skinIdList)
	if empty != nil || err != nil {
		return empty, err
	}

	var blindBoxProb general.BlindBoxProb
	if err := dbutil.DB.Model(blindBoxProb).Where("id = ?", req.Req.Id).First(&blindBoxProb).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
					ErrorMessage: "prob id not found",
				},
			}, nil
		}
		return nil, err
	}

	if err := dbutil.DB.Transaction(func(tx *gorm.DB) error {
		// 移除原先皮膚的掉落機率
		if err := tx.Where("id = ANY(?)", blindBoxProb.SkinProbIds).
			Delete(&general.BlindBoxSkinProb{}).Error; err != nil {
			return err
		}

		// 重新新增皮膚的掉落機率
		var blindBoxSkinProbs []general.BlindBoxSkinProb
		for _, item := range req.Req.Items {
			blindBoxSkinProb := general.BlindBoxSkinProb{
				SkinId: item.SkinId,
				Weight: item.Weight,
			}
			blindBoxSkinProbs = append(blindBoxSkinProbs, blindBoxSkinProb)
		}
		if err := tx.CreateInBatches(&blindBoxSkinProbs, 100).Error; err != nil {
			return err
		}

		// 更新盲盒機率群組
		newBlindBoxProb := &general.BlindBoxProb{
			Number:      req.Req.Number,
			Description: req.Req.Description,
			SkinProbIds: foundation.ConvertSlice(blindBoxSkinProbs, func(p general.BlindBoxSkinProb) uint64 {
				return uint64(p.ID)
			}),
		}
		if err := tx.Model(blindBoxProb).Updates(&newBlindBoxProb).Error; err != nil {
			return err
		}

		if err := createBoxProbHistories(tx, uint(req.Req.Id)); err != nil {
			return err
		}

		return nil
	}); err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_DUPLICATE_KEY,
					ErrorMessage: "duplicate blind box prob number key",
				},
			}, nil
		}
		return nil, err
	}

	return &pb.Empty{}, nil
}

// BlindBoxProbDelete implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxProbDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	var blindBox []int32
	if err := dbutil.DB.Model(general.BlindBox{}).
		Select("number").
		Where("prob_id = ?", req.Req.Id).
		Find(&blindBox).Error; err != nil {
		return nil, err
	}

	if len(blindBox) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BLIND_BOX_PROP_DELETE_FORBIDDEN,
				ErrorMessage: fmt.Sprintf("can't delete blind_box_prob because it's still referenced by blind_box. blind_box_number: %v", blindBox),
			},
		}, nil
	}

	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.BlindBoxProb{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "blind box prob not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}

func validateSkinIdsExist(skinIdList []int32) (*pb.Empty, error) {
	var count int64
	if err := dbutil.DB.Model(&general.BlindBoxSkin{}).Where("id IN ?", skinIdList).Count(&count).Error; err != nil {
		return nil, err
	}

	if count != int64(len(skinIdList)) {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: fmt.Sprintf("can't found skin_id: %v", skinIdList),
			},
		}, nil
	}
	return nil, nil
}

// createBoxProbHistories 根據probId來更新對應盲盒的歷史機率紀錄
func createBoxProbHistories(tx *gorm.DB, probId uint) error {
	// 確認是否有對應的盲盒在使用該機率，有的話要增加對應的盲盒歷史機率紀錄
	var uuids []string
	if err := dbutil.DB.Model(general.BlindBox{}).
		Select(`uuid`).
		Where("prob_id = ?", probId).
		Find(&uuids).Error; err != nil {
		return err
	}

	for _, uuid := range uuids {
		// 更新盲盒歷史機率紀錄
		if err := createBoxProbHistory(tx, uuid, probId); err != nil {
			return err
		}
	}
	return nil
}
