package helpers

import (
	"crypto/ed25519"
	"encoding/base64"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/platform/scope"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/workload"
	coreannotationhelpers "grovehub/services/registry/internal/app/validators/helpers"
	"grovehub/services/registry/internal/app/validators/workload/constants"
)

func ValidateCreate(request dto.CreateRequest) error {
	input := request.RequestBody
	if (input.ProjectID != nil && coreannotationhelpers.ValidateID(*input.ProjectID) != nil) ||
		coreannotationhelpers.ValidateIdentifier(input.Issuer) != nil || coreannotationhelpers.ValidateIdentifier(input.Subject) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateGet(request dto.GetRequest) error {
	return coreannotationhelpers.ValidateID(request.Params.WorkloadID)
}

func ValidateStatus(request dto.StatusRequest) error {
	if coreannotationhelpers.ValidateID(request.Params.WorkloadID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	input := request.RequestBody
	if !coreannotationhelpers.ValidExpectedVersion(input.ExpectedVersion) || (input.Status != status.Active && input.Status != status.Disabled) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateKey(input dto.KeyInput, now time.Time) error {
	if coreannotationhelpers.ValidateKeyID(input.KeyID) != nil || input.ValidFrom.IsZero() || !input.ValidUntil.After(now) ||
		!input.ValidUntil.After(input.ValidFrom) || input.ValidUntil.Sub(input.ValidFrom) > constants.MaxKeyLifetime {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func DecodePublicKey(input dto.KeyInput) ([]byte, error) {
	key, err := base64.RawURLEncoding.Strict().DecodeString(input.PublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize || base64.RawURLEncoding.EncodeToString(key) != input.PublicKey {
		return nil, coreerrors.NewError(definitions.Invalid)
	}
	return key, nil
}

func ValidateRevokeKey(request dto.RevokeKeyRequest) error {
	if coreannotationhelpers.ValidateID(request.Params.WorkloadID) != nil || coreannotationhelpers.ValidateKeyID(request.Params.KeyID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateGrant(request dto.GrantRequest) error {
	if coreannotationhelpers.ValidateID(request.Params.WorkloadID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	input := request.RequestBody
	target := scope.Target{Level: input.Scope, ProjectID: input.TargetProjectID, TenantID: input.TargetTenantID}
	if scope.ValidateTarget(target) != nil || coreannotationhelpers.ValidateIdentifier(input.Capability) != nil ||
		(input.TargetProjectID != "" && coreannotationhelpers.ValidateID(input.TargetProjectID) != nil) ||
		(input.TargetTenantID != "" && coreannotationhelpers.ValidateID(input.TargetTenantID) != nil) ||
		(input.Scope == scope.Platform && input.AllowDelegation) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateRevokeGrant(request dto.RevokeGrantRequest) error {
	if coreannotationhelpers.ValidateID(request.Params.WorkloadID) != nil || coreannotationhelpers.ValidateID(request.Params.GrantID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}
