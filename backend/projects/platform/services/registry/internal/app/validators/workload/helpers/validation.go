package helpers

import (
	"crypto/ed25519"
	"encoding/base64"
	"regexp"
	"time"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	"grovehub/libs/platform/scope"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/workload"
	coreannotationhelpers "grovehub/services/registry/internal/app/validators/helpers"
	"grovehub/services/registry/internal/app/validators/workload/constants"
)

var identifier = regexp.MustCompile(status.WorkloadIdentifierPattern)
var keyIdentifier = regexp.MustCompile(status.WorkloadKeyIdentifierPattern)

func ValidateKeyID(value string) error {
	if !keyIdentifier.MatchString(value) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateID(value string) error {
	if utils.ValidateUUID(value) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateIdentifier(value string) error {
	if !identifier.MatchString(value) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateCreate(request dto.CreateRequest) error {
	input := request.RequestBody
	if (input.ProjectID != nil && ValidateID(*input.ProjectID) != nil) ||
		ValidateIdentifier(input.Issuer) != nil || ValidateIdentifier(input.Subject) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateGet(request dto.GetRequest) error { return ValidateID(request.Params.WorkloadID) }

func ValidateStatus(request dto.StatusRequest) error {
	if ValidateID(request.Params.WorkloadID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	input := request.RequestBody
	if !coreannotationhelpers.ValidExpectedVersion(input.ExpectedVersion) || (input.Status != status.Active && input.Status != status.Disabled) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateKey(input dto.KeyInput, now time.Time) error {
	if ValidateKeyID(input.KeyID) != nil || input.ValidFrom.IsZero() || !input.ValidUntil.After(now) ||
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
	if ValidateID(request.Params.WorkloadID) != nil || ValidateKeyID(request.Params.KeyID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateGrant(request dto.GrantRequest) error {
	if ValidateID(request.Params.WorkloadID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	input := request.RequestBody
	target := scope.Target{Level: input.Scope, ProjectID: input.TargetProjectID, TenantID: input.TargetTenantID}
	if scope.ValidateTarget(target) != nil || ValidateIdentifier(input.Capability) != nil ||
		(input.TargetProjectID != "" && ValidateID(input.TargetProjectID) != nil) ||
		(input.TargetTenantID != "" && ValidateID(input.TargetTenantID) != nil) ||
		(input.Scope == scope.Platform && input.AllowDelegation) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateRevokeGrant(request dto.RevokeGrantRequest) error {
	if ValidateID(request.Params.WorkloadID) != nil || ValidateID(request.Params.GrantID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}
