package constants

import "time"

const (
	MaxBodyBytes   = 64 * 1024
	RequestTimeout = 5 * time.Second
	ProjectIDParam = "projectId"
	TenantIDParam  = "tenantId"
)
