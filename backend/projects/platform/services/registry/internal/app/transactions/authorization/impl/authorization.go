package impl

import (
	"context"

	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	client "grovehub/services/registry/client/authorization"
	"grovehub/services/registry/internal/app/services/authorization/readmodel"
	"grovehub/services/registry/internal/app/transactions/authorization/constants/query"
)

type ReadModel struct{ db *gorm.DB }

var _ readmodel.Reader = (*ReadModel)(nil)

func New(db *gorm.DB) readmodel.Reader { return &ReadModel{db: db} }

func (model *ReadModel) Resolve(ctx context.Context, keyID string, target scope.Target, capability string, allowInactiveTarget bool) (readmodel.Credential, error) {
	if utils.IsNull(ctx) || utils.IsNull(model) || utils.IsNull(model.db) {
		return readmodel.Credential{}, coredatabase.ErrMissingDatabase
	}
	var value readmodel.Credential
	result := coredatabase.TransactionDB(ctx, model.db).Raw(query.Resolve, keyID, target.Level, capability, target.ProjectID, target.TenantID, allowInactiveTarget).Scan(&value)
	if result.Error != nil {
		return readmodel.Credential{}, result.Error
	}
	if result.RowsAffected != 1 {
		return readmodel.Credential{}, readmodel.ErrNotFound
	}
	return value, nil
}

func (model *ReadModel) TenantState(ctx context.Context, projectID, tenantID string) (client.TenantState, error) {
	if utils.IsNull(ctx) || utils.IsNull(model) || utils.IsNull(model.db) {
		return client.TenantState{}, coredatabase.ErrMissingDatabase
	}
	var value client.TenantState
	result := coredatabase.TransactionDB(ctx, model.db).Raw(query.TenantState, projectID, tenantID).Scan(&value)
	if result.Error != nil {
		return client.TenantState{}, result.Error
	}
	if result.RowsAffected != 1 || value.SessionGeneration < 1 {
		return client.TenantState{}, readmodel.ErrNotFound
	}
	return value, nil
}

func (model *ReadModel) TenantStateByTenant(ctx context.Context, tenantID string) (session.TenantState, error) {
	if utils.IsNull(ctx) || utils.IsNull(model) || utils.IsNull(model.db) {
		return session.TenantState{}, coredatabase.ErrMissingDatabase
	}
	var value session.TenantState
	result := coredatabase.TransactionDB(ctx, model.db).Raw(query.TenantStateByTenant, tenantID).Scan(&value)
	if result.Error != nil {
		return session.TenantState{}, result.Error
	}
	if result.RowsAffected != 1 || value.Generation < 1 {
		return session.TenantState{}, readmodel.ErrNotFound
	}
	return value, nil
}

func NewTenantStateLookup(db *gorm.DB) session.TenantStateLookup {
	reader := New(db)
	return func(ctx context.Context, tenantID string) (session.TenantState, error) {
		if db == nil || ctx == nil || ctx.Err() != nil || utils.ValidateUUID(tenantID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}
		state, err := reader.TenantStateByTenant(ctx, tenantID)
		if err != nil || state.Generation < 1 || utils.ValidateUUID(state.ProjectID) != nil {
			return session.TenantState{}, session.ErrTenantDenied
		}
		return state, nil
	}
}
