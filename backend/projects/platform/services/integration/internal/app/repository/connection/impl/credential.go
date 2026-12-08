package impl

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"grovehub/libs/platform/scope"
	authorizationconstants "grovehub/services/integration/internal/app/constants/authorization"
	"grovehub/services/integration/internal/app/entity"
	integrationrepository "grovehub/services/integration/internal/app/repository/connection"
	"grovehub/services/integration/internal/app/repository/connection/constants"
	"time"
)

func (r *ConnectionRepository) SaveOAuthState(ctx context.Context, state entity.OAuthState) error {
	entry, err := r.GetByID(ctx, state.ConnectionID)
	if err != nil {
		return err
	}
	if err := checkOwner(ctx, entry.TenantID, false); err != nil {
		return err
	}
	if execution, ok := scope.From(ctx); ok && (state.ProjectID == nil || *state.ProjectID != execution.Target.ProjectID) {
		return integrationrepository.ErrOAuthStateInvalid
	}
	return r.db.WithContext(ctx).Create(&state).Error
}

func (r *ConnectionRepository) ConsumeOAuthState(ctx context.Context, hash string, now time.Time) (entity.OAuthState, error) {
	var state entity.OAuthState
	query := r.db.WithContext(ctx).Clauses(clause.Returning{}).
		Where(constants.ValidOAuthState, hash, now)
	if execution, ok := scope.From(ctx); ok {
		if scope.ValidateExecution(execution) != nil || execution.Target.Level != scope.Project ||
			execution.Capability != authorizationconstants.OAuthCallbackCapability || execution.PrincipalType != scope.Workload ||
			execution.CallerProjectID != execution.Target.ProjectID {
			return entity.OAuthState{}, integrationrepository.ErrOAuthStateInvalid
		}
		query = query.Where(constants.ProjectScope, execution.Target.ProjectID)
	}
	err := query.Delete(&state).Error
	if err != nil {
		return entity.OAuthState{}, err
	}
	if state.Hash == "" {
		return entity.OAuthState{}, integrationrepository.ErrOAuthStateInvalid
	}
	return state, nil
}

func (r *ConnectionRepository) Credential(ctx context.Context, connectionID string) ([]byte, error) {
	entry, err := r.GetByID(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if err := checkOwner(ctx, entry.TenantID, false); err != nil {
		return nil, err
	}
	var credential entity.OAuthCredential
	err = r.db.WithContext(ctx).Where(constants.RelatedConnection, connectionID).Take(&credential).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, integrationrepository.ErrConnectionNotFound
	}
	return credential.Ciphertext, err
}

func (r *ConnectionRepository) UpdateCredential(ctx context.Context, connectionID string, ciphertext []byte) error {
	entry, err := r.GetByID(ctx, connectionID)
	if err != nil {
		return err
	}
	if err := checkOwner(ctx, entry.TenantID, false); err != nil {
		return err
	}
	result := r.db.WithContext(ctx).Model(&entity.OAuthCredential{}).Where(constants.RelatedConnection, connectionID).
		Updates(map[string]any{"ciphertext": ciphertext, "updated_at": time.Now().UTC()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return integrationrepository.ErrConnectionNotFound
	}
	return nil
}
