package helpers

import (
	"encoding/hex"
	"math"
	"strings"

	"github.com/google/uuid"

	"grovehub/libs/core/utils"
	kind "grovehub/services/identity/internal/app/constants/approval"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/repository/approvalpolicy"
)

func canonicalID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && utils.IsNotEqual(id, uuid.Nil) && utils.IsEqual(id.String(), value)
}

func Validate(manifest approvalpolicy.Manifest, operatorID string, digest string) error {
	_, err := hex.DecodeString(digest)
	if err != nil || utils.IsNotEqual(len(digest), 64) || utils.IsNotEqual(strings.ToLower(digest), digest) || !canonicalID(operatorID) || !canonicalID(manifest.AuthorID) || utils.IsEmpty(manifest.TenantID) || utils.IsNotEqual(strings.TrimSpace(manifest.TenantID), manifest.TenantID) || strings.ContainsRune(manifest.TenantID, 0) {
		return approvalpolicy.ErrInvalid
	}
	if utils.IsNotEqual(len(manifest.Policies), kind.RequiredPolicyCount) {
		return approvalpolicy.ErrInvalid
	}
	seen := make(map[kind.RequestType]bool, kind.RequiredPolicyCount)
	for _, revision := range manifest.Policies {
		switch revision.Type {
		case kind.AccountLifecycleChange, kind.RoleLifecycleChange, kind.RolePermissionChange, kind.RoleAssignmentChange:
		default:
			return approvalpolicy.ErrInvalid
		}
		if seen[revision.Type] || revision.ExpectedVersion < 0 || utils.IsEqual(revision.ExpectedVersion, math.MaxInt64) || len(revision.Steps) < 1 || len(revision.Steps) > kind.MaxSteps {
			return approvalpolicy.ErrInvalid
		}
		seen[revision.Type] = true
		for _, step := range revision.Steps {
			if !authhelpers.CanDelegateToTenant(step.Permission) || (utils.IsNotNull(step.RoleID) && !canonicalID(*step.RoleID)) {
				return approvalpolicy.ErrInvalid
			}
		}
	}
	return nil
}
