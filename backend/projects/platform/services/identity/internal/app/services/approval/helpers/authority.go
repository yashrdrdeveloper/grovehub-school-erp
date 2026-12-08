package helpers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"

	"grovehub/libs/core/utils"
	approvalconstants "grovehub/services/identity/internal/app/constants/approval"
	accountdto "grovehub/services/identity/internal/app/dto/accountrole"
	dto "grovehub/services/identity/internal/app/dto/approval"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	repo "grovehub/services/identity/internal/app/repository/approval"
	accountroleconstants "grovehub/services/identity/internal/app/validators/accountrole/constants"
	accountrolehelpers "grovehub/services/identity/internal/app/validators/accountrole/helpers"
)

func NormalizePermissions(intent dto.PermissionIntent) (dto.PermissionIntent, error) {
	id, err := NormalizeID(intent.RoleID)
	if err != nil || intent.Version < 1 || utils.IsNull(intent.Codes) {
		return dto.PermissionIntent{}, repo.ErrInvalid
	}
	codes, valid := authhelpers.NormalizeDelegationSet(intent.Codes)
	if !valid {
		return dto.PermissionIntent{}, repo.ErrInvalid
	}
	intent.RoleID = id
	intent.Codes = codes
	return intent, nil
}

func NormalizeAssignment(intent dto.AssignmentIntent) (dto.AssignmentIntent, error) {
	id, err := NormalizeID(intent.AccountID)
	if err != nil || len(intent.RoleVersions) < 1 || len(intent.RoleVersions) > 2*(1+accountroleconstants.MaxSecondaryRoles) {
		return dto.AssignmentIntent{}, repo.ErrInvalid
	}
	replacement, err := accountrolehelpers.NormalizeReplace(AssignmentReplacement(intent))
	if err != nil || accountrolehelpers.ValidateReplace(replacement) != nil {
		return dto.AssignmentIntent{}, repo.ErrInvalid
	}
	versions := append([]accountdto.RoleVersion{}, intent.RoleVersions...)
	seen := make(map[string]bool, len(versions))
	for index, version := range versions {
		roleID, err := NormalizeID(version.RoleID)
		if err != nil || version.Version < 1 || seen[roleID] {
			return dto.AssignmentIntent{}, repo.ErrInvalid
		}
		seen[roleID] = true
		versions[index].RoleID = roleID
	}
	for _, roleID := range append([]string{replacement.PrimaryRoleID}, replacement.SecondaryRoleIDs...) {
		if !seen[roleID] {
			return dto.AssignmentIntent{}, repo.ErrInvalid
		}
	}
	slices.SortFunc(versions, func(a, b accountdto.RoleVersion) int { return strings.Compare(a.RoleID, b.RoleID) })
	intent.AccountID = id
	intent.PrimaryRoleID = replacement.PrimaryRoleID
	intent.SecondaryRoleIDs = replacement.SecondaryRoleIDs
	intent.RoleVersions = versions
	return intent, nil
}

func AssignmentReplacement(intent dto.AssignmentIntent) accountdto.Replace {
	return accountdto.Replace{Version: intent.Version, PrimaryRoleID: intent.PrimaryRoleID, SecondaryRoleIDs: intent.SecondaryRoleIDs}
}

func EncodeIntent(intent any) ([]byte, string, error) {
	payload, err := json.Marshal(intent)
	if err != nil {
		return nil, "", err
	}
	digest := sha256.Sum256(payload)
	return payload, hex.EncodeToString(digest[:]), nil
}

func NormalizeReason(reason string, key string) (string, error) {
	reason = strings.TrimSpace(reason)
	if !validText(reason, approvalconstants.MaxReasonLength) || !validText(key, approvalconstants.MaxIdempotencyKeyLength) || utils.IsNotEqual(strings.TrimSpace(key), key) {
		return "", repo.ErrInvalid
	}
	return reason, nil
}
