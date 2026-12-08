package entity

import "time"

// @Entity integration.oauth_credentials
type OAuthCredential struct {
	ConnectionID string    `gorm:"column:connection_id;type:uuid;primaryKey"`
	Ciphertext   []byte    `gorm:"column:ciphertext;type:bytea;not null" json:"-"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null"`
}
