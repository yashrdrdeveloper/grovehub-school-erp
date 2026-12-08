package entity

import "time"

// WebhookSubscription stores provider connectivity, never mailbox messages.
// @Entity integration.webhook_subscriptions
type WebhookSubscription struct {
	ID           string     `gorm:"column:id;type:uuid;primaryKey"`
	ConnectionID string     `gorm:"column:connection_id;type:uuid;not null"`
	Resource     string     `gorm:"column:resource;type:text;not null"`
	ExternalID   string     `gorm:"column:external_id;type:text;not null"`
	Status       string     `gorm:"column:status;type:text;not null"`
	ExpiresAt    *time.Time `gorm:"column:expires_at"`
}
