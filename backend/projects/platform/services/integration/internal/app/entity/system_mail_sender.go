package entity

import "time"

// @Entity integration.system_mail_senders
type SystemMailSender struct {
	TenantID     string    `gorm:"column:tenant_id;primaryKey;type:uuid;not null"`
	ConnectionID string    `gorm:"column:connection_id;type:uuid;not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null"`
}
