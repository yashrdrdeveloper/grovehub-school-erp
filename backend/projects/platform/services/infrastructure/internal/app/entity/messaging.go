package entity

import (
	"encoding/json"
	"time"

	"grovehub/services/infrastructure/internal/app/constants/domain"
)

// Messaging is the durable event delivery state, not a chat message.
// @Entity infrastructure.messaging
type Messaging struct {
	ScopeLevel    string                 `gorm:"column:scope_level;primaryKey;type:text"`
	ProjectID     string                 `gorm:"column:project_id;primaryKey;type:text"`
	TenantID      string                 `gorm:"column:tenant_id;primaryKey;type:text"`
	EventID       string                 `gorm:"column:event_id;primaryKey;type:text"`
	Topic         string                 `gorm:"column:topic;not null"`
	Payload       []byte                 `gorm:"column:payload;not null"`
	Metadata      json.RawMessage        `gorm:"column:metadata;type:jsonb;not null"`
	Status        domain.MessagingStatus `gorm:"column:status;not null"`
	Attempts      int                    `gorm:"column:attempts;not null"`
	NextAttemptAt time.Time              `gorm:"column:next_attempt_at;not null"`
	LeaseUntil    *time.Time             `gorm:"column:lease_until"`
	CreatedAt     time.Time              `gorm:"column:created_at;not null"`
	PublishedAt   *time.Time             `gorm:"column:published_at"`
}
