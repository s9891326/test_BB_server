package membermanger

import (
	"fmt"
	"foundation/general"
	"gorm.io/gorm"
	platform_proto "proto/platform/go"
)

const batchSize = 100

var ServerIns platform_proto.LogicAdminMemberServer = Server{}

type Server struct {
	platform_proto.UnimplementedLogicAdminMemberServer
}

func saveMemberGroup(tx *gorm.DB, accountList []string, groupId uint) error {
	insertSql := fmt.Sprintf(
		"INSERT INTO %s (group_id, member_id) SELECT dmg.id,dma.id FROM %s dma JOIN %s dmg on dmg.id=? WHERE account IN ?;",
		general.MemberGroupCombo{}.TableName(),
		general.PlatformMemberAuth{}.TableName(),
		general.MemberGroup{}.TableName(),
	)

	for i := 0; i < len(accountList); i += batchSize {
		accounts := func() []string {
			if i+batchSize > len(accountList) {
				return accountList[i:]
			}
			return accountList[i : i+batchSize]
		}()
		if err := tx.Exec(
			insertSql,
			groupId,
			gorm.Expr("?", accounts),
		).Error; err != nil {
			return err
		}
	}
	return nil
}
