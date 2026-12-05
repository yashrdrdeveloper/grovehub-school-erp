package projectcatalogvalidation

import (
	"slices"

	"github.com/google/uuid"
	"grovehub/services/identity/client/projectcatalog"
)

func Activation(projectID string, request projectcatalog.ActivationRequest) (projectcatalog.ActivationRequest, error) {
	size := len(request.Features) + len(request.Permissions)
	if size < 1 || size > projectcatalog.MaxBatchSize {
		return projectcatalog.ActivationRequest{}, projectcatalog.ErrInvalid
	}
	features, err := qualifySet(projectID, request.Features)
	if err != nil {
		return projectcatalog.ActivationRequest{}, err
	}
	permissions, err := qualifySet(projectID, request.Permissions)
	if err != nil {
		return projectcatalog.ActivationRequest{}, err
	}
	return projectcatalog.ActivationRequest{Features: features, Permissions: permissions}, nil
}

func qualifySet(projectID string, codes []string) ([]string, error) {
	result := make([]string, 0, len(codes))
	seen := make(map[string]bool, len(codes))
	for _, code := range codes {
		if !codePattern.MatchString(code) || seen[code] {
			return nil, projectcatalog.ErrInvalid
		}
		seen[code] = true
		result = append(result, qualified(projectID, code))
	}
	slices.Sort(result)
	return result, nil
}

func Entitlement(projectID string, request projectcatalog.EntitlementRequest) (projectcatalog.EntitlementRequest, error) {
	id, err := uuid.Parse(request.TenantID)
	if err != nil || id == uuid.Nil || id.String() != request.TenantID ||
		request.Enabled == nil || !codePattern.MatchString(request.FeatureCode) {
		return projectcatalog.EntitlementRequest{}, projectcatalog.ErrInvalid
	}
	request.FeatureCode = qualified(projectID, request.FeatureCode)
	return request, nil
}
