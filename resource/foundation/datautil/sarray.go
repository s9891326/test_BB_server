package datautil

import (
	"context"
	"database/sql/driver"
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
	"strings"
)

type SArray []string

func (SArray) GormDBDataType(db *gorm.DB, field *schema.Field) string {
	switch db.Dialector.Name() {
	case "postgres":
		return "text[]"
	}
	return ""
}

func (SArray) GormDataType() string {
	return "_text"
}

func (s SArray) GormValue(ctx context.Context, db *gorm.DB) clause.Expr {
	if len(s) == 0 {
		return gorm.Expr("?", "{}")
	}
	builder := strings.Builder{}
	builder.WriteString("{")
	for _, str := range s {
		escaped := strings.ReplaceAll(str, `"`, `\"`)
		builder.WriteString(`"` + escaped + `"`)
		builder.WriteString(",")
	}
	result := builder.String()
	result = result[:len(result)-1] + "}" // remove last comma
	return gorm.Expr("?", result)
}

func (s *SArray) Scan(value any) error {
	strVal, ok := value.(string)
	if !ok {
		return fmt.Errorf("failed to parse TEXT[] from DB: %s", value)
	}
	strVal = strings.Trim(strVal, "{}")
	if strVal == "" {
		*s = []string{}
		return nil
	}
	items := strings.Split(strVal, ",")
	for i := range items {
		items[i] = strings.Trim(items[i], `"`)
	}
	*s = items
	return nil
}

func (s SArray) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "{}", nil
	}
	builder := strings.Builder{}
	builder.WriteString("{")
	for _, str := range s {
		escaped := strings.ReplaceAll(str, `"`, `\"`)
		builder.WriteString(`"` + escaped + `"`)
		builder.WriteString(",")
	}
	result := builder.String()
	result = result[:len(result)-1] + "}" // remove last comma
	return result, nil
}
