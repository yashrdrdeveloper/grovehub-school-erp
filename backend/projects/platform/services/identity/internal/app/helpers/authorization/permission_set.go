package authorization

import (
	"slices"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

// DelegationSet validates a bounded, duplicate-free set of delegation candidates.
// It does not resolve registration, ownership, entitlements or actor authority.
// A nil slice is an empty set here; request boundaries must reject omission
// when an explicit permission list is required.
func DelegationSet(codes []authconstants.PermissionCode) (map[authconstants.PermissionCode]bool, bool) {
	if len(codes) > authconstants.MaxRolePermissions {
		return nil, false
	}

	set := make(map[authconstants.PermissionCode]bool, len(codes))
	for _, code := range codes {
		if !IsDelegationCandidate(code) || set[code] {
			return nil, false
		}
		set[code] = true
	}

	return set, true
}

// NormalizeDelegationSet returns an independent, sorted, non-nil slice suitable
// for deterministic persistence and approval payload hashing.
func NormalizeDelegationSet(codes []authconstants.PermissionCode) ([]authconstants.PermissionCode, bool) {
	if _, valid := DelegationSet(codes); !valid {
		return nil, false
	}

	normalized := append([]authconstants.PermissionCode{}, codes...)
	slices.Sort(normalized)
	return normalized, true
}
