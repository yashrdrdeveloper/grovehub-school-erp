package entity

// @Entity identity.approval_request_steps
type ApprovalRequestStep struct {
	TenantID               string  `gorm:"column:tenant_id;primaryKey;type:text;not null"`
	RequestID              string  `gorm:"column:request_id;primaryKey;type:uuid;not null"`
	StepNumber             int     `gorm:"column:step_number;primaryKey;not null"`
	RequiredPermissionCode string  `gorm:"column:required_permission_code;type:text;not null"`
	RequiredRoleID         *string `gorm:"column:required_role_id;type:uuid"`
}
