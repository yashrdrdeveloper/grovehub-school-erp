package entity

import "time"

// @Entity audit.replay_runs
type ReplayRun struct {
	ReplayID      string    `gorm:"primaryKey;type:uuid"`
	ProjectID     string    `gorm:"type:uuid"`
	TenantID      string
	SourceEventID string    `gorm:"type:uuid"`
	AuditID       string    `gorm:"type:uuid"`
	OperatorLabel string
	ReplayedAt    time.Time
}
