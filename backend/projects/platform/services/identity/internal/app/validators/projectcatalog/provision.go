package projectcatalogvalidation

import (
	"math"

	"github.com/google/uuid"
	"grovehub/services/identity/client/projectcatalog"
)

func Provision(projectID string, request projectcatalog.ProvisionRequest) (projectcatalog.ProvisionRequest, error) {
	for _, value := range []string{request.TenantID, request.AccountID} {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil || id.String() != value {
			return projectcatalog.ProvisionRequest{}, projectcatalog.ErrInvalid
		}
	}
	if request.AccountVersion < 1 || request.AccountVersion == math.MaxInt64 ||
		len(request.Permissions) == 0 || len(request.Permissions) > projectcatalog.MaxBatchSize {
		return projectcatalog.ProvisionRequest{}, projectcatalog.ErrInvalid
	}
	codes, err := qualifySet(projectID, request.Permissions)
	if err != nil {
		return projectcatalog.ProvisionRequest{}, err
	}
	request.Permissions = codes
	return request, nil
}
