package entity

import (
	"time"

	authenticationconstants "grovehub/services/identity/internal/app/constants/authentication"
)

// @Entity identity.password_tokens
type PasswordToken struct {
	TokenHash         string                               `gorm:"column:token_hash;primaryKey;type:char(64);not null" json:"-"`
	AccountID         string                               `gorm:"column:account_id;type:uuid;not null"`
	Purpose           authenticationconstants.TokenPurpose `gorm:"column:purpose;not null"`
	ExpiresAt         time.Time                            `gorm:"column:expires_at;not null"`
	SessionGeneration int64                                `gorm:"column:session_generation;not null"`
	AccountVersion    *int64                               `gorm:"column:account_version"`
	Attempts          int                                  `gorm:"column:attempts;not null;default:0"`
	UsedAt            *time.Time                           `gorm:"column:used_at"`
	CreatedAt         time.Time                            `gorm:"column:created_at;not null"`
}
