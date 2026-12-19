package entity

import "time"

// @Entity identity.sessions
type Session struct {
	SessionID         string     `gorm:"column:session_id;primaryKey;type:uuid" json:"sessionId"`
	SessionGeneration int64      `gorm:"column:session_generation;not null" json:"-"`
	AccountID         string     `gorm:"column:account_id;type:uuid;not null" json:"-"`
	TenantID          *string    `gorm:"column:tenant_id;type:text" json:"-"`
	AccessHash        string     `gorm:"column:access_hash;type:char(64);not null" json:"-"`
	RefreshHash       string     `gorm:"column:refresh_hash;type:char(64);not null" json:"-"`
	AccessExpiresAt   time.Time  `gorm:"column:access_expires_at;not null" json:"-"`
	RefreshExpiresAt  time.Time  `gorm:"column:refresh_expires_at;not null" json:"expiresAt"`
	ReauthenticatedAt *time.Time `gorm:"column:reauthenticated_at" json:"-"`
	UserAgent         *string    `gorm:"column:user_agent;type:text" json:"-"`
	LastActiveAt      *time.Time `gorm:"column:last_active_at" json:"lastActiveAt,omitempty"`
	RevokedAt         *time.Time `gorm:"column:revoked_at" json:"-"`
	CreatedAt         time.Time  `gorm:"column:created_at;not null" json:"createdAt"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;not null" json:"-"`
}
