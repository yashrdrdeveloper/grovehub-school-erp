package impl

import "grovehub/services/registry/internal/app/mappers/tenant"

type TenantMapper struct{}

var _ tenant.Mapper = (*TenantMapper)(nil)

func NewTenantMapper() tenant.Mapper {
	return &TenantMapper{}
}
