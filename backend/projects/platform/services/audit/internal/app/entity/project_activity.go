package entity

import "time"

// @Entity audit.project_activities
type ProjectActivity struct {
	ProjectID     string    `gorm:"column:project_id;type:uuid;primaryKey;not null"`
	EventID       string    `gorm:"column:event_id;type:uuid;primaryKey;not null"`
	WorkloadID    string    `gorm:"column:workload_id;type:uuid;not null"`
	ActorID       string    `gorm:"column:actor_id;type:uuid;not null"`
	ResourceID    string    `gorm:"column:resource_id;type:uuid;not null"`
	Operation     string    `gorm:"column:operation;type:varchar(128);not null"`
	OccurredAt    time.Time `gorm:"column:occurred_at;not null"`
	CorrelationID *string   `gorm:"column:correlation_id;type:uuid"`
}
