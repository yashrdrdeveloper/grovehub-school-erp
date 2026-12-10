package entity

import "time"

// @Entity identity.tenant_features
type TenantFeature struct {
	TenantID  string    `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	FeatureID string    `gorm:"column:feature_id;primaryKey;type:uuid;not null"`
	Enabled   bool      `gorm:"column:enabled;not null"`
	Version   int64     `gorm:"column:version;not null"`
	UpdatedBy *string   `gorm:"column:updated_by;type:uuid"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
}
