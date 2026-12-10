package entity

import "time"

// @Entity identity.permissions
type Permission struct {
	PermissionID string    `gorm:"column:permission_id;primaryKey;type:uuid;not null"`
	Code         string    `gorm:"column:code;type:text;not null"`
	Module       string    `gorm:"column:module;type:text;not null"`
	Name         string    `gorm:"column:name;type:text;not null"`
	Description  string    `gorm:"column:description;type:text;not null"`
	ProjectID    *string   `gorm:"column:project_id;type:uuid"`
	FeatureID    *string   `gorm:"column:feature_id;type:uuid"`
	Active       bool      `gorm:"column:active;not null"`
	Version      int64     `gorm:"column:version;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null"`
}
