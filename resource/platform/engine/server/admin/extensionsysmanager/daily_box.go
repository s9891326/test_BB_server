package extensionsysmanager

import (
	"context"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/general"
	pb "proto/platform/go"
)

var ServerIns pb.LogicAdminExtensionSystemServiceServer = Server{}

type Server struct {
	pb.UnimplementedLogicAdminExtensionSystemServiceServer
}

// DailyBoxList implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) DailyBoxList(context.Context, *pb.LogicEmptyReq) (*pb.AdminDailyBoxListResp, error) {
	resp := &pb.AdminDailyBoxListResp{
		Items: make([]*pb.AdminDailyBoxListResp_DailyBox, 0),
	}

	if err := dbutil.DB.Table(general.DailyBox{}.TableName() + " ddb").
		Select(
			`ddb.id,
			ddb.level,
			bb.number AS blind_box_number`).
		Joins(fmt.Sprintf("LEFT JOIN %s bb ON bb.id = ddb.blind_box_id", general.BlindBox{}.TableName())).
		Where("ddb.deleted_at IS NULL").
		Order("ddb.level").
		Find(&resp.Items).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

// DailyBoxCreate implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) DailyBoxCreate(_ context.Context, req *pb.LogicAdminDailyBoxCreateReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Level", "BlindBoxId")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	if err := dbutil.DB.Create(&general.DailyBox{
		Level:      uint(req.Req.Level),
		BlindBoxId: uint(req.Req.BlindBoxId),
	}).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// DailyBoxChange implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) DailyBoxChange(_ context.Context, req *pb.LogicAdminDailyBoxChangeReq) (*pb.Empty, error) {
	missing := foundation.CheckMissingFields(req.Req, "Id", "Level", "BlindBoxId")
	if len(missing) > 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	dailyBox := &general.DailyBox{
		Level:      uint(req.Req.Level),
		BlindBoxId: uint(req.Req.BlindBoxId),
	}
	if err := dbutil.DB.Model(dailyBox).Where("id = ?", req.Req.Id).Updates(dailyBox).Error; err != nil {
		return nil, err
	}

	return &pb.Empty{}, nil
}

// DailyBoxDelete implements platform_proto.LogicAdminExtensionSystemServiceServer.
func (Server) DailyBoxDelete(_ context.Context, req *pb.LogicIdReq) (*pb.Empty, error) {
	if req.Req.Id == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing id value: %v", req.Req),
			},
		}, nil
	}

	result := dbutil.DB.Where("id = ?", req.Req.Id).Delete(&general.DailyBox{})
	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return &pb.Empty{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_ID_NOT_EXIST,
				ErrorMessage: "daily box not found",
			},
		}, nil
	}

	return &pb.Empty{}, nil
}
