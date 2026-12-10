package entity

import "time"

// @Entity identity.project_permission_provision_receipts
type ProjectPermissionProvisionReceipt struct {
	TenantID         string    `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	PermissionID     string    `gorm:"column:permission_id;primaryKey;type:uuid;not null"`
	ProjectID        string    `gorm:"column:project_id;type:uuid;not null"`
	AccountID        string    `gorm:"column:account_id;type:uuid;not null"`
	RoleID           string    `gorm:"column:role_id;type:uuid;not null"`
	WorkloadID       string    `gorm:"column:workload_id;type:uuid;not null"`
	AccountVersion   int64     `gorm:"column:account_version;not null"`
	TenantGeneration int64     `gorm:"column:tenant_generation;not null"`
	CreatedAt        time.Time `gorm:"column:created_at;not null"`
}
