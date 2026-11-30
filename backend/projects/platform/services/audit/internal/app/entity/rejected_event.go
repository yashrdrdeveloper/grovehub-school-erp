package entity

import "time"

// @Entity audit.rejected_events
type RejectedEvent struct {
	Fingerprint  string    `gorm:"primaryKey;type:char(64)"`
	EventType    string
	Reason       string
	PayloadBytes int64
	ObservedAt   time.Time
}
