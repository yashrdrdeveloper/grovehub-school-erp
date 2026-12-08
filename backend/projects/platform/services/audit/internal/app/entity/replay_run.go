package entity

import "time"

// @Entity audit.replay_runs
type ReplayRun struct {
	ReplayID      string    `gorm:"column:replay_id;type:uuid;primaryKey;not null"`
	ProjectID     string    `gorm:"column:project_id;type:uuid;not null"`
	TenantID      string    `gorm:"column:tenant_id;type:text;not null"`
	SourceEventID string    `gorm:"column:source_event_id;type:uuid;not null"`
	AuditID       string    `gorm:"column:audit_id;type:uuid;not null"`
	OperatorLabel string    `gorm:"column:operator_label;type:text;not null"`
	ReplayedAt    time.Time `gorm:"column:replayed_at;not null"`
}
