package impl

import (
	"context"
	"strings"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	"grovehub/services/identity/internal/app/services/authorization/helpers"
	"grovehub/services/identity/internal/app/services/capability/readmodel"
)

type Reader struct {
	catalog permission.TenantCatalogLister
}

var _ capability.Reader = (*Reader)(nil)

func New(catalog permission.TenantCatalogLister) capability.Reader {
	return &Reader{catalog: catalog}
}

func (reader *Reader) Available(ctx context.Context, tenantID string) ([]capability.Entry, error) {
	if utils.IsNull(ctx) || utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return nil, authority.ErrScopeRequired
	}
	if utils.IsNull(reader) || utils.IsNull(reader.catalog) {
		return nil, coredatabase.ErrMissingDatabase
	}
	projectID, err := ownership.Project(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := reader.catalog.AvailableForTenant(ctx, tenantID, projectID)
	if err != nil {
		return nil, err
	}
	entries := make([]capability.Entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, capability.Entry{Name: row.Name, ProjectID: row.ProjectID, Code: row.Code, Feature: row.Feature})
	}
	return entries, nil
}
