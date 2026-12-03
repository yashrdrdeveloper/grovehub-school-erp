package impl

import (
	"context"

	"grovehub/libs/core/utils"
	authconstants "grovehub/services/identity/internal/app/constants/authentication"
	dto "grovehub/services/identity/internal/app/dto/authentication"
	"grovehub/services/identity/internal/app/entity"
	tokenrepo "grovehub/services/identity/internal/app/repository/passwordtoken"
	"grovehub/services/identity/internal/app/services/account/operations/setup/eligibility"
	"grovehub/services/identity/internal/app/services/authentication"
)

type Onboarding struct {
	delegate
	proofs eligibility.ProofRunner
}

var _ authentication.Service = (*Onboarding)(nil)

func NewOnboarding(base authentication.Service, proofs eligibility.ProofRunner) authentication.Service {
	return &Onboarding{delegate: base, proofs: proofs}
}

func (service *Onboarding) Exchange(ctx context.Context, secret string, purpose string) (authentication.Grant, error) {
	if utils.IsNull(service.delegate) {
		return authentication.Grant{}, tokenrepo.ErrInvalidToken
	}
	if purpose != authconstants.InvitationPurpose {
		return service.delegate.Exchange(ctx, secret, purpose)
	}
	if utils.IsNull(service.proofs) {
		return authentication.Grant{}, tokenrepo.ErrInvalidToken
	}
	var result authentication.Grant
	err := service.proofs.Run(ctx, secret, entity.AccountSetup, func(tx context.Context, _ entity.PasswordToken) error {
		var err error
		result, err = service.delegate.Exchange(tx, secret, purpose)
		return err
	})
	if err != nil {
		return authentication.Grant{}, err
	}
	return result, nil
}

func (service *Onboarding) InspectProof(ctx context.Context, secret string, purpose string) (dto.GrantResult, error) {
	if utils.IsNull(service.delegate) {
		return dto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	if purpose != authconstants.InvitationPurpose {
		return service.delegate.InspectProof(ctx, secret, purpose)
	}
	if utils.IsNull(service.proofs) {
		return dto.GrantResult{}, tokenrepo.ErrInvalidToken
	}
	var result dto.GrantResult
	err := service.proofs.Run(ctx, secret, entity.AccountSetup, func(tx context.Context, _ entity.PasswordToken) error {
		var err error
		result, err = service.delegate.InspectProof(tx, secret, purpose)
		return err
	})
	return result, err
}
