// Package delegation evaluates a proposed permission replacement. A successful
// preview is not approval or authorization to persist a change.
package delegation

import (
	"errors"
	"slices"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	authhelpers "grovehub/services/identity/internal/app/helpers/authorization"
	"grovehub/services/identity/internal/app/services/authorization"
)

var ErrInvalidSet = errors.New("invalid permission set")

type Change struct {
	Added   []authconstants.PermissionCode
	Removed []authconstants.PermissionCode
}

// Preview requires authority over the entire old and proposed set, including
// removals. It uses one effective actor snapshot supplied by the owning service.
func Preview(effective []authconstants.PermissionCode, current []authconstants.PermissionCode, requested []authconstants.PermissionCode) (Change, error) {
	held := make(map[authconstants.PermissionCode]bool, len(effective))
	for _, code := range effective {
		if authhelpers.IsDelegationCandidate(code) {
			held[code] = true
		}
	}
	if !held[authconstants.RolePermissionManage] {
		return Change{}, authorization.ErrForbidden
	}
	old, valid := authhelpers.DelegationSet(current)
	if !valid {
		return Change{}, ErrInvalidSet
	}
	next, valid := authhelpers.DelegationSet(requested)
	if !valid {
		return Change{}, ErrInvalidSet
	}
	change := Change{Added: []authconstants.PermissionCode{}, Removed: []authconstants.PermissionCode{}}
	for code := range old {
		if !held[code] {
			return Change{}, authorization.ErrForbidden
		}
		if !next[code] {
			change.Removed = append(change.Removed, code)
		}
	}
	for code := range next {
		if !held[code] {
			return Change{}, authorization.ErrForbidden
		}
		if !old[code] {
			change.Added = append(change.Added, code)
		}
	}
	slices.Sort(change.Added)
	slices.Sort(change.Removed)
	return change, nil
}

// HoldsEffective checks a delegation candidate against the actor's authoritative
// Effective snapshot. The snapshot must come from authorization.Service.Effective
// in the current authority transaction, never from request data or cached grants.
// A project namespace by itself does not authorize delegation.
func HoldsEffective(effective []authconstants.PermissionCode, code authconstants.PermissionCode) bool {
	return authhelpers.IsDelegationCandidate(code) && slices.Contains(effective, code)
}
