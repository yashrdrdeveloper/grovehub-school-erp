package entity

import (
	"time"

	"grovehub/services/identity/internal/app/constants/domain"
)

// @Entity identity.roles
type Role struct {
	RoleID         string            `gorm:"column:role_id;primaryKey;type:uuid"`
	TenantID       string            `gorm:"column:tenant_id;not null"`
	Name           string            `gorm:"column:name;type:text;not null"`
	NormalizedName string            `gorm:"column:normalized_name;type:text;not null"`
	Description    string            `gorm:"column:description;type:text;not null"`
	Status         domain.RoleStatus `gorm:"column:status;not null"`
	SearchDetails  string            `gorm:"column:search_details;type:text;not null"`
	Version        int64             `gorm:"column:version;not null"`
	CreatedBy      *string           `gorm:"column:created_by;type:uuid"`
	UpdatedBy      *string           `gorm:"column:updated_by;type:uuid"`
	CreatedAt      time.Time         `gorm:"column:created_at;not null"`
	UpdatedAt      time.Time         `gorm:"column:updated_at;not null"`
}
