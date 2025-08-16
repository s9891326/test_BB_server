package sitemanager

import (
	"context"
	"engine/server/admin"
	"errors"
	"fmt"
	"foundation"
	"foundation/azureutil"
	"foundation/dbutil"
	"foundation/general"
	"gorm.io/gorm"
	pb "proto/platform/go"
)

type HomeCustomRaw struct {
	Id             uint
	Type           pb.HomeCustomType
	Description    string
	Name           string
	Relation       string
	Sort           uint
	BlindBoxNumber string
}

// HomeCustomList implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeCustomList(_ context.Context, req *pb.LogicAdminHomeCustomListReq) (*pb.AdminHomeCustomListResp, error) {
	resp := &pb.AdminHomeCustomListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminHomeCustomListResp_HomeCustom, 0),
	}

	var homeCustomRaw []HomeCustomRaw
	query := dbutil.DB.Table(general.HomeCustom{}.TableName() + " dhc").
		Select(`
			dhc.id,
			dhc.type,
			dhc.name,
			dhc.relation,
			dhc.description,
			dhc.sort,
			(
				SELECT string_agg(COALESCE(bb.number::text, ''), ',')
				FROM unnest(dhc.blind_box_ids) as blind_box_ids
				LEFT JOIN data_blind_box AS bb ON bb.id = blind_box_ids
			) AS blind_box_number
		`).Where("dhc.deleted_at IS NULL")

	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := query.
		Order("dhc.sort").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&homeCustomRaw).Error; err != nil {
		return nil, err
	}

	// category: 說明、名稱、關聯:對應的盲盒ID(盲盒1,盲盒2)
	// pvp: 說明
	// banner: 說明、關聯:關聯鏈接
	for _, raw := range homeCustomRaw {
		homeCustom := pb.AdminHomeCustomListResp_HomeCustom{
			Id:          int32(raw.Id),
			Type:        raw.Type,
			Description: raw.Description,
			Sort:        int32(raw.Sort),
		}
		switch raw.Type {
		case pb.HomeCustomType_HOME_CUSTOM_TYPE_CATEGORY:
			homeCustom.Name = raw.Name
			homeCustom.Relation = raw.BlindBoxNumber
		case pb.HomeCustomType_HOME_CUSTOM_TYPE_PVP:
		case pb.HomeCustomType_HOME_CUSTOM_TYPE_BANNER:
			homeCustom.Relation = raw.Relation
		default:
			return nil, errors.New("unknown home custom type")
		}
		resp.Items = append(resp.Items, &homeCustom)
	}

	return resp, nil
}

// HomeCustomDetail implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeCustomDetail(_ context.Context, req *pb.LogicIdReq) (*pb.AdminHomeCustomDetailResp, error) {
	resp := &pb.AdminHomeCustomDetailResp{}

	var homeCustom general.HomeCustom
	if err := dbutil.DB.Where("id = ?", req.Req.Id).First(&homeCustom).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &pb.AdminHomeCustomDetailResp{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
					ErrorMessage: fmt.Sprintf("home custom not exist: %v", req.Req),
				},
			}, nil
		}
		return nil, err
	}

	resp.Id = int32(homeCustom.ID)
	resp.Type = homeCustom.Type
	resp.Description = homeCustom.Description

	switch homeCustom.Type {
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_CATEGORY:
		resp.Name = &homeCustom.Name
		const querySql = `
			SELECT json_agg(row_to_json(b))
			FROM (
				SELECT bb.id, bb.number, bb.uuid, bb.price
				FROM data_home_custom AS dhc
				LEFT JOIN data_blind_box AS bb ON bb.id = ANY(dhc.blind_box_ids)
				WHERE dhc.id = %d
			) AS b`

		if err := dbutil.DB.Raw(fmt.Sprintf(querySql, req.Req.Id)).Scan(&resp.BlindBox).Error; err != nil {
			return nil, err
		}
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_PVP:
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_BANNER:
		bannerUrl := azureutil.GetImageUrl(homeCustom.Url)
		resp.Relation = &homeCustom.Relation
		resp.BannerUrl = &bannerUrl
	default:
		return nil, errors.New("unknown home custom type")
	}

	return resp, nil
}

// HomeCustomCreate implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeCustomCreate(_ context.Context, req *pb.LogicAdminHomeCustomCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Type", "Description")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	maxSort := getMaxHomeCustomSort()
	if maxSort == -1 {
		return nil, errors.New("get max sort error")
	}

	// category: 需要說明、名稱、對應的盲盒ID(一個category對應多個盲盒ID)
	// pvp: 只存說明
	// banner: 需要說明、上傳圖片、關聯鏈接
	var homeCustom general.HomeCustom
	switch req.Req.Type {
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_CATEGORY:
		if req.Req.GetName() == "" {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing name value: %v", req.Req),
				},
			}, nil
		}

		homeCustom = general.HomeCustom{
			Type:        req.Req.Type,
			Description: req.Req.Description,
			Name:        req.Req.GetName(),
			Sort:        uint(maxSort + 1),
			BlindBoxIds: foundation.ConvertSlice(req.Req.BlindBox, func(b *pb.AdminHomeCustomCreateReq_BlindBox) uint64 {
				return uint64(b.Id)
			}),
		}
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_PVP:
		homeCustom = general.HomeCustom{
			Type:        req.Req.Type,
			Description: req.Req.Description,
			Sort:        uint(maxSort + 1),
		}
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_BANNER:
		if req.Req.GetRelation() == "" || len(req.Req.Image) == 0 {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing relation or image value: %v", req.Req),
				},
			}, nil
		}

		filePath, err := azureutil.UploadFile(req.Req.Image)
		if err != nil {
			if err := azureutil.DeleteFile(filePath); err != nil {
				return nil, err
			}
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_IMAGE_PARSE_FAILED,
					ErrorMessage: err.Error(),
				},
			}, nil
		}

		homeCustom = general.HomeCustom{
			Type:        req.Req.Type,
			Description: req.Req.Description,
			Url:         filePath,
			Relation:    req.Req.GetRelation(),
			Sort:        uint(maxSort + 1),
		}
	default:
		return nil, errors.New("unknown home custom type")
	}

	if err := dbutil.DB.Create(&homeCustom).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// HomeCustomChange implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeCustomChange(_ context.Context, req *pb.LogicAdminHomeCustomChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Type", "Description", "Id")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// category: 需要說明、名稱、對應的盲盒ID(一個category對應多個盲盒ID)
	// pvp: 只存說明
	// banner: 需要說明、上傳圖片、關聯鏈接
	var homeCustom general.HomeCustom
	switch req.Req.Type {
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_CATEGORY:
		if req.Req.GetName() == "" {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing name value: %v", req.Req),
				},
			}, nil
		}

		homeCustom = general.HomeCustom{
			Type:        req.Req.Type,
			Description: req.Req.Description,
			Name:        req.Req.GetName(),
			BlindBoxIds: foundation.ConvertSlice(req.Req.BlindBox, func(b *pb.AdminHomeCustomChangeReq_BlindBox) uint64 {
				return uint64(b.Id)
			}),
		}
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_PVP:
		homeCustom = general.HomeCustom{
			Type:        req.Req.Type,
			Description: req.Req.Description,
		}
	case pb.HomeCustomType_HOME_CUSTOM_TYPE_BANNER:
		if req.Req.GetRelation() == "" || len(req.Req.Image) == 0 {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing relation or image value: %v", req.Req),
				},
			}, nil
		}

		homeCustom = general.HomeCustom{
			Type:        req.Req.Type,
			Description: req.Req.Description,
			Relation:    req.Req.GetRelation(),
		}

		if req.Req.GetIsImageUpdated() {
			filePath, err := azureutil.UploadFile(req.Req.Image)
			if err != nil {
				if err := azureutil.DeleteFile(filePath); err != nil {
					return nil, err
				}
				return &pb.Empty{
					Data: &pb.Response{
						ErrorCode:    pb.ErrorCode_ERRORCODE_IMAGE_PARSE_FAILED,
						ErrorMessage: err.Error(),
					},
				}, nil
			}
			homeCustom.Url = filePath
		}
	default:
		return nil, errors.New("unknown home custom type")
	}

	if err := dbutil.DB.Where("id = ?", req.Req.Id).Updates(&homeCustom).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// HomeCustomDelete implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeCustomDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	if err := dbutil.DB.Model(general.HomeCustom{}).
		Where("id = ?", req.Req.Id).
		Update("sort", 0).Error; err != nil {
		return nil, err
	}

	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.HomeCustom{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "home custom id not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}

// HomeCustomSort implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeCustomSort(_ context.Context, req *pb.LogicSortReq) (*pb.Empty, error) {
	items := admin.GetSortItems(req.Req.Items)

	for _, item := range items {
		if err := dbutil.DB.Model(&general.HomeCustom{}).
			Where("id = ?", item.Id).
			Update("sort", item.Sort).Error; err != nil {
			return nil, err
		}
	}
	return &pb.Empty{}, nil
}

func getMaxHomeCustomSort() int {
	var maxSort int
	if err := dbutil.DB.Model(&general.HomeCustom{}).
		Select("COALESCE(MAX(sort), 0)").
		Scan(&maxSort).Error; err != nil {
		foundation.Error("get max sort error: ", err)
		return -1
	}

	return maxSort
}
