package entity

import "time"

// @Entity integration.oauth_states
type OAuthState struct {
	ProjectID         *string   `gorm:"column:project_id;type:uuid"`
	SessionGeneration int64     `gorm:"column:session_generation;not null"`
	Hash              string    `gorm:"column:hash;primaryKey"`
	ConnectionID      string    `gorm:"column:connection_id;type:uuid;not null"`
	ExpiresAt         time.Time `gorm:"column:expires_at;not null"`
}

// @Entity integration.oauth_credentials
type OAuthCredential struct {
	ConnectionID string    `gorm:"column:connection_id;type:uuid;primaryKey"`
	Ciphertext   []byte    `gorm:"column:ciphertext;not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null"`
}
