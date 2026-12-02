package impl

import (
	"context"
	coresearch "grovehub/libs/core/search"
	"time"

	dto "grovehub/services/identity/internal/app/dto/account"
	"grovehub/services/identity/internal/app/entity"
	tokens "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account"
	"grovehub/services/identity/internal/app/services/account/operations/setup"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	"grovehub/services/identity/internal/app/services/account/operations/update"
	"grovehub/services/identity/internal/app/services/approval/operations/cutover"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/registration/operations/register"
	"grovehub/services/identity/internal/app/services/registration/operations/resend"
)

type Onboarding struct {
	reader       ReadOperations
	gate         *cutover.Gate
	registration register.Operation
	resend       resend.Operation
	setup        setup.Operation
	proofs       *eligibility.ProofGuard
	update       update.Operation
}

var _ account.Service = (*Onboarding)(nil)

type ReadOperations interface {
	Get(context.Context, string) (dto.Account, error)
	Search(context.Context, coresearch.Request) (coresearch.Result[dto.Account], error)
}

func NewOnboarding(base ReadOperations, gate *cutover.Gate, registration register.Operation, resend resend.Operation, setup setup.Operation, proofs *eligibility.ProofGuard, updates ...update.Operation) account.Service {
	service := &Onboarding{reader: base, gate: gate, registration: registration, resend: resend, setup: setup, proofs: proofs}
	if len(updates) == 1 {
		service.update = updates[0]
	}
	return service
}

func (service *Onboarding) Create(ctx context.Context, request dto.Create, key string) (dto.CreateResult, error) {
	if err := service.gate.Require(ctx); err != nil {
		return dto.CreateResult{}, err
	}
	return service.registration.Execute(ctx, request, key)
}

func (service *Onboarding) Resend(ctx context.Context, id string) error {
	if err := service.gate.Require(ctx); err != nil {
		return err
	}
	return service.resend.Execute(ctx, id)
}

func (service *Onboarding) Setup(ctx context.Context, grant string, input dto.Setup) (dto.SetupResult, error) {
	// Release the read lock before reserving the independently committed attempt.
	if err := service.proofs.Run(ctx, grant, entity.SetupGrant, func(context.Context, entity.PasswordToken) error { return nil }); err != nil {
		return dto.SetupResult{}, err
	}
	return service.setup.Execute(ctx, grant, input)
}

func (service *Onboarding) SetupStatus(ctx context.Context, grant string) (dto.SetupStatusResult, error) {
	var result dto.SetupStatusResult
	err := service.proofs.Run(ctx, grant, entity.SetupGrant, func(_ context.Context, proof entity.PasswordToken) error {
		remaining := int(time.Until(proof.ExpiresAt).Seconds())
		if remaining < 1 {
			return tokens.ErrInvalidToken
		}
		result = dto.SetupStatusResult{Verified: true, ExpiresIn: remaining}
		return nil
	})
	return result, err
}

func (service *Onboarding) Update(ctx context.Context, id string, request dto.Update) (dto.Account, error) {
	if err := service.gate.Require(ctx); err != nil {
		return dto.Account{}, err
	}
	if service.update == nil {
		return dto.Account{}, authorization.ErrUnavailable
	}
	return service.update.Execute(ctx, id, request)
}

func (service *Onboarding) Get(ctx context.Context, id string) (dto.Account, error) {
	if service.reader == nil {
		return dto.Account{}, authorization.ErrUnavailable
	}
	return service.reader.Get(ctx, id)
}

func (service *Onboarding) Search(ctx context.Context, request coresearch.Request) (coresearch.Result[dto.Account], error) {
	if service.reader == nil {
		return coresearch.Result[dto.Account]{}, authorization.ErrUnavailable
	}
	return service.reader.Search(ctx, request)
}

// Account lifecycle mutations must be applied through reviewed approvals.
func (service *Onboarding) Transition(context.Context, string, string) (dto.Account, error) {
	return dto.Account{}, authorization.ErrForbidden
}
