package entity

import "time"

// @Entity audit.event_receipts
type EventReceipt struct {
	ProjectID     string    `gorm:"column:project_id;type:uuid;primaryKey;not null"`
	TenantID      string    `gorm:"column:tenant_id;type:text;not null"`
	SourceEventID string    `gorm:"column:source_event_id;type:uuid;primaryKey;not null"`
	AuditID       string    `gorm:"column:audit_id;type:uuid;not null"`
	ReceivedAt    time.Time `gorm:"column:received_at;not null"`
}
