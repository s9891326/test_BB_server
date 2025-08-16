package datautil

import (
	"context"
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

type UArray []uint64

// Origin 查回來的資料要在APP內作為條件時 用此方法來還原 就可以作為IN (?) 條件參數
func (value UArray) Origin() []uint64 {
	return []uint64(value)
}
func (UArray) GormDBDataType(db *gorm.DB, field *schema.Field) string {
	switch db.Dialector.Name() {
	case "postgres":
		return "int8[]"
	}
	return ""
}

func (UArray) GormDataType() string {
	return "_int8"
}

func (j UArray) GormValue(ctx context.Context, db *gorm.DB) clause.Expr {
	if len(j) == 0 {
		return gorm.Expr("?", "{}")
	}
	b := strings.Builder{}
	b.WriteString("{")
	for _, v := range j {
		b.WriteString(strconv.FormatUint(uint64(v), 10))
		b.WriteString(",")
	}
	bs := b.String()
	bs = bs[:len(bs)-1]
	return gorm.Expr("?", bs+"}")
}

func (j *UArray) Scan(value any) error {
	data, ok := value.(string)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSONB value: %s", value)
	}
	if len(data) <= 2 {
		return nil
	}
	data = data[1 : len(data)-1]
	splitData := strings.Split(data, ",")
	newUarray := make(UArray, len(splitData))
	for k, s := range splitData {
		i, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return err
		}
		newUarray[k] = i
	}
	*j = newUarray

	return nil
}

func (j UArray) Value() (driver.Value, error) {
	if len(j) == 0 {
		return gorm.Expr("?", "{}"), nil
	}
	b := strings.Builder{}
	b.WriteString("{")
	for _, v := range j {
		b.WriteString(strconv.FormatUint(uint64(v), 10))
		b.WriteString(",")
	}
	bs := b.String()
	bs = bs[:len(bs)-1]
	return gorm.Expr("?", bs+"}"), nil
}
