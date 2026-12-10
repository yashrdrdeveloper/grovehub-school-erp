package entity

import (
	"encoding/json"
	"time"
)

// @Entity identity.approval_policy_receipts
type ApprovalPolicyReceipt struct {
	ReceiptID   string          `gorm:"column:receipt_id;primaryKey;type:uuid;not null"`
	TenantID    string          `gorm:"column:tenant_id;type:text;not null"`
	OperatorID  string          `gorm:"column:operator_id;type:uuid;not null"`
	AuthorID    string          `gorm:"column:author_id;type:uuid;not null"`
	InputSHA256 string          `gorm:"column:input_sha256;type:text;not null"`
	Result      json.RawMessage `gorm:"column:result;type:jsonb;not null"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null"`
}
