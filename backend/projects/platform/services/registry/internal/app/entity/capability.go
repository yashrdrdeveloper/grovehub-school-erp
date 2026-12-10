package entity

// @Entity registry.capabilities
type Capability struct {
	Code                   string  `gorm:"column:code;primaryKey;type:text;not null"`
	Scope                  string  `gorm:"column:scope;primaryKey;type:text;not null"`
	RegisteredByWorkloadID *string `gorm:"column:registered_by_workload_id;type:uuid"`
}
