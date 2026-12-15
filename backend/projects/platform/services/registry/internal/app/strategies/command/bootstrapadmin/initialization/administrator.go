package initialization

import (
	"context"
	"errors"
	errorconstants "grovehub/services/registry/internal/app/constants/error"
	"time"

	coredatabase "grovehub/libs/core/database"
	workloadrepo "grovehub/services/registry/internal/app/repository/workload/impl"
	grantrepo "grovehub/services/registry/internal/app/repository/workloadgrant/impl"
	keyrepo "grovehub/services/registry/internal/app/repository/workloadkey/impl"

	"gorm.io/gorm"

	coreannotation "grovehub/libs/core/annotation"
	"grovehub/libs/core/id"
	"grovehub/libs/platform/scope"
	capability "grovehub/services/registry/internal/app/constants/authorization"
	status "grovehub/services/registry/internal/app/constants/domain"

	dto "grovehub/services/registry/internal/app/dto/workload"
	"grovehub/services/registry/internal/app/entity"
	validator "grovehub/services/registry/internal/app/validators/workload/impl"
)

var ErrAlreadyInitialized = errors.New(errorconstants.RegistryWorkloadsAlreadyInitializedMessage)

// Input contains public credential material only. The private key stays with
// the administrator workload and never enters the Registry database.
type Input struct {
	Issuer     string
	Subject    string
	KeyID      string
	PublicKey  string
	ValidFrom  time.Time
	ValidUntil time.Time
}

// Initialize is an offline, explicitly invoked database-owner operation.
// It is not a runtime authorization fallback or an HTTP endpoint.
func Initialize(ctx context.Context, db *gorm.DB, input Input) (string, error) {
	if ctx == nil || ctx.Err() != nil || db == nil {
		return "", errors.New(errorconstants.RegistryDatabaseAndLiveContextRequiredMessage)
	}

	now := time.Now().UTC()
	createRequest, err := coreannotation.Process(dto.CreateRequest{RequestBody: dto.CreateInput{
		Issuer:  input.Issuer,
		Subject: input.Subject,
	}}, validator.NewWorkloadValidator().CreateRules())
	if err != nil {
		return "", err
	}

	keyRequest, err := coreannotation.Process(dto.KeyInput{
		KeyID:      input.KeyID,
		PublicKey:  input.PublicKey,
		ValidFrom:  input.ValidFrom,
		ValidUntil: input.ValidUntil,
	}, validator.NewWorkloadValidator().KeyRules(now))
	if err != nil {
		return "", err
	}
	publicKey, err := validator.NewWorkloadValidator().DecodePublicKey(keyRequest)
	if err != nil {
		return "", err
	}
	input.Issuer = createRequest.RequestBody.Issuer
	input.Subject = createRequest.RequestBody.Subject
	if input.ValidFrom.After(now) {
		return "", errors.New(errorconstants.AdministratorKeyMustAlreadyBeValidMessage)
	}

	workloadID, err := id.NewUUIDv7()
	if err != nil {
		return "", err
	}

	initialization := workloadrepo.NewInitializationRepository(db)
	workloads := workloadrepo.NewWorkloadRepository(db)
	keys := keyrepo.NewKeyRepository(db)
	grants := grantrepo.NewGrantRepository(db)
	err = coredatabase.RunTransaction(ctx, db, func(tx context.Context) error {
		empty, err := initialization.LockForInitialization(tx)
		if err != nil {
			return err
		}
		if !empty {
			return ErrAlreadyInitialized
		}

		createdAt := time.Now().UTC()
		if !input.ValidUntil.After(createdAt) {
			return errors.New(errorconstants.AdministratorKeyExpiredDuringInitializationMessage)
		}

		workload := entity.Workload{
			WorkloadID: workloadID,
			Issuer:     input.Issuer,
			Subject:    input.Subject,
			Status:     status.Active,
			Version:    status.InitialVersion,
			CreatedAt:  createdAt,
			UpdatedAt:  createdAt,
		}
		if _, err := workloads.Create(tx, workload); err != nil {
			return err
		}

		key := entity.WorkloadKey{
			KeyID:      input.KeyID,
			WorkloadID: workloadID,
			PublicKey:  publicKey,
			ValidFrom:  input.ValidFrom.UTC(),
			ValidUntil: input.ValidUntil.UTC(),
			CreatedAt:  createdAt,
		}
		if err := keys.Create(tx, key); err != nil {
			return err
		}

		// Only platform operations are seeded. Project and tenant grants
		// must be issued explicitly for their concrete target identifiers.
		for _, name := range platformCapabilities() {
			grantID, err := id.NewUUIDv7()
			if err != nil {
				return err
			}

			grant := entity.WorkloadGrant{
				GrantID:    grantID,
				WorkloadID: workloadID,
				Scope:      scope.Platform,
				Capability: name,
				CreatedAt:  createdAt,
			}
			if err := grants.Create(tx, grant); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return workloadID, nil
}

func platformCapabilities() []string {
	return []string{
		capability.ProjectCreate,
		capability.WorkloadRead,
		capability.WorkloadCreate,
		capability.WorkloadStatus,
		capability.KeyRegister,
		capability.KeyRevoke,
		capability.GrantCreate,
		capability.GrantRevoke,
		capability.CapabilityRegister,
	}
}
