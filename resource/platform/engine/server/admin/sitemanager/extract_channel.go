package sitemanager

import (
	"context"
	"engine/server/admin"
	"engine/server/controller/skin_extract"
	"fmt"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
)

// ExtractChannelList implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) ExtractChannelList(_ context.Context, req *pb.LogicAdminExtractChannelListReq) (*pb.AdminExtractChannelListResp, error) {
	resp := &pb.AdminExtractChannelListResp{
		Data:  &pb.Response{},
		Items: make([]*pb.AdminExtractChannelListResp_ExtractChannel, 0),
	}

	query := dbutil.DB.Model(general.SkinExtractChannel{})
	if err := query.Count(&resp.Data.TotalCount).Error; err != nil {
		return nil, err
	}

	var channels []general.SkinExtractChannel
	if err := query.
		Order("sort").
		Limit(int(req.Req.PageSize)).
		Offset(int(req.Req.Page * req.Req.PageSize)).
		Find(&channels).Error; err != nil {
		return nil, err
	}

	for _, channel := range channels {
		handler := skin_extract.SkinExtractHandlerMap[channel.Name]
		resp.Items = append(resp.Items, &pb.AdminExtractChannelListResp_ExtractChannel{
			Id:      int32(channel.ID),
			Name:    channel.Name,
			Enable:  channel.Enable,
			Sort:    int32(channel.Sort),
			Balance: handler.GetBalance(),
		})
	}

	return resp, nil
}

// ExtractChannelChange implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) ExtractChannelChange(_ context.Context, req *pb.LogicAdminExtractChannelChangeReq) (*pb.Empty, error) {
	if req.Req.Id == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing id value: %v", req.Req),
			},
		}, nil
	}

	channel := &general.SkinExtractChannel{}
	if err := dbutil.DB.First(&channel, req.Req.Id).Error; err != nil {
		return nil, err
	}

	if err := dbutil.DB.Model(channel).Update("enable", req.Req.Enable).Error; err != nil {
		return nil, err
	}

	// 更新後台提取處理者(skinExtractChannels)
	if err := skin_extract.SkinExtractManager.Reload(); err != nil {
		return nil, err
	}

	// 通知前台要更新提取處理者(skinExtractChannels)
	err := skin_extract.SkinExtractManager.PushSync()
	if err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// ExtractChannelSort implements platform_proto.LogicAdminSiteManagementServiceServer.
func (Server) ExtractChannelSort(_ context.Context, req *pb.LogicSortReq) (*pb.Empty, error) {
	items := admin.GetSortItems(req.Req.Items)

	for _, item := range items {
		if err := dbutil.DB.Model(&general.SkinExtractChannel{}).
			Where("id = ?", item.Id).
			Update("sort", item.Sort).Error; err != nil {
			return nil, err
		}
	}

	// 更新後台提取處理者(skinExtractChannels)
	if err := skin_extract.SkinExtractManager.Reload(); err != nil {
		return nil, err
	}

	// 通知前台要更新提取處理者(skinExtractChannels)
	err := skin_extract.SkinExtractManager.PushSync()
	if err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}
