package helpers

import (
	"regexp"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/libs/core/utils"
	status "grovehub/services/registry/internal/app/constants/domain"
	definitions "grovehub/services/registry/internal/app/constants/error"
	dto "grovehub/services/registry/internal/app/dto/project"
	validationhelpers "grovehub/services/registry/internal/app/validators/helpers"
)

var codePattern = regexp.MustCompile(status.ProjectCodePattern)

func ValidateGet(input dto.GetRequest) error {
	if utils.ValidateUUID(input.Params.ProjectID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateCreate(request dto.CreateRequest) error {
	input := request.RequestBody
	name, err := utils.NormalizeText(input.Name, status.MaxNameBytes)
	if !codePattern.MatchString(input.Code) || err != nil || name == "" || name != input.Name {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}

func ValidateStatus(request dto.StatusRequest) error {
	if utils.ValidateUUID(request.Params.ProjectID) != nil {
		return coreerrors.NewError(definitions.Invalid)
	}
	input := request.RequestBody
	if !validationhelpers.ValidExpectedVersion(input.ExpectedVersion) || (input.Status != status.Active && input.Status != status.Disabled) {
		return coreerrors.NewError(definitions.Invalid)
	}
	return nil
}
