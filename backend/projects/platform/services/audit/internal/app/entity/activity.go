package entity

import (
	"encoding/json"
	"time"
)

// @Entity audit.activities
type Activity struct {
	ProjectID        string          `gorm:"column:project_id;type:uuid;primaryKey;not null" json:"-"`
	AuditID          string          `gorm:"column:audit_id;primaryKey;type:uuid;not null" json:"auditId"`
	SourceEventID    string          `gorm:"column:source_event_id;type:uuid;not null" json:"sourceEventId"`
	TenantID         string          `gorm:"column:tenant_id;type:text;not null" json:"-"`
	AssetType        string          `gorm:"column:asset_type;not null" json:"assetType"`
	AssetID          string          `gorm:"column:asset_id;type:uuid;not null" json:"assetId"`
	AuditType        string          `gorm:"column:audit_type;not null" json:"auditType"`
	Operation        string          `gorm:"column:operation;not null" json:"operation"`
	Source           string          `gorm:"column:source;not null" json:"source"`
	OccurrenceID     *string         `gorm:"column:occurrence_id;type:uuid" json:"occurrenceId,omitempty"`
	AssetVersion     int64           `gorm:"column:asset_version;not null" json:"assetVersion"`
	ActorID          *string         `gorm:"column:actor_id;type:uuid" json:"actorId,omitempty"`
	SubjectAccountID *string         `gorm:"column:subject_account_id;type:uuid" json:"subjectAccountId,omitempty"`
	PersonID         *string         `gorm:"column:person_id;type:uuid" json:"personId,omitempty"`
	Data             json.RawMessage `gorm:"column:data;type:jsonb;not null" json:"data"`
	SemanticHash     string          `gorm:"column:semantic_hash;type:char(64);not null" json:"-"`
	OccurredAt       time.Time       `gorm:"column:occurred_at;not null" json:"occurredAt"`
	IngestedAt       time.Time       `gorm:"column:ingested_at;not null" json:"ingestedAt"`
}
