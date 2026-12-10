package entity

import (
	"time"

	"grovehub/services/identity/internal/app/constants/approval"
)

// @Entity identity.approval_decisions
type ApprovalDecision struct {
	TenantID    string            `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	RequestID   string            `gorm:"column:request_id;primaryKey;type:uuid;not null"`
	RequesterID string            `gorm:"column:requester_id;type:uuid;not null"`
	StepNumber  int               `gorm:"column:step_number;primaryKey;not null"`
	ReviewerID  string            `gorm:"column:reviewer_id;type:uuid;not null"`
	Decision    approval.Decision `gorm:"column:decision;type:text;not null"`
	Comment     string            `gorm:"column:comment;type:text;not null"`
	CreatedAt   time.Time         `gorm:"column:created_at;not null"`
}
