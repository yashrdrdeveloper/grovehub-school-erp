package entity

// @Entity identity.role_personas
type RolePersona struct {
	TenantID    string `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	RoleID      string `gorm:"column:role_id;primaryKey;type:uuid;not null"`
	PersonaCode string `gorm:"column:persona_code;primaryKey;type:text;not null"`
}
