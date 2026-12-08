package entity

import "time"

// @Entity integration.connection_tests
type ConnectionTest struct {
	ID           string    `gorm:"column:id;type:uuid;primaryKey"`
	ConnectionID string    `gorm:"column:connection_id;type:uuid;not null"`
	Direction    string    `gorm:"column:direction;type:text;not null"`
	Status       string    `gorm:"column:status;type:text;not null"`
	Detail       string    `gorm:"column:detail;type:text;not null"`
	StartedAt    time.Time `gorm:"column:started_at;not null"`
	CompletedAt  time.Time `gorm:"column:completed_at;not null"`
}
