package entity

import (
	"encoding/json"
	"time"

	"grovehub/services/identity/internal/app/constants/approval"
)

// @Entity identity.approval_requests
type ApprovalRequest struct {
	RequestID      string               `gorm:"column:request_id;primaryKey;type:uuid"`
	TenantID       string               `gorm:"column:tenant_id;type:text;not null"`
	PolicyID       string               `gorm:"column:policy_id;type:uuid;not null"`
	RequesterID    string               `gorm:"column:requester_id;type:uuid;not null"`
	RequestType    approval.RequestType `gorm:"column:request_type;type:text;not null"`
	Payload        json.RawMessage      `gorm:"column:payload;type:jsonb;not null"`
	PayloadSHA256  string               `gorm:"column:payload_sha256;type:text;not null"`
	Reason         string               `gorm:"column:reason;type:text;not null"`
	IdempotencyKey string               `gorm:"column:idempotency_key;type:text;not null"`
	Status         approval.Status      `gorm:"column:status;type:text;not null"`
	CurrentStep    int                  `gorm:"column:current_step;type:integer;not null"`
	StepCount      int                  `gorm:"column:step_count;type:integer;not null"`
	Version        int64                `gorm:"column:version;type:bigint;not null"`
	ExpiresAt      time.Time            `gorm:"column:expires_at;not null"`
	CreatedAt      time.Time            `gorm:"column:created_at;not null"`
	UpdatedAt      time.Time            `gorm:"column:updated_at;not null"`
}
