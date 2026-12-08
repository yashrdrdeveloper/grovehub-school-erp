package entity

import "time"

// @Entity identity.password_credentials
type PasswordCredential struct {
	AccountID         string    `gorm:"column:account_id;primaryKey;type:uuid"`
	PasswordHash      string    `gorm:"column:password_hash;type:text;not null" json:"-"`
	PasswordChangedAt time.Time `gorm:"column:password_changed_at;not null"`
	Version           int64     `gorm:"column:version;not null"`
	CreatedAt         time.Time `gorm:"column:created_at;not null"`
	UpdatedAt         time.Time `gorm:"column:updated_at;not null"`
}
