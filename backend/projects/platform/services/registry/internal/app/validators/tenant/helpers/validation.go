package helpers

import (
	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/tenant"
	validationhelpers "grovehub/services/registry/internal/app/validators/helpers"
)

func ValidateGet(request dto.GetRequest) error {
	if utils.ValidateUUID(request.Params.ProjectID) != nil || utils.ValidateUUID(request.Params.TenantID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateCreate(request dto.CreateRequest) error {
	reference, err := utils.NormalizeText(request.RequestBody.ExternalReference, status.MaxReferenceBytes)
	if utils.ValidateUUID(request.Params.ProjectID) != nil || err != nil || reference == "" || reference != request.RequestBody.ExternalReference {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateStatus(request dto.StatusRequest) error {
	if utils.ValidateUUID(request.Params.ProjectID) != nil || utils.ValidateUUID(request.Params.TenantID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	input := request.RequestBody
	if !validationhelpers.ValidExpectedVersion(input.ExpectedVersion) || (input.Status != status.Active && input.Status != status.Disabled) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}
