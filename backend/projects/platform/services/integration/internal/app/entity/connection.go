package entity

import "time"

// @Entity integration.connections
type Connection struct {
	ID             string     `gorm:"column:id;type:uuid;primaryKey"`
	TenantID       string     `gorm:"column:tenant_id;type:uuid;not null"`
	OwnerGID       string     `gorm:"column:owner_gid;type:uuid;not null"`
	Provider       string     `gorm:"column:provider;type:text;not null"`
	ExternalID     *string    `gorm:"column:external_id;type:text"`
	CredentialRef  *string    `gorm:"column:credential_ref;type:text"`
	Status         string     `gorm:"column:status;type:text;not null"`
	LastTestedAt   *time.Time `gorm:"column:last_tested_at"`
	LastTestStatus *string    `gorm:"column:last_test_status;type:text"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null"`
}
