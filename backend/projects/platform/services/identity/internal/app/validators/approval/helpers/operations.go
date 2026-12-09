package helpers

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	"grovehub/services/identity/internal/app/constants/approval"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	accountdto "grovehub/services/identity/internal/app/dto/accountrole"
	dto "grovehub/services/identity/internal/app/dto/approval"
	apperrors "grovehub/services/identity/internal/app/errors"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	accountroleconstants "grovehub/services/identity/internal/app/validators/accountrole/constants"
	accountrolehelpers "grovehub/services/identity/internal/app/validators/accountrole/helpers"
)

func NormalizeID(value string) (string, error) {
	id, err := uuid.Parse(value)
	if err != nil || utils.IsEqual(id, uuid.Nil) {
		return "", apperrors.ErrInvalidApprovalRequest
	}
	return id.String(), nil
}

func NormalizeGet(request dto.GetRequest) (dto.GetRequest, error) {
	id, err := NormalizeID(request.Params.RequestID)
	if err != nil {
		return dto.GetRequest{}, err
	}
	request.Params.RequestID = id
	return request, nil
}

func NormalizeLifecycle(request dto.CreateLifecycle) (dto.CreateLifecycle, error) {
	id, err := NormalizeID(request.Intent.TargetID)
	if err != nil {
		return dto.CreateLifecycle{}, err
	}
	request.Intent.TargetID = id
	request.Intent.Action = strings.ToLower(strings.TrimSpace(request.Intent.Action))
	request.Reason = strings.TrimSpace(request.Reason)
	return request, nil
}

func ValidateLifecycle(request dto.CreateLifecycle) error {
	if request.Intent.Version < 1 {
		return apperrors.ErrInvalidApprovalRequest
	}
	if _, ok := LifecyclePermission(request.Type, request.Intent.Action); !ok {
		return apperrors.ErrInvalidApprovalRequest
	}
	if !validReason(request.Reason) || !validIdempotencyKey(request.IdempotencyKey) {
		return apperrors.ErrInvalidApprovalRequest
	}
	return nil
}

func LifecyclePermission(kind approval.RequestType, action string) (authconstants.PermissionCode, bool) {
	switch kind {
	case approval.AccountLifecycleChange:
		switch action {
		case domainconstants.Suspend:
			return authconstants.AccountSuspend, true
		case domainconstants.Activate:
			return authconstants.AccountActivate, true
		case domainconstants.Deactivate:
			return authconstants.AccountDeactivate, true
		}
	case approval.RoleLifecycleChange:
		switch action {
		case domainconstants.Activate:
			return authconstants.RoleUpdate, true
		case domainconstants.Deactivate:
			return authconstants.RoleDeactivate, true
		}
	}
	return "", false
}

func NormalizePermissions(request dto.CreatePermissions) (dto.CreatePermissions, error) {
	id, err := NormalizeID(request.Intent.RoleID)
	if err != nil {
		return dto.CreatePermissions{}, err
	}
	request.Intent.RoleID = id
	if request.Intent.Codes == nil {
		return dto.CreatePermissions{}, apperrors.ErrInvalidApprovalRequest
	}
	codes, valid := authhelpers.NormalizeDelegationSet(request.Intent.Codes)
	if !valid {
		return dto.CreatePermissions{}, apperrors.ErrInvalidApprovalRequest
	}
	request.Intent.Codes = codes
	request.Reason = strings.TrimSpace(request.Reason)
	return request, nil
}

func ValidatePermissions(request dto.CreatePermissions) error {
	if request.Intent.Version < 1 || !validReason(request.Reason) || !validIdempotencyKey(request.IdempotencyKey) {
		return apperrors.ErrInvalidApprovalRequest
	}
	return nil
}

func NormalizeAssignment(request dto.CreateAssignment) (dto.CreateAssignment, error) {
	id, err := NormalizeID(request.Intent.AccountID)
	if err != nil {
		return dto.CreateAssignment{}, err
	}
	request.Intent.AccountID = id
	replacement, err := accountrolehelpers.NormalizeReplace(accountdto.Replace{
		Version: request.Intent.Version, PrimaryRoleID: request.Intent.PrimaryRoleID,
		SecondaryRoleIDs: request.Intent.SecondaryRoleIDs,
	})
	if err != nil {
		return dto.CreateAssignment{}, apperrors.ErrInvalidApprovalRequest
	}
	request.Intent.PrimaryRoleID = replacement.PrimaryRoleID
	request.Intent.SecondaryRoleIDs = replacement.SecondaryRoleIDs
	versions := append([]accountdto.RoleVersion(nil), request.Intent.RoleVersions...)
	for index, version := range versions {
		roleID, err := NormalizeID(version.RoleID)
		if err != nil {
			return dto.CreateAssignment{}, err
		}
		versions[index].RoleID = roleID
	}
	slices.SortFunc(versions, func(a, b accountdto.RoleVersion) int { return strings.Compare(a.RoleID, b.RoleID) })
	request.Intent.RoleVersions = versions
	request.Reason = strings.TrimSpace(request.Reason)
	return request, nil
}

func ValidateAssignment(request dto.CreateAssignment) error {
	intent := request.Intent
	if !validReason(request.Reason) || !validIdempotencyKey(request.IdempotencyKey) ||
		intent.Version < 1 || len(intent.RoleVersions) < 1 || len(intent.RoleVersions) > 2*(1+accountroleconstants.MaxSecondaryRoles) {
		return apperrors.ErrInvalidApprovalRequest
	}
	replacement := accountdto.Replace{Version: intent.Version, PrimaryRoleID: intent.PrimaryRoleID, SecondaryRoleIDs: intent.SecondaryRoleIDs}
	if accountrolehelpers.ValidateReplace(replacement) != nil {
		return apperrors.ErrInvalidApprovalRequest
	}
	seen := make(map[string]bool, len(intent.RoleVersions))
	for _, version := range intent.RoleVersions {
		if version.Version < 1 || seen[version.RoleID] {
			return apperrors.ErrInvalidApprovalRequest
		}
		seen[version.RoleID] = true
	}
	for _, roleID := range append([]string{replacement.PrimaryRoleID}, replacement.SecondaryRoleIDs...) {
		if !seen[roleID] {
			return apperrors.ErrInvalidApprovalRequest
		}
	}
	if len(seen) != len(append([]string{replacement.PrimaryRoleID}, replacement.SecondaryRoleIDs...)) {
		return apperrors.ErrInvalidApprovalRequest
	}
	return nil
}

func NormalizeDecision(request dto.Review) (dto.Review, error) {
	id, err := NormalizeID(request.RequestID)
	if err != nil {
		return dto.Review{}, err
	}
	request.RequestID = id
	return request, nil
}

func ValidateDecision(request dto.Review) error {
	if (request.Decision != approval.Approve && request.Decision != approval.Reject) ||
		!utf8.ValidString(request.Comment) || strings.ContainsRune(request.Comment, 0) || utf8.RuneCountInString(request.Comment) > approval.MaxCommentLength ||
		(request.Decision == approval.Reject && utils.IsEmpty(request.Comment)) {
		return apperrors.ErrInvalidApprovalRequest
	}
	return nil
}

func NormalizeVersion(request dto.VersionRequest) (dto.VersionRequest, error) {
	id, err := NormalizeID(request.Params.RequestID)
	if err != nil {
		return dto.VersionRequest{}, err
	}
	request.Params.RequestID = id
	return request, nil
}

func NormalizeReason(reason string) string { return strings.TrimSpace(reason) }

func validReason(value string) bool {
	return utils.IsNotEmpty(strings.TrimSpace(value)) && utf8.ValidString(value) &&
		!strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= approval.MaxReasonLength
}

func validIdempotencyKey(value string) bool {
	return utils.IsNotEmpty(value) && utils.IsEqual(strings.TrimSpace(value), value) && utf8.ValidString(value) &&
		!strings.ContainsRune(value, 0) && utf8.RuneCountInString(value) <= approval.MaxIdempotencyKeyLength
}
