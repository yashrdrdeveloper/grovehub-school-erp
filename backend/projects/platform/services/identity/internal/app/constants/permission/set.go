package permission

import "slices"

// DelegationSet validates a bounded, duplicate-free set of delegation candidates.
// It does not resolve registration, ownership, entitlements or actor authority.
// A nil slice is an empty set here; request boundaries must reject omission
// when an explicit permission list is required.
func DelegationSet(codes []Code) (map[Code]bool, bool) {
	if len(codes) > MaxRolePermissions {
		return nil, false
	}

	set := make(map[Code]bool, len(codes))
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
func NormalizeDelegationSet(codes []Code) ([]Code, bool) {
	if _, valid := DelegationSet(codes); !valid {
		return nil, false
	}

	normalized := append([]Code{}, codes...)
	slices.Sort(normalized)
	return normalized, true
}
