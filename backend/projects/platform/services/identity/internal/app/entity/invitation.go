package entity

import "time"

// @Entity identity.invitations
type Invitation struct {
	ID                string     `gorm:"column:id;primaryKey;type:uuid"`
	AccountID         string     `gorm:"column:account_id;type:uuid;not null"`
	Email             string     `gorm:"column:email;not null"`
	Purpose           string     `gorm:"column:purpose;not null"`
	Ciphertext        []byte     `gorm:"column:ciphertext;type:bytea;not null" json:"-"`
	Nonce             []byte     `gorm:"column:nonce;type:bytea;not null" json:"-"`
	Attempts          int        `gorm:"column:attempts;not null;default:0"`
	NextAttemptAt     time.Time  `gorm:"column:next_attempt_at;not null"`
	LeaseUntil        *time.Time `gorm:"column:lease_until"`
	SentAt            *time.Time `gorm:"column:sent_at"`
	SuppressedAt      *time.Time `gorm:"column:suppressed_at"`
	SuppressionReason *string    `gorm:"column:suppression_reason"`
	CreatedAt         time.Time  `gorm:"column:created_at;not null"`
}
