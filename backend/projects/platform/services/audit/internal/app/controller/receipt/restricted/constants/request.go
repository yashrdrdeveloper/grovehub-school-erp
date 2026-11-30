package constants

import "time"

const (
	RequestTimeout = 5 * time.Second
	MaxBodyBytes   = 64 * 1024
	ProjectParam   = "projectId"
	TenantParam    = "tenantId"
)
