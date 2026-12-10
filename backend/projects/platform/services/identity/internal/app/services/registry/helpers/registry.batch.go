package helpers

import (
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"

	"grovehub/services/identity/internal/app/services/registry"
)

const maxBatchSize = 100

var ownedCode = regexp.MustCompile(authconstants.RegisteredCodePattern)

func PrepareBatch(request registry.Request) (registry.Batch, error) {
	size := len(request.Features) + len(request.Permissions) + len(request.FeatureDefinitions) + len(request.PermissionDefinitions)
	if size == 0 || size > maxBatchSize {
		return registry.Batch{}, registry.ErrInvalidBatch
	}
	batch := registry.Batch{}
	features := make(map[authconstants.FeatureCode]bool)
	for _, code := range request.Features {
		definition, known := authhelpers.FindFeature(code)
		if !known || features[code] {
			return registry.Batch{}, registry.ErrInvalidBatch
		}
		features[code] = true
		batch.Features = append(batch.Features, definition)
	}
	permissions := make(map[authconstants.PermissionCode]bool)
	for _, code := range request.Permissions {
		definition, known := authhelpers.FindPermission(code)
		if !known || permissions[code] {
			return registry.Batch{}, registry.ErrInvalidBatch
		}
		permissions[code] = true
		batch.Permissions = append(batch.Permissions, definition)
	}
	if len(request.FeatureDefinitions)+len(request.PermissionDefinitions) > 0 {
		if !ownedCode.MatchString(request.Module) || request.Module == authconstants.IdentityModule {
			return registry.Batch{}, registry.ErrInvalidBatch
		}
		featureCodes := make(map[authconstants.FeatureCode]bool, len(request.FeatureDefinitions))
		permissionCodes := make(map[authconstants.PermissionCode]bool, len(request.PermissionDefinitions))
		for _, definition := range request.FeatureDefinitions {
			if definition.Module != request.Module || !validOwnedDefinition(request.Module, string(definition.Code), definition.Name) || featureCodes[definition.Code] {
				return registry.Batch{}, registry.ErrInvalidBatch
			}
			featureCodes[definition.Code] = true
			batch.Features = append(batch.Features, definition)
		}
		for _, definition := range request.PermissionDefinitions {
			if definition.Module != request.Module || !validOwnedDefinition(request.Module, string(definition.Code), definition.Name) || permissionCodes[definition.Code] ||
				(definition.Feature != "" && (!ownedCode.MatchString(string(definition.Feature)) || !strings.HasPrefix(string(definition.Feature), request.Module+"_"))) ||
				(definition.Delegation != authconstants.TenantDelegable && definition.Delegation != authconstants.PlatformOnly) {
				return registry.Batch{}, registry.ErrInvalidBatch
			}
			permissionCodes[definition.Code] = true
			batch.Permissions = append(batch.Permissions, definition)
		}
	}
	if len(batch.Features)+len(batch.Permissions) == 0 {
		return registry.Batch{}, registry.ErrInvalidBatch
	}
	sort.Slice(batch.Features, func(i, j int) bool { return batch.Features[i].Code < batch.Features[j].Code })
	sort.Slice(batch.Permissions, func(i, j int) bool { return batch.Permissions[i].Code < batch.Permissions[j].Code })
	return batch, nil
}

func validOwnedDefinition(module, code, name string) bool {
	return ownedCode.MatchString(module) && ownedCode.MatchString(code) &&
		strings.HasPrefix(code, module+"_") && strings.TrimSpace(name) == name &&
		name != "" && utf8.ValidString(name) && utf8.RuneCountInString(name) <= 128 &&
		!strings.ContainsRune(name, 0)
}
