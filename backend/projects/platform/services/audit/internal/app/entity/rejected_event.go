package entity

import "time"

// @Entity audit.rejected_events
type RejectedEvent struct {
	Fingerprint  string    `gorm:"column:fingerprint;type:char(64);primaryKey;not null"`
	EventType    string    `gorm:"column:event_type;not null"`
	Reason       string    `gorm:"column:reason;not null"`
	PayloadBytes int64     `gorm:"column:payload_bytes;not null"`
	ObservedAt   time.Time `gorm:"column:observed_at;not null"`
}
