package projectcatalogvalidation

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"grovehub/libs/platform/scope"
	"grovehub/libs/platform/session"
	"grovehub/services/identity/client/projectcatalog"
)

var codePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

func Owner(ctx context.Context) (string, error) {
	return OwnerFor(ctx, projectcatalog.Capability)
}

func OwnerFor(ctx context.Context, capability string) (string, error) {
	if ctx == nil || ctx.Err() != nil {
		return "", scope.ErrDenied
	}
	if _, authenticated := session.PrincipalFrom(ctx); authenticated {
		return "", scope.ErrDenied
	}
	execution, ok := scope.From(ctx)
	if !ok || scope.ValidateExecution(execution) != nil ||
		execution.Target.Level != scope.Project || execution.Capability != capability ||
		execution.PrincipalType != scope.Workload || execution.CallerProjectID != execution.Target.ProjectID {
		return "", scope.ErrDenied
	}
	id, err := uuid.Parse(execution.Target.ProjectID)
	if err != nil || id == uuid.Nil || id.String() != execution.Target.ProjectID {
		return "", scope.ErrDenied
	}
	return id.String(), nil
}

func valid(code, module, name string) bool {
	return codePattern.MatchString(code) && codePattern.MatchString(module) &&
		module != "IDENTITY" && !strings.HasPrefix(code, "IDENTITY_") &&
		name != "" && strings.TrimSpace(name) == name && utf8.ValidString(name) &&
		utf8.RuneCountInString(name) <= 128 && !strings.ContainsRune(name, 0)
}

func qualified(projectID, code string) string {
	return "PROJECT_" + strings.ToUpper(strings.ReplaceAll(projectID, "-", "")) + "_" + code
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
