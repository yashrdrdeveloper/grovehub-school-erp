package entity

import "time"

// @Entity integration.mail_deliveries
type MailDelivery struct {
	TenantID    string     `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	DeliveryID  string     `gorm:"column:delivery_id;primaryKey;type:uuid;not null"`
	RequestHash string     `gorm:"column:request_hash;type:char(64);not null"`
	State       string     `gorm:"column:state;type:text;not null"`
	ReservedAt  time.Time  `gorm:"column:reserved_at;not null"`
	AcceptedAt  *time.Time `gorm:"column:accepted_at"`
}
