package entity

// @Entity identity.approval_policy_steps
type ApprovalPolicyStep struct {
	TenantID               string  `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	PolicyID               string  `gorm:"column:policy_id;primaryKey;type:uuid;not null"`
	StepNumber             int     `gorm:"column:step_number;primaryKey;not null"`
	RequiredPermissionCode string  `gorm:"column:required_permission_code;type:text;not null"`
	RequiredRoleID         *string `gorm:"column:required_role_id;type:uuid"`
}
