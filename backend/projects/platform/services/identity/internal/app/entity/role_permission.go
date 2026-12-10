package entity

import "time"

// @Entity identity.role_permissions
type RolePermission struct {
	TenantID     string    `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	RoleID       string    `gorm:"column:role_id;primaryKey;type:uuid;not null"`
	PermissionID string    `gorm:"column:permission_id;primaryKey;type:uuid;not null"`
	GrantedBy    *string   `gorm:"column:granted_by;type:uuid"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
}
