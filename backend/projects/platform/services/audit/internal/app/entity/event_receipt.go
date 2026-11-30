package entity

import "time"

// @Entity audit.event_receipts
type EventReceipt struct {
	ProjectID     string    `gorm:"primaryKey;type:uuid"`
	TenantID      string
	SourceEventID string    `gorm:"primaryKey;type:uuid"`
	AuditID       string    `gorm:"type:uuid"`
	ReceivedAt    time.Time
}
