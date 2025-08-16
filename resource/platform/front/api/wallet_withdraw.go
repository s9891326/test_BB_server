package api

//import (
//	"foundation/dbutil"
//	"foundation/general"
//	"golang.org/x/crypto/bcrypt"
//	"front/thirdparty/exchange"
//	platform_proto "proto/platform/go"
//	"time"
//
//	"github.com/gin-gonic/gin"
//	"github.com/google/uuid"
//	"github.com/shopspring/decimal"
//	"gorm.io/gorm"
//)
//
//func WalletWithdrawInfo(c *gin.Context) {
//	memberInfo, err := getMemberInfo(c)
//	if err != nil {
//		return
//	}
//	res := &platform_proto.WithdrawInfoResp{
//		Data:            &platform_proto.Response{},
//		PersonalAddress: memberInfo.WithdrawAddress,
//		Balance:         []*platform_proto.CurrencyPackage{},
//	}
//
//	if !memberInfo.WithdrawPasswordSetup {
//		success(c, res)
//		return
//	}
//
//	if err := dbutil.DB.Model(general.PlatformMemberBalance{}).
//		Select("currency,balance AS amount").
//		Where("member_id=?", memberInfo.MemberId).Find(&res.Balance).
//		Error; err != nil {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
//		return
//	}
//	// TODO 錢包資料中 可提款餘額功能在反水功能完成後再補
//	success(c, res)
//}
//func WalletWithdraw(c *gin.Context) {
//	req, err := requestProtoUnmarshal(c, &platform_proto.WithdrawReq{})
//	if err != nil {
//		return
//	}
//	memberInfo, err := getMemberInfo(c)
//	if err != nil {
//		return
//	}
//	if req.Address == "" || req.Currency == nil || req.Currency.Amount == "" || req.Currency.Currency == "" {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_MISSING_PARAMETER, "", "", nil)
//		return
//	}
//	decAmount, err := decimal.NewFromString(req.Currency.Amount)
//	if err != nil {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST, "amount number format error", "", err)
//		return
//	}
//	if decAmount.IsNegative() {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_BAD_REQUEST, "amount is neg", "", err)
//		return
//	}
//	memberData := general.PlatformMemberAuth{}
//	if err := dbutil.DB.Model(memberData).Where("id=?", memberInfo.MemberId).First(&memberData).Error; err != nil {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
//		return
//	}
//	if memberData.WithdrawPassword == "" {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_WALLET_WITHDRAW_PASSWORD_NOT_SET_YET, "", "", err)
//		return
//	}
//	if err := bcrypt.CompareHashAndPassword([]byte(memberData.WithdrawPassword), []byte(req.WithdrawPassword)); err != nil {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_WALLET_WITHDRAW_PASSWORD, "", "", err)
//		return
//	}
//
//	if req.Address != memberInfo.WithdrawAddress {
//		err := dbutil.DB.Transaction(
//			func(tx *gorm.DB) error {
//				if err := dbutil.DB.Model(general.PlatformMemberAuth{}).
//					Where("id=?", memberInfo.MemberId).
//					Update("withdraw_address", req.Address).Error; err != nil {
//					return err
//				}
//				memberInfo.WithdrawAddress = req.Address
//				return jwtMemberBuild(c, memberInfo)
//			},
//		)
//		if err != nil {
//			failResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
//			return
//		}
//	}
//	// TODO ConvertedCurrency ConvertedAmount 應該會從三方接收 這部分還要等更之後再補完
//	resp := exchange.WithdrawRequests(req.Currency.Currency, req.Currency.Amount, req.Address)
//	order := &general.WalletOrder{
//		MemberId:          memberInfo.MemberId,
//		TranType:          platform_proto.TranType_TRANTYPE_WITHDRAW,
//		TranStatus:        platform_proto.TranStatus_TRANTYPE_STATUS_PENDING,
//		TranUid:           uuid.NewString(),
//		OriginalCurrency:  req.Currency.Currency,
//		OriginalAmount:    req.Currency.Amount,
//		ConvertedCurrency: resp.ConvertedCurrency,
//		ConvertedAmount:   resp.ConvertedAmount,
//		AddressFrom:       resp.AddressFrom,
//		AddressTo:         req.Address,
//		DoneTime:          time.Time{},
//		ExpirationTime:    resp.ExpirationTime,
//	}
//	if err := dbutil.DB.Model(order).Create(order).Error; err != nil {
//		failResponse(c, platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, "", "", err)
//		return
//	}
//	successEmpty(c)
//}
//func WalletWithdrawSendTwoStep(c *gin.Context) {
//
//}
