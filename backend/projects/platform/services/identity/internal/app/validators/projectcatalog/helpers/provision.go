package helpers

import (
	"math"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
)

func Provision(projectID string, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionRequest, error) {
	for _, value := range []string{request.TenantID, request.AccountID} {
		id, err := uuid.Parse(value)
		if err != nil || utils.IsEqual(id, uuid.Nil) || utils.IsNotEqual(id.String(), value) {
			return projectcatalog.ProvisionRequest{}, projectcatalog.ErrInvalid
		}
	}
	if request.AccountVersion < 1 || utils.IsEqual(request.AccountVersion, int64(math.MaxInt64)) ||
		utils.IsEmpty(request.Permissions) || len(request.Permissions) > projectcatalog.MaxBatchSize {
		return projectcatalog.ProvisionRequest{}, projectcatalog.ErrInvalid
	}
	codes, err := qualifySet(projectID, request.Permissions)
	if err != nil {
		return projectcatalog.ProvisionRequest{}, err
	}
	request.Permissions = codes
	return request, nil
}

func NormalizeProvision(input projectcatalogvalidator.ProvisionInput) (projectcatalogvalidator.ProvisionInput, error) {
	request, err := Provision(input.ProjectID, input.Request)
	if err != nil {
		return projectcatalogvalidator.ProvisionInput{}, err
	}
	input.Request = request
	return input, nil
}
