package helpers

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/client/projectcatalog"
	projectcatalogvalidator "grovehub/services/identity/internal/app/validators/projectcatalog"
	projectcatalogconstants "grovehub/services/identity/internal/app/validators/projectcatalog/constants"
)

var codePattern = regexp.MustCompile(projectcatalogconstants.CodeExpression)

func valid(code, module, name string) bool {
	return codePattern.MatchString(code) && codePattern.MatchString(module) &&
		utils.IsNotEqual(module, projectcatalogconstants.ReservedModule) && !strings.HasPrefix(code, projectcatalogconstants.ReservedCodePrefix) &&
		utils.IsNotEmpty(name) && utils.IsEqual(strings.TrimSpace(name), name) && utf8.ValidString(name) &&
		utf8.RuneCountInString(name) <= projectcatalogconstants.MaxDisplayNameLength && !strings.ContainsRune(name, 0)
}

func qualified(projectID, code string) string {
	return projectcatalogconstants.ProjectCodePrefix + strings.ToUpper(strings.ReplaceAll(projectID, "-", "")) + "_" + code
}

func Batch(projectID string, request projectcatalog.Request) (projectcatalog.Request, error) {
	size := len(request.Features) + len(request.Permissions)
	if size < 1 || size > projectcatalog.MaxBatchSize {
		return projectcatalog.Request{}, projectcatalog.ErrInvalid
	}
	result := projectcatalog.Request{
		Features:    slices.Clone(request.Features),
		Permissions: slices.Clone(request.Permissions),
	}
	features := make(map[string]bool)
	for index, entry := range result.Features {
		if !valid(entry.Code, entry.Module, entry.Name) || features[entry.Code] {
			return projectcatalog.Request{}, projectcatalog.ErrInvalid
		}
		features[entry.Code] = true
		result.Features[index].Code = qualified(projectID, entry.Code)
	}
	permissions := make(map[string]bool)
	for index, entry := range result.Permissions {
		if !valid(entry.Code, entry.Module, entry.Name) || permissions[entry.Code] ||
			!codePattern.MatchString(entry.FeatureCode) {
			return projectcatalog.Request{}, projectcatalog.ErrInvalid
		}
		permissions[entry.Code] = true
		result.Permissions[index].Code = qualified(projectID, entry.Code)
		result.Permissions[index].FeatureCode = qualified(projectID, entry.FeatureCode)
	}
	slices.SortFunc(result.Features, func(a, b projectcatalog.Feature) int { return strings.Compare(a.Code, b.Code) })
	slices.SortFunc(result.Permissions, func(a, b projectcatalog.Permission) int { return strings.Compare(a.Code, b.Code) })
	return result, nil
}

func NormalizeBatch(input projectcatalogvalidator.BatchInput) (projectcatalogvalidator.BatchInput, error) {
	request, err := Batch(input.ProjectID, input.Request)
	if err != nil {
		return projectcatalogvalidator.BatchInput{}, err
	}
	input.Request = request
	return input, nil
}
