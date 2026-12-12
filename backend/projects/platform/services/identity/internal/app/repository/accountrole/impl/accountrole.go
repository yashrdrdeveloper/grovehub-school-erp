package impl

import (
	"context"
	"encoding/json"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	coredatabase "grovehub/libs/core/database"
	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/accountrole"
	queries "grovehub/services/identity/internal/app/repository/accountrole/constants/query"
)

type Repository struct {
	db *gorm.DB
}

var _ accountrole.Repository = (*Repository)(nil)
var _ accountrole.ProvisioningRepository = (*Repository)(nil)
var _ accountrole.AdministratorCounter = (*Repository)(nil)

func New(db *gorm.DB) accountrole.Repository {
	return &Repository{db: db}
}

func NewProvisioningRepository(db *gorm.DB) accountrole.ProvisioningRepository {
	return &Repository{db: db}
}

func NewAssignmentWriter(db *gorm.DB) accountrole.AssignmentWriter { return &Repository{db: db} }

func NewTenantCounter(db *gorm.DB) accountrole.TenantCounter { return &Repository{db: db} }

func NewAssignmentReader(db *gorm.DB) accountrole.AssignmentReader { return &Repository{db: db} }

func NewRoleAssignmentCounter(db *gorm.DB) accountrole.RoleAssignmentCounter {
	return &Repository{db: db}
}

func NewAdministratorCounter(db *gorm.DB) accountrole.AdministratorCounter {
	return &Repository{db: db}
}

func (repository *Repository) CreatePrimary(ctx context.Context, value entity.AccountRole) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return coredatabase.ErrMissingDatabase
	}
	return coredatabase.TransactionDB(ctx, repository.db).Exec(queries.InsertPrimaryAssignment, value.TenantID, value.AccountID, value.RoleID, value.GrantedBy).Error
}

func (repository *Repository) CreateSecondary(ctx context.Context, value entity.AccountRole) error {
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return coredatabase.ErrMissingDatabase
	}
	return coredatabase.TransactionDB(ctx, repository.db).Exec(queries.InsertSecondaryAssignment, value.TenantID, value.AccountID, value.RoleID, value.GrantedBy).Error
}

type assignmentRow struct {
	AccountID     string
	Status        domainconstants.AccountStatus
	Version       int64
	PrimaryRoleID string
	SecondaryJSON string
}

type candidateRow struct {
	RoleID    string
	Status    domainconstants.RoleStatus
	Version   int64
	CodesJSON string
}

func (repository *Repository) Find(ctx context.Context, tenantID string, accountID string) (accountrole.Assignment, error) {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return accountrole.Assignment{}, accountrole.ErrScopeRequired
	}
	id, err := uuid.Parse(accountID)
	if err != nil || id == uuid.Nil {
		return accountrole.Assignment{}, accountrole.ErrNotFound
	}
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return accountrole.Assignment{}, coredatabase.ErrMissingDatabase
	}
	var row assignmentRow
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.FindAssignment, tenantID, id.String()).Scan(&row)
	if result.Error != nil {
		return accountrole.Assignment{}, result.Error
	}
	if result.RowsAffected != 1 || utils.IsNotEqual(row.AccountID, id.String()) {
		return accountrole.Assignment{}, accountrole.ErrNotFound
	}
	assignment := accountrole.Assignment{AccountID: row.AccountID, Status: row.Status, Version: row.Version, PrimaryRoleID: row.PrimaryRoleID}
	if err := json.Unmarshal([]byte(row.SecondaryJSON), &assignment.SecondaryRoleIDs); err != nil {
		return accountrole.Assignment{}, err
	}
	return assignment, nil
}

func (repository *Repository) Candidates(ctx context.Context, tenantID string, roleIDs []string) ([]accountrole.Candidate, error) {
	if utils.IsEmpty(strings.TrimSpace(tenantID)) || utils.IsNotEqual(strings.TrimSpace(tenantID), tenantID) {
		return nil, accountrole.ErrScopeRequired
	}
	if utils.IsNull(ctx) || utils.IsNull(repository) || utils.IsNull(repository.db) {
		return nil, coredatabase.ErrMissingDatabase
	}
	if utils.IsEmpty(roleIDs) {
		return []accountrole.Candidate{}, nil
	}
	var rows []candidateRow
	result := coredatabase.TransactionDB(ctx, repository.db).Raw(queries.FindCandidates, tenantID, roleIDs).Scan(&rows)
	if result.Error != nil {
		return nil, result.Error
	}
	if utils.IsNotEqual(len(rows), len(roleIDs)) {
		return nil, accountrole.ErrNotFound
	}
	candidates := make([]accountrole.Candidate, 0, len(rows))
	for _, row := range rows {
		candidate := accountrole.Candidate{RoleID: row.RoleID, Status: row.Status, Version: row.Version}
		if err := json.Unmarshal([]byte(row.CodesJSON), &candidate.Codes); err != nil {
			return nil, err
		}
		candidates = append(candidates, candidate)
	}
	return candidates, nil
}
