package impl

import (
	"context"
	"time"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/id"
	"grovehub/libs/core/utils"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"

	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	"grovehub/services/registry/internal/app/repository/workloadgrant"
	"grovehub/services/registry/internal/app/repository/workloadkey"
	repository "grovehub/services/registry/internal/app/repository/workload"
	"grovehub/services/registry/internal/app/services/helpers"
	"grovehub/services/registry/internal/app/services/workload"
	access "grovehub/services/registry/internal/app/services/workload/helpers"
	validator "grovehub/services/registry/internal/app/validators/workload/impl"
)

// @Service
type WorkloadService struct {
	workloads repository.WorkloadRepository
	keys      key.KeyRepository
	grants    grant.GrantRepository
}

func NewWorkloadService(workloads repository.WorkloadRepository, keys key.KeyRepository, grants grant.GrantRepository) workload.WorkloadService {
	return &WorkloadService{workloads: workloads, keys: keys, grants: grants}
}

func (s *WorkloadService) Get(ctx context.Context, workloadID string) (entity.Workload, error) {
	if err := access.Require(ctx, capability.WorkloadRead); err != nil {
		return entity.Workload{}, err
	}
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{WorkloadID: workloadID}}, validator.NewWorkloadValidator().GetRules()); err != nil {
		return entity.Workload{}, err
	}
	value, err := s.workloads.Find(ctx, workloadID)
	return value, helpers.RepositoryError(err)
}

func (s *WorkloadService) Create(ctx context.Context, input dto.CreateInput) (entity.Workload, error) {
	if err := access.Require(ctx, capability.WorkloadCreate); err != nil {
		return entity.Workload{}, err
	}
	request, err := coreannotation.Process(dto.CreateRequest{RequestBody: input}, validator.NewWorkloadValidator().CreateRules())
	if err != nil {
		return entity.Workload{}, err
	}
	input = request.RequestBody
	gid, err := id.NewUUIDv7()
	if err != nil {
		return entity.Workload{}, helpers.RepositoryError(err)
	}
	now := time.Now().UTC()
	value, err := s.workloads.Create(ctx, entity.Workload{
		WorkloadID: gid,
		ProjectID:  input.ProjectID,
		Issuer:     input.Issuer,
		Subject:    input.Subject,
		Status:     status.Disabled,
		Version:    status.InitialVersion,
		CreatedAt:  now,
		UpdatedAt:  now,
	})
	return value, helpers.RepositoryError(err)
}

func (s *WorkloadService) ChangeStatus(ctx context.Context, workloadID string, input dto.StatusInput) (entity.Workload, error) {
	if err := access.Require(ctx, capability.WorkloadStatus); err != nil {
		return entity.Workload{}, err
	}
	request, err := coreannotation.Process(dto.StatusRequest{Params: dto.Params{WorkloadID: workloadID}, RequestBody: input}, validator.NewWorkloadValidator().StatusRules())
	if err != nil {
		return entity.Workload{}, err
	}
	input = request.RequestBody
	value, err := s.workloads.ChangeStatus(ctx, workloadID, input.ExpectedVersion, input.Status)
	return value, helpers.RepositoryError(err)
}

func (s *WorkloadService) RegisterKey(ctx context.Context, workloadID string, input dto.KeyInput) error {
	if err := access.Require(ctx, capability.KeyRegister); err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := coreannotation.Process(dto.GetRequest{Params: dto.Params{WorkloadID: workloadID}}, validator.NewWorkloadValidator().GetRules()); err != nil {
		return err
	}
	input, err := coreannotation.Process(input, validator.NewWorkloadValidator().KeyRules(now))
	if err != nil {
		return err
	}
	publicKey, err := validator.NewWorkloadValidator().DecodePublicKey(input)
	if err != nil {
		return err
	}
	return helpers.RepositoryError(s.keys.Create(ctx, entity.WorkloadKey{
		KeyID:      input.KeyID,
		WorkloadID: workloadID,
		PublicKey:  publicKey,
		ValidFrom:  input.ValidFrom.UTC(),
		ValidUntil: input.ValidUntil.UTC(),
		CreatedAt:  now,
	}))
}

func (s *WorkloadService) RevokeKey(ctx context.Context, workloadID, keyID string) error {
	if err := access.Require(ctx, capability.KeyRevoke); err != nil {
		return err
	}
	if _, err := coreannotation.Process(dto.RevokeKeyRequest{Params: dto.KeyParams{WorkloadID: workloadID, KeyID: keyID}}, validator.NewWorkloadValidator().RevokeKeyRules()); err != nil {
		return err
	}
	return helpers.RepositoryError(s.keys.Revoke(ctx, workloadID, keyID))
}

func (s *WorkloadService) CreateGrant(ctx context.Context, workloadID string, input dto.GrantInput) (string, error) {
	if err := access.Require(ctx, capability.GrantCreate); err != nil {
		return "", err
	}
	request, err := coreannotation.Process(dto.GrantRequest{Params: dto.Params{WorkloadID: workloadID}, RequestBody: input}, validator.NewWorkloadValidator().GrantRules())
	if err != nil {
		return "", err
	}
	input = request.RequestBody
	gid, err := id.NewUUIDv7()
	if err != nil {
		return "", helpers.RepositoryError(err)
	}
	err = s.grants.Create(ctx, entity.WorkloadGrant{
		GrantID:         gid,
		WorkloadID:      workloadID,
		TargetProjectID: utils.OptionalString(input.TargetProjectID),
		TargetTenantID:  utils.OptionalString(input.TargetTenantID),
		Scope:           input.Scope,
		Capability:      input.Capability,
		AllowDelegation: input.AllowDelegation,
		CreatedAt:       time.Now().UTC(),
	})
	if err != nil {
		return "", helpers.RepositoryError(err)
	}
	return gid, nil
}

func (s *WorkloadService) RevokeGrant(ctx context.Context, workloadID, grantID string) error {
	if err := access.Require(ctx, capability.GrantRevoke); err != nil {
		return err
	}
	if _, err := coreannotation.Process(dto.RevokeGrantRequest{Params: dto.GrantParams{WorkloadID: workloadID, GrantID: grantID}}, validator.NewWorkloadValidator().RevokeGrantRules()); err != nil {
		return err
	}
	return helpers.RepositoryError(s.grants.Revoke(ctx, workloadID, grantID))
}
