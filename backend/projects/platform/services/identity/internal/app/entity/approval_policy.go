package entity

import (
	"time"

	"grovehub/services/identity/internal/app/constants/approval"
)

// @Entity identity.approval_policies
type ApprovalPolicy struct {
	PolicyID    string               `gorm:"column:policy_id;primaryKey;type:uuid;not null"`
	TenantID    string               `gorm:"column:tenant_id;type:text;not null"`
	RequestType approval.RequestType `gorm:"column:request_type;type:text;not null"`
	Version     int64                `gorm:"column:version;not null"`
	Active      bool                 `gorm:"column:active;not null"`
	CreatedBy   string               `gorm:"column:created_by;type:uuid;not null"`
	CreatedAt   time.Time            `gorm:"column:created_at;not null"`
}
