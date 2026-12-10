package entity

import "time"

// @Entity identity.account_roles
type AccountRole struct {
	TenantID       string    `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	AccountID      string    `gorm:"column:account_id;primaryKey;type:uuid;not null"`
	RoleID         string    `gorm:"column:role_id;primaryKey;type:uuid;not null"`
	AssignmentType string    `gorm:"column:assignment_type;type:text;not null"`
	GrantedBy      *string   `gorm:"column:granted_by;type:uuid"`
	CreatedAt      time.Time `gorm:"column:created_at;not null"`
}
