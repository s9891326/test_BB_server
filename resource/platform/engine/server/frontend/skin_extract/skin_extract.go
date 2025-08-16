package skin_extract

import (
	"context"
	"engine/server/admin/membermanger"
	"engine/server/controller/skin_extract"
	"errors"
	"fmt"
	"foundation"
	"foundation/dbutil"
	"foundation/defaultvalue"
	"foundation/general"
	"foundation/redisutil/logicatch"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	pb "proto/platform/go"
	"time"
)

var ServerIns pb.LogicFrontSkinExtractServer = Server{}

type Server struct {
	pb.UnimplementedLogicFrontSkinExtractServer
}

// SkinExtract implements platform_proto.LogicFrontSkinExtractServer.
func (Server) SkinExtract(_ context.Context, req *pb.LogicFrontUUIdReq) (*pb.Empty, error) {
	resp := &pb.Empty{
		Data: &pb.Response{},
	}

	// 確認用戶的trade_url是否存在
	var member general.PlatformMemberAuth
	if err := dbutil.DB.Model(member).
		Where("id = ?", req.MemberBasic.MemberId).
		First(&member).Error; err != nil {
		return nil, err
	}
	if member.SteamTranUrl == "" {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_MISSING_STEAM_TRADE_URL
		resp.Data.ErrorMessage = "Member missing steam trade_url"
		return resp, nil
	}

	// 抓取該用戶庫存內的皮膚資訊
	var memberSkin skin_extract.MemberInventorySkin
	if err := dbutil.DB.Table(general.BlindBoxSkin{}.TableName()+" bbs").
		Select("bbs.*, pmis.*, COUNT(sel.id) AS log_count").
		Joins(fmt.Sprintf("LEFT JOIN %s AS pmis ON pmis.skin_id = bbs.id", general.PlatformMemberInventorySkin{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s AS sel ON sel.inventory_id = pmis.id AND sel.status IN (1,2,3,6,7)", general.SkinExtractLog{}.TableName())).
		Where("pmis.uuid = ? AND pmis.member_id = ?", req.Req.Uuid, member.ID).
		Group("bbs.id, pmis.id").
		First(&memberSkin).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_ID_NOT_EXIST
			resp.Data.ErrorMessage = fmt.Sprintf("Can't find this inventory_uuid: %s", req.Req.Uuid)
			return resp, nil
		}
		return nil, err
	}

	// 確認開皮膚是否已經在提取中了
	if memberSkin.LogCount > 0 {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_SKIN_EXTRACT_DUPLICATE
		resp.Data.ErrorMessage = fmt.Sprintf("This inventory_uuid: %s is already extract", req.Req.Uuid)
		return resp, nil
	}

	// 創建提取審核紀錄
	skinExtractLog := general.SkinExtractLog{
		OrderId:     foundation.GenerateOrderID(),
		MemberId:    general.MemberId(member.ID),
		SkinId:      memberSkin.BlindBoxSkin.ID,
		InventoryId: memberSkin.PlatformMemberInventorySkin.ID,
		Applicant:   member.Account,
	}

	if logicatch.GetExtractAutoPassReview() {
		skinExtractReq := skin_extract.SkinExtractReq{
			Member:         member,
			MemberSkin:     memberSkin,
			SkinExtractLog: &skinExtractLog,
			ReviewId:       general.AdminId(defaultvalue.Root.ID), // 自動通過的審核人為root
		}

		if err := skin_extract.SkinExtract(&skinExtractReq, resp); err != nil {
			foundation.Error("Extract review do extract skin err: %s", err.Error())
			return resp, nil
		}
	} else {
		resp.Data.ErrorCode = pb.ErrorCode_ERRORCODE_WAIT_REVIEW
		resp.Data.ErrorMessage = "Waiting admin to review this skin extraction"
	}

	if err := dbutil.DB.Create(&skinExtractLog).Error; err != nil {
		return nil, err
	}

	return resp, nil
}

func HaloSkinCallback(c *gin.Context) {
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "bad request")
		return
	}
	foundation.Info("HaloSkinCallback body: ", body)
	if !skin_extract.VerifyHaloSkinSign(body) {
		foundation.Error(fmt.Sprintf("HaloSkinCallback verify sign failed: %+v", body))
		c.String(http.StatusBadRequest, "sign error")
		return
	}

	/*
		status：訂單狀態
			1 等待出貨, 現在狀態1也會推送，表示這筆訂單購買成功了
			3 等待收貨，表示可以通知你們平台的使用者去接受報價了
			10 成功
			11 訂單取消或訂單失敗
	*/
	foundation.Info("HaloSkinCallback req: ", body)
	outTradeNo, ok := body["outTradeNo"].(string)
	if !ok {
		foundation.Error(fmt.Sprintf("HaloSkinCallback outTradeNo is empty: %v", body))
		c.String(http.StatusBadRequest, "error")
		return
	}

	/*
		回调狀態代碼如下：
		1 等待出貨。現在也推送此狀態，表示訂單已成功購買。
		3 等待出貨，表示您可以通知平台使用者接受報價。
		10 成功。已成功接受報價，訂單處於結算狀態。
		11 訂單取消或訂單失敗
		200 訂單結算完成，達到最終狀態
		220 訂單撤回，達到最終狀態
		系統會包含一個通知，告知您是賣方還是買方取消了訂單。

		當訂單狀態為220時，您可以通過 failedCode 字段獲取是誰撤回了報價
		failedCode 的值為：ORDER_FAILED_OF_BUYER_CANCEL_BY_ROLLBACK
		表示買家撤回了報價
		failedCode 的值為：ORDER_FAILED_OF_SELLER_CANCEL_BY_ROLLBACK
		表示賣家撤回了報價
	*/
	switch body["status"].(float64) {
	case 1:
		if err := dbutil.DB.
			Model(general.SkinExtractLog{}).
			Where("order_id = ?", outTradeNo).
			Update("status", pb.ExtractReviewStatus_REVIEW_STATUS_PENDING_SHIPMENT).Error; err != nil {
			c.String(http.StatusBadRequest, "error")
			return
		}
	case 3:
		if err := dbutil.DB.
			Model(general.SkinExtractLog{}).
			Where("order_id = ?", outTradeNo).
			Update("status", pb.ExtractReviewStatus_REVIEW_STATUS_PENDING_RECEIPT).Error; err != nil {
			c.String(http.StatusBadRequest, "error")
			return
		}
		// todo: 確定steam會有通知?
		// https://steamcommunity.com/tradeoffer/{trdadeOfferId}
	case 10:
		// 成功的時候撈尚未成功的提取紀錄來操作
		if err := skin_extract.SuccessExtract(outTradeNo); err != nil {
			foundation.Error("HaloSkinCallback", err.Error())
			c.String(http.StatusBadRequest, "error")
			return
		}
	case 11:
		// 訂單失敗、取消 => 更改為人工審核
		foundation.Error(fmt.Sprintf("HaloSkin callback error: %+v", body))
		if err := dbutil.DB.
			Model(general.SkinExtractLog{}).
			Where("order_id = ?", outTradeNo).
			Update("status", pb.ExtractReviewStatus_REVIEW_STATUS_MANUAL_REVIEW).Error; err != nil {
			c.String(http.StatusBadRequest, "error")
			return
		}
	case 200, 202:
		foundation.Error(fmt.Sprintf("HaloSkin callback status in 200 or 202: %+v", body))
		c.String(http.StatusOK, "success")
		return
	default:
		foundation.Error(fmt.Sprintf("HaloSkin callback status not found: %+v", body))
		c.String(http.StatusBadRequest, "error")
		return
	}

	c.String(http.StatusOK, "success")
	return
}

// SkinExtractRecord implements platform_proto.LogicFrontSkinExtractServer.
func (Server) SkinExtractRecord(ctx context.Context, req *pb.LogicSkinExtractRecordReq) (*pb.SkinExtractRecordResp, error) {
	missing := foundation.CheckMissingFields(req.Req, "StartAt", "EndAt")
	if len(missing) > 0 {
		return &pb.SkinExtractRecordResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_MISSING_PARAMETER,
				ErrorMessage: fmt.Sprintf("Missing field value: %v", missing),
			},
		}, nil
	}

	// 最多查90天內
	if time.Unix(req.Req.StartAt, 0).Before(time.Now().Add(time.Hour * 24 * -90)) {
		return &pb.SkinExtractRecordResp{
			Data: &pb.Response{
				ErrorCode:    pb.ErrorCode_ERRORCODE_BAD_SEARCH_TIME_RANGE,
				ErrorMessage: fmt.Sprintf("The query time range is limited to date wintin 90 days"),
			},
		}, nil
	}

	resp := &pb.SkinExtractRecordResp{
		Items: make([]*pb.SkinExtractRecordResp_SkinExtractRecord, 0),
	}

	useFrontStatus := true
	var page int32 = 0
	var pageSize int32 = 99999
	res, err := membermanger.ServerIns.SkinExtractRecord(ctx, &pb.LogicAdminSkinExtractRecordReq{
		AdminBasic: &pb.AdminBasic{
			AdminId: int32(defaultvalue.FrontCall.ID),
		},
		Req: &pb.AdminSkinExtractRecordReq{
			Page:           &page,
			PageSize:       &pageSize,
			StartAt:        &req.Req.StartAt,
			EndAt:          &req.Req.EndAt,
			SearchKeyword:  &req.MemberBasic.Email,
			Type:           pb.QueryTimeType_QUERY_TIME_TYPE_APPLICATION,
			Status:         req.Req.Status,
			UseFrontStatus: &useFrontStatus,
		},
	})
	if err != nil {
		return nil, err
	}

	for _, item := range res.Items {
		resp.Items = append(resp.Items, &pb.SkinExtractRecordResp_SkinExtractRecord{
			OrderId:  item.OrderId,
			At:       item.At,
			SkinName: item.SkinName,
			Status:   item.Status,
		})
	}

	return resp, nil
}
