package entity

import "time"

// @Entity identity.registration_receipts
type RegistrationReceipt struct {
	TenantID       string    `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	ActorID        string    `gorm:"column:actor_id;primaryKey;type:uuid;not null"`
	IdempotencyKey string    `gorm:"column:idempotency_key;primaryKey;type:text;not null"`
	RequestSHA256  string    `gorm:"column:request_sha256;type:text;not null"`
	AccountID      string    `gorm:"column:account_id;type:uuid;not null"`
	EventID        string    `gorm:"column:event_id;type:uuid;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;not null"`
}
