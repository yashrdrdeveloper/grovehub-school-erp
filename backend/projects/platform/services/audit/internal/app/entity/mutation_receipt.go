package entity

import "time"

// @Entity audit.mutation_receipts
type MutationReceipt struct {
	ProjectID       string    `gorm:"column:project_id;type:uuid;primaryKey;not null"`
	TenantID        string    `gorm:"column:tenant_id;type:uuid;primaryKey;not null"`
	ExecutionID     string    `gorm:"column:execution_id;type:uuid;primaryKey;not null"`
	WorkloadID      string    `gorm:"column:workload_id;type:uuid;not null"`
	ResourceType    string    `gorm:"column:resource_type;type:varchar(128);not null"`
	ResourceID      string    `gorm:"column:resource_id;type:varchar(256);not null"`
	Operation       string    `gorm:"column:operation;type:varchar(128);not null"`
	PreviousVersion int64     `gorm:"column:previous_version;not null"`
	CorrelationID   *string   `gorm:"column:correlation_id;type:uuid"`
	OccurredAt      time.Time `gorm:"column:occurred_at;not null"`
}
