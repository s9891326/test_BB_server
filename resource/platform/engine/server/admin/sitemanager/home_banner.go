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
	pb "proto/platform/go"
)

var ServerIns pb.LogicAdminSiteManagementServiceServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminSiteManagementServiceServer
}

// HomeBannerList implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeBannerList(_ context.Context, req *pb.LogicAdminHomeBannerListReq) (*pb.AdminHomeBannerListResp, error) {
	resp := &pb.AdminHomeBannerListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminHomeBannerListResp_HomeBanner, 0),
	}

	var homeBannerList []general.HomeBanner
	if err := dbutil.DB.Model(homeBannerList).Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(homeBannerList).
		Order("sort").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&homeBannerList).Error; err != nil {
		return nil, err
	}

	for _, homeBanner := range homeBannerList {
		newHomeBanner := pb.AdminHomeBannerListResp_HomeBanner{
			Id:          int32(homeBanner.ID),
			ImageUrl:    azureutil.GetImageUrl(homeBanner.Url),
			Category:    homeBanner.Category,
			Description: homeBanner.Description,
			Relation:    homeBanner.Relation,
			Sort:        int32(homeBanner.Sort),
		}

		if homeBanner.Category == pb.HomeBannerCategory_BANNER_CATEGORY_ACTIVITY {
			var activity general.Activity
			if err := dbutil.DB.Model(activity).
				Where("id = ?", homeBanner.ActivityId).
				First(&activity).Error; err != nil {
				return nil, err
			}
			url := "/event/" + activity.PageTab
			newHomeBanner.Relation = activity.Name
			newHomeBanner.ActivityUrl = &url // 活動頁url，讓前端能跳轉
		}
		resp.Items = append(resp.Items, &newHomeBanner)
	}

	return resp, nil
}

// HomeBannerCreate implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeBannerCreate(_ context.Context, req *pb.LogicAdminHomeBannerCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Image", "Category", "Description")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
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

	maxSort := getMaxSort()
	if maxSort == -1 {
		return nil, errors.New("get max sort error")
	}

	homeBanner := general.HomeBanner{
		Url:         filePath,
		Category:    req.Req.Category,
		Description: req.Req.Description,
		Sort:        uint(maxSort + 1),
	}
	if req.Req.Category == pb.HomeBannerCategory_BANNER_CATEGORY_ADVERTISE {
		if req.Req.GetRelation() == "" {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing relation field: %v", req.Req),
				},
			}, nil
		}
		homeBanner.Relation = req.Req.GetRelation()
	} else if req.Req.Category == pb.HomeBannerCategory_BANNER_CATEGORY_ACTIVITY {
		if req.Req.GetActivityId() == 0 {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing activity field: %v", req.Req),
				},
			}, nil
		}
		homeBanner.ActivityId = uint(req.Req.GetActivityId())
	}

	if err := dbutil.DB.Create(&homeBanner).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// HomeBannerChange implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeBannerChange(_ context.Context, req *pb.LogicAdminHomeBannerChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Id", "Category", "Description")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	homeBannerMap := map[string]any{
		"category":    req.Req.Category,
		"description": req.Req.Description,
	}
	if req.Req.Category == pb.HomeBannerCategory_BANNER_CATEGORY_ADVERTISE {
		homeBannerMap["relation"] = req.Req.GetRelation()
		homeBannerMap["activity_id"] = 0
	} else if req.Req.Category == pb.HomeBannerCategory_BANNER_CATEGORY_ACTIVITY {
		homeBannerMap["relation"] = ""
		homeBannerMap["activity_id"] = uint(req.Req.GetActivityId())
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
		homeBannerMap["url"] = filePath
	}

	if err := dbutil.DB.Model(general.HomeBanner{}).
		Where("id = ?", req.Req.Id).
		Updates(homeBannerMap).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// HomeBannerDelete implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeBannerDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	if err := dbutil.DB.Model(general.HomeBanner{}).
		Where("id = ?", req.Req.Id).
		Update("sort", 0).Error; err != nil {
		return nil, err
	}

	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.HomeBanner{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "home banner id not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}

// HomeBannerSort implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) HomeBannerSort(_ context.Context, req *pb.LogicSortReq) (*pb.Empty, error) {
	items := admin.GetSortItems(req.Req.Items)

	for _, item := range items {
		if err := dbutil.DB.Model(&general.HomeBanner{}).
			Where("id = ?", item.Id).
			Update("sort", item.Sort).Error; err != nil {
			return nil, err
		}
	}
	return &pb.Empty{}, nil
}

func getMaxSort() int {
	var maxSort int
	if err := dbutil.DB.Model(&general.HomeBanner{}).
		Select("COALESCE(MAX(sort), 0)").
		Scan(&maxSort).Error; err != nil {
		foundation.Error("get max sort error: ", err)
		return -1
	}

	return maxSort
}
