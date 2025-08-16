package blind_box

import (
	"context"
	"fmt"
	"foundation"
	"foundation/azureutil"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
)

// BlindBoxImageList implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxImageList(_ context.Context, req *pb.LogicBlindBoxImageListReq) (*pb.AdminBlindBoxImageListResp, error) {
	var blindBoxImage []general.BlindBoxImage
	resp := &pb.AdminBlindBoxImageListResp{
		Data:  &pb.Response{},
		Items: []*pb.AdminBlindBoxImageListResp_BlindBoxImage{},
	}

	if err := dbutil.DB.Model(blindBoxImage).Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(blindBoxImage).
		Order("id").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&blindBoxImage).Error; err != nil {
		return nil, err
	}

	resp.Items = make([]*pb.AdminBlindBoxImageListResp_BlindBoxImage, len(blindBoxImage))
	for i, image := range blindBoxImage {
		resp.Items[i] = &pb.AdminBlindBoxImageListResp_BlindBoxImage{
			Id:   int32(image.ID),
			Name: image.Name,
			Url:  azureutil.GetImageUrl(image.Url),
		}
	}

	return resp, nil
}

// BlindBoxImageCreate implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxImageCreate(_ context.Context, req *pb.LogicBlindBoxImageCreateReq) (*pb.Empty, error) {
	var blindBoxImages []general.BlindBoxImage
	for _, item := range req.Req.Items {
		missing := foundation.CheckMissingFields(item, "Name", "Image")
		if len(missing) > 0 {
			return &pb.Empty{
				Data: &pb.Response{
					ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
					ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
				},
			}, nil
		}

		filePath, err := azureutil.UploadFile(item.Image)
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

		blindBoxImages = append(blindBoxImages, general.BlindBoxImage{
			Name: item.Name,
			Url:  filePath,
		})
	}

	if err := dbutil.DB.CreateInBatches(blindBoxImages, 100).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// BlindBoxImageDelete implements platform_proto.LogicAdminBlindBoxServer.
func (s Server) BlindBoxImageDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	var blindBoxSkinId []int32
	var blindBoxId []int32

	if err := dbutil.DB.Model(general.BlindBox{}).
		Select("id").
		Where("image_id = ?", req.Req.Id).
		Find(&blindBoxId).Error; err != nil {
		return nil, err
	}

	if len(blindBoxId) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BLIND_BOX_IMAGE_DELETE_FORBIDDEN,
				ErrorMessage: fmt.Sprintf("can't delete image because it's still referenced by blind_box. blind_box_id: %v", blindBoxId),
			},
		}, nil
	}

	if err := dbutil.DB.Model(general.BlindBoxSkin{}).Select("id").Where("image_id = ?", req.Req.Id).Find(&blindBoxSkinId).Error; err != nil {
		return nil, err
	}

	if len(blindBoxSkinId) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BLIND_BOX_IMAGE_DELETE_FORBIDDEN,
				ErrorMessage: fmt.Sprintf("can't delete image because it's still referenced by blind_box_skin. blind_box_skin_id: %v", blindBoxSkinId),
			},
		}, nil
	}

	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.BlindBoxImage{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "blind box image not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}
