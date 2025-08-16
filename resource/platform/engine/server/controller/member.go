package controller

import (
	"admin/config"
	"context"
	"errors"
	"fmt"
	"foundation"
	"foundation/datautil"
	"foundation/dbutil"
	"foundation/defaultvalue"
	"foundation/general"
	"foundation/redisutil/synchan/synctopic"
	"net/mail"
	platform_proto "proto/platform/go"
	"provablyfair"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type MemberInventoryInfo struct {
	UUID          string
	SkinUUID      string
	StatusExtract platform_proto.ExtractReviewStatus
	Tags          datautil.IArray
}

func CreateMember(db *gorm.DB, account, password string, isTrial bool) (platform_proto.ErrorCode, error) {
	if password == "" {
		return platform_proto.ErrorCode_ERRORCODE_AUTH, errors.New("password is empty")
	}
	newMember := general.PlatformMemberAuth{
		Account:        account,
		Password:       foundation.BPassword(password),
		LastLoginAt:    time.Now(),
		EnablePassword: true,
		IsTrial:        isTrial,
	}

	if _, err := mail.ParseAddress(account); err != nil {
		return platform_proto.ErrorCode_ERRORCODE_AUTH_EMAIL, err
	}

	if err := db.Create(&newMember).Error; err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			return platform_proto.ErrorCode_ERRORCODE_AUTH_ACCOUNT_FAIL, err
		}
		return platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, err
	}

	// 新增統計資料
	if err := db.Create(&general.PlatformMemberStatistics{MemberId: general.MemberId(newMember.ID)}).Error; err != nil {
		return platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, err
	}

	// 加入初始化群組
	if err := AddToDefaultMemberGroup(db, newMember); err != nil {
		return platform_proto.ErrorCode_ERRORCODE_INTERNAL_SERVER, err
	}

	return platform_proto.ErrorCode_ERRORCODE_OK, nil
}

func GetMemberClientSeed(db *gorm.DB, memberId general.MemberId) (string, error) {
	setting := &general.PlatformMemberSettings{
		MemberId: memberId,
	}
	res := db.Model(setting).
		Where("member_id = ?", memberId).
		Select("*").
		FirstOrCreate(&setting)
	err := res.Error
	if err != nil {
		return "", err
	}
	if setting.ClientSeed == "" {
		setting.ClientSeed, err = MemberClientNewSeed(db, memberId)
		if err != nil {
			return "", err
		}
	}
	return setting.ClientSeed, nil
}

func MemberClientNewSeed(db *gorm.DB, memberId general.MemberId) (string, error) {
	clientSeed := provablyfair.NewSeedBase64Len6()
	err := db.
		Model(&general.PlatformMemberSettings{}).
		Where("member_id = ?", memberId).
		Update("client_seed", clientSeed).Error
	if err != nil {
		return "", err
	}
	return clientSeed, nil
}

func GetSkinInventory[T platform_proto.MemberInventory |
	MemberInventoryInfo |
	general.PlatformMemberInventorySkin](db *gorm.DB, memberId general.MemberId) ([]*T, error) {
	var skinInventory []*T = make([]*T, 0)
	if err := db.Model(general.PlatformMemberInventorySkin{}).
		Table(general.PlatformMemberInventorySkin{}.TableName()+" pmis").
		Select(`
			pmis.id,
			bbs.name skin_name,
			bbs.number skin_number,
			pmis.uuid,
			bbs.uuid skin_uuid,
			pmis.tags,
			sel.status status_extract`).
		Joins(fmt.Sprintf("JOIN %s bbs on bbs.id=skin_id", general.BlindBoxSkin{}.TableName())).
		Joins(fmt.Sprintf("LEFT JOIN %s sel on pmis.id=sel.inventory_id and sel.status in (1,2,3,6,7)", general.SkinExtractLog{}.TableName())).
		Where("pmis.member_id = ?", memberId).
		Find(&skinInventory).Error; err != nil {
		return nil, err
	}

	return skinInventory, nil
}

func MemberPasswordUpdate(db *gorm.DB, memberId general.MemberId, password string) error {
	return db.Model(&general.PlatformMemberAuth{}).
		Where("id = ?", memberId).
		Update("password", foundation.BPassword(password)).Error
}

func SyncWalletCurrency(tx *gorm.DB, memberId general.MemberId) ([]*platform_proto.CurrencyPackage, error) {
	var currencySupports []general.SysCurrencySupport
	if err := tx.Model(currencySupports).Find(&currencySupports).Error; err != nil {
		return nil, err
	}

	var platformMemberWallets []general.PlatformMemberBalance
	if err := tx.Model(platformMemberWallets).Where("member_id = ?", memberId).Find(&platformMemberWallets).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
	}

	existMemberCurrencysMap := make(map[string]struct{})
	for _, v := range platformMemberWallets {
		existMemberCurrencysMap[v.Currency] = struct{}{}
	}
	var addWallets []general.PlatformMemberBalance
	for _, v := range currencySupports {
		if _, ok := existMemberCurrencysMap[v.Currency]; !ok {
			addWallets = append(addWallets, general.PlatformMemberBalance{
				MemberId: memberId,
				Currency: v.Currency,
				Balance:  decimal.Zero,
			})
		}
	}
	if len(addWallets) > 0 {
		if err := tx.Model(addWallets).Create(&addWallets).Error; err != nil {
			return nil, err
		}
	}

	platformMemberWallets = append(platformMemberWallets, addWallets...)

	// 設定快取
	var walletCacheDto []*platform_proto.CurrencyPackage
	for _, v := range platformMemberWallets {
		walletCacheDto = append(walletCacheDto, &platform_proto.CurrencyPackage{
			Currency: v.Currency,
			Amount:   v.Balance.String(),
		})
	}

	return walletCacheDto, nil
}

func GetBalanceWallet(db *gorm.DB, memberId general.MemberId, currency ...string) (*platform_proto.CurrencyWallet, error) {
	balances, err := GetBalance(db, memberId, currency...)
	if err != nil {
		return nil, err
	}
	currencyWallet := &platform_proto.CurrencyWallet{
		CurrencyWallet: make(map[string]string),
	}
	for _, v := range balances {
		currencyWallet.CurrencyWallet[v.Currency] = v.Balance.String()
	}
	return currencyWallet, nil
}

func GetBalance(db *gorm.DB, memberId general.MemberId, currency ...string) ([]general.PlatformMemberBalance, error) {
	bModule := general.PlatformMemberBalance{}
	res := []general.PlatformMemberBalance{}
	query := db.Model(res).Table(bModule.TableName()+" pmb").Select("pmb.*").Where("member_id=?", memberId)
	if len(currency) > 0 {
		query.Where("pmb.currency IN (?)", currency)
	}
	query.Joins(fmt.Sprintf("JOIN %s scs ON scs.currency=pmb.currency AND scs.enable=true", general.SysCurrencySupport{}.TableName()))
	err := query.Find(&res).Error
	if err != nil {
		return nil, err
	}
	if len(res) == 0 {
		return nil, errors.New("no balance")
	}
	return res, nil
}

func UpdateBalanceWallet(
	db *gorm.DB,
	memberId []general.MemberId,
	currency string,
	amount string,
) (*platform_proto.CurrencyWallet, error) {
	balances, err := UpdateBalance(db, memberId, currency, amount)
	if err != nil {
		return nil, err
	}
	currencyWallet := &platform_proto.CurrencyWallet{
		CurrencyWallet: make(map[string]string),
	}
	for _, v := range balances {
		currencyWallet.CurrencyWallet[v.Currency] = v.Balance.String()
	}
	return currencyWallet, nil
}

// UpdateBalance 注意amount使用加法 所以如果是扣款的時候要傳負值
func UpdateBalance(
	db *gorm.DB,
	memberId []general.MemberId,
	currency string,
	amount string,
) ([]general.PlatformMemberBalance, error) {
	return UpdateBalanceAdjus(db, memberId, currency, amount, "0")
}

// Consumption 玩家消費額統計
//
// amount:必須為負值 和金額變動功能統一
func Consumption(
	db *gorm.DB,
	memberId []general.MemberId,
	amount string,
) error {
	if len(amount) == 0 {
		return errors.New("amount can't be zero")
	}
	if amount[0] != byte(45) {
		return errors.New("amount must be negative")
	}
	amount = amount[1:]
	moduel := general.PlatformMemberStatistics{}

	updateSql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Model(moduel).
			Where("member_id IN (?)", memberId).
			Updates(map[string]any{
				"level_exp":   gorm.Expr(config.Cache.XPSymbol, amount),
				"consumption": gorm.Expr("consumption+?", amount),
			})
	})

	if err := db.Raw("with csu as(" + updateSql + " RETURNING *)select * from csu").
		Scan(&moduel).Error; err != nil {
		return err
	}

	newLevel, expOverflow, levelExpNext := synctopic.LevleThresholdCache.Check(moduel.Level, moduel.LevelExp)
	if newLevel != moduel.Level {
		err := db.Model(moduel).
			Where("member_id=?", moduel.MemberId).
			Update("level", newLevel).
			Error
		if err != nil {
			return err
		}
	}

	synctopic.WsLevelSync.ChanCachePush(
		context.Background(),
		synctopic.LevelMessage{
			MemberId:     moduel.MemberId,
			Level:        newLevel,
			LevelExp:     expOverflow,
			LevelExpNext: levelExpNext,
		}, 0)

	return nil
}

// Consumption 玩家消費額統計 開箱
//
// amount:必須為負值 和金額變動功能統一
func ConsumptionBox(
	db *gorm.DB,
	memberId []general.MemberId,
	amount string,
) error {
	if len(amount) == 0 {
		return errors.New("amount can't be zero")
	}
	if amount[0] != byte(45) {
		return errors.New("amount must be negative")
	}
	amount = amount[1:]
	moduel := general.PlatformMemberStatistics{}

	updateSql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		return tx.Model(moduel).
			Where("member_id IN (?)", memberId).
			Updates(map[string]any{
				"level_exp":       gorm.Expr(config.Cache.XPSymbol, amount),
				"consumption":     gorm.Expr("consumption+?", amount),
				"consumption_box": gorm.Expr("consumption_box+?", amount),
			})
	})

	if err := db.Raw("with csu as(" + updateSql + " RETURNING *)select * from csu").
		Scan(&moduel).Error; err != nil {
		return err
	}

	newLevel, expOverflow, levelExpNext := synctopic.LevleThresholdCache.Check(moduel.Level, moduel.LevelExp)
	if newLevel != moduel.Level {
		err := db.Model(moduel).
			Where("member_id=?", moduel.MemberId).
			Update("level", newLevel).
			Error
		if err != nil {
			return err
		}
	}

	return synctopic.WsLevelSync.ChanCachePush(
		context.Background(),
		synctopic.LevelMessage{
			MemberId:     moduel.MemberId,
			Level:        newLevel,
			LevelExp:     expOverflow,
			LevelExpNext: levelExpNext,
		}, 0)
}

// UpdateBalanceAdjus 同 UpdateBalance 但是會多一個adjusAmount的參數
//
// 多個member時應用tx參數
//
// adjusAmount 只有amount為負值的時候才會使用到 不會改變到餘額 而是餘額必須大於等於amount+adjusAmount
func UpdateBalanceAdjus(
	db *gorm.DB,
	memberId []general.MemberId,
	currency string,
	amount, adjusAmount string,
) ([]general.PlatformMemberBalance, error) {
	res := []general.PlatformMemberBalance{}
	dnwModule := &general.PlatformMemberBalance{}
	// 更新餘額
	if len(amount) == 0 {
		return nil, errors.New("amount can't be zero")
	}
	selectQuery := db.Select("*").Table("bu")

	// 確保amount可以支援個位數的數字
	cleanAmount := amount
	if len(amount) > 1 {
		cleanAmount = amount[1:]
	}

	decAmount, err := decimal.NewFromString(cleanAmount)
	if err != nil {
		return nil, err
	}

	decAdjusAmount, err := decimal.NewFromString(adjusAmount)
	if err != nil {
		return nil, err
	}
	decAmount = decAmount.Add(decAdjusAmount)

	usql := dbutil.DB.ToSQL(func(tx *gorm.DB) *gorm.DB {
		tx.Model(dnwModule)
		//  [amount[0] == byte(45)]=["-" == "-"]
		if amount[0] == byte(45) {
			tx.Where("member_id IN(?) AND currency = ? AND balance>=(?)", memberId, currency, decAmount)
		} else {
			tx.Where("member_id IN(?) AND currency = ?", memberId, currency)
		}
		return tx.Update("balance", gorm.Expr("balance+?", amount))
	})

	queryRes := db.
		Raw(
			fmt.Sprintf("with bu as (%s RETURNING member_id,currency,balance) ?", usql),
			selectQuery,
		).
		Scan(&res)

	if queryRes.Error != nil {
		return nil, queryRes.Error
	}

	if queryRes.RowsAffected == 0 {
		return nil, fmt.Errorf("UpdateBalance Insufficient balance memberid=%d currency=%s amount=%s", memberId, currency, amount)
	}
	return res, nil
}

// AddToDefaultMemberGroup 加入預設的會員群組
func AddToDefaultMemberGroup(db *gorm.DB, member general.PlatformMemberAuth) error {
	if err := db.Create(&general.MemberGroupCombo{
		MemberId: general.MemberId(member.ID),
		GroupId:  int32(defaultvalue.MemberGroup.ID),
	}).Error; err != nil {
		return err
	}
	return nil
}
