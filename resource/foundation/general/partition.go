package general

import (
	"fmt"
	"gorm.io/gorm"
	"time"
)

func CreateAdminOperationLogPartition(db *gorm.DB, startTime time.Time) error {
	start := time.Date(startTime.Year(), startTime.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	tableName := fmt.Sprintf("%s_%04d%02d", AdminOperationLog{}.TableName(), start.Year(), start.Month())

	return db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s PARTITION OF log_admin_operation FOR VALUES FROM ('%s') TO ('%s');
		ALTER TABLE %s ADD PRIMARY KEY (id);`,
		tableName, start.Format(time.RFC3339), end.Format(time.RFC3339), tableName)).Error
}
