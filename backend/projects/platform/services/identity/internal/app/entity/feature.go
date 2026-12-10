package entity

import "time"

// @Entity identity.features
type Feature struct {
	FeatureID   string    `gorm:"column:feature_id;primaryKey;type:uuid;not null"`
	Code        string    `gorm:"column:code;type:text;not null"`
	Module      string    `gorm:"column:module;type:text;not null"`
	Name        string    `gorm:"column:name;type:text;not null"`
	Description string    `gorm:"column:description;type:text;not null"`
	ProjectID   *string   `gorm:"column:project_id;type:uuid"`
	Active      bool      `gorm:"column:active;not null"`
	Version     int64     `gorm:"column:version;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null"`
}
