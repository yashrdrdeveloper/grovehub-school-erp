package entity

import "time"

// @Entity integration.oauth_states
type OAuthState struct {
	ProjectID         *string   `gorm:"column:project_id;type:uuid"`
	SessionGeneration int64     `gorm:"column:session_generation;not null"`
	Hash              string    `gorm:"column:hash;type:text;primaryKey" json:"-"`
	ConnectionID      string    `gorm:"column:connection_id;type:uuid;not null"`
	ExpiresAt         time.Time `gorm:"column:expires_at;not null"`
}
