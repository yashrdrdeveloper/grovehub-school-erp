package entity

import "time"

// @Entity audit.mutation_receipts
type MutationReceipt struct {
	ProjectID       string    `gorm:"primaryKey;type:uuid"`
	TenantID        string    `gorm:"primaryKey;type:uuid"`
	ExecutionID     string    `gorm:"primaryKey;type:uuid"`
	WorkloadID      string    `gorm:"type:uuid"`
	ResourceType    string
	ResourceID      string
	Operation       string
	PreviousVersion int64
	CorrelationID   *string   `gorm:"type:uuid"`
	OccurredAt      time.Time
}
