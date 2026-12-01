package entity

import "time"

// @Entity audit.project_activities
type ProjectActivity struct {
	ProjectID     string    `gorm:"primaryKey;type:uuid"`
	EventID       string    `gorm:"primaryKey;type:uuid"`
	WorkloadID    string    `gorm:"type:uuid"`
	ActorID       string    `gorm:"type:uuid"`
	ResourceID    string    `gorm:"type:uuid"`
	Operation     string
	OccurredAt    time.Time
	CorrelationID *string   `gorm:"type:uuid"`
}
