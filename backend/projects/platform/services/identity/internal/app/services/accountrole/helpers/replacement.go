package helpers

import (
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"slices"
	"strings"

	"github.com/google/uuid"

	"grovehub/services/identity/internal/app/repository/accountrole"
)

func NormalizeReplacement(request accountrole.Replacement) (accountrole.Replacement, error) {
	if strings.TrimSpace(request.TenantID) == "" || strings.TrimSpace(request.TenantID) != request.TenantID {
		return accountrole.Replacement{}, accountrole.ErrScopeRequired
	}
	if request.Version < 1 || len(request.SecondaryRoleIDs) > 20 || len(request.RoleVersions) > 42 {
		return accountrole.Replacement{}, accountrole.ErrInvalidAssignment
	}
	for _, value := range []string{request.ActorID, request.AccountID, request.PrimaryRoleID} {
		if !canonicalID(value) {
			return accountrole.Replacement{}, accountrole.ErrInvalidAssignment
		}
	}
	seen := map[string]bool{request.PrimaryRoleID: true}
	for _, id := range request.SecondaryRoleIDs {
		if !canonicalID(id) || seen[id] {
			return accountrole.Replacement{}, accountrole.ErrInvalidAssignment
		}
		seen[id] = true
	}
	versions := make(map[string]bool)
	for _, item := range request.RoleVersions {
		if !canonicalID(item.RoleID) || item.Version < 1 || versions[item.RoleID] {
			return accountrole.Replacement{}, accountrole.ErrInvalidAssignment
		}
		versions[item.RoleID] = true
	}
	request.SecondaryRoleIDs = slices.Clone(request.SecondaryRoleIDs)
	slices.Sort(request.SecondaryRoleIDs)
	return request, nil
}

func canonicalID(value string) bool {
	id, err := uuid.Parse(value)
	return err == nil && id != uuid.Nil && id.String() == value
}

func RoleIDs(current accountrole.Assignment, request accountrole.Replacement) []string {
	ids := append([]string{}, current.SecondaryRoleIDs...)
	if current.PrimaryRoleID != "" {
		ids = append(ids, current.PrimaryRoleID)
	}
	ids = append(ids, request.PrimaryRoleID)
	ids = append(ids, request.SecondaryRoleIDs...)
	slices.Sort(ids)
	return slices.Compact(ids)
}

// ProposedRole reports whether a role remains in the requested assignment.
func ProposedRole(request accountrole.Replacement, roleID string) bool {
	return roleID == request.PrimaryRoleID || slices.Contains(request.SecondaryRoleIDs, roleID)
}

// ValidateTarget checks account eligibility and the optimistic account version.
func ValidateTarget(current accountrole.Assignment, request accountrole.Replacement) error {
	if current.Version != request.Version {
		return accountrole.ErrVersionConflict
	}
	if current.Status != domainconstants.Active && current.Status != domainconstants.PendingSetup {
		return accountrole.ErrIneligible
	}
	if current.PrimaryRoleID == "" && len(current.SecondaryRoleIDs) > 0 {
		return accountrole.ErrInvalidAssignment
	}
	return nil
}

// OrderedCandidates checks the exact union of current and proposed roles.
// The returned candidates follow canonical role-ID order for approval snapshots.
func OrderedCandidates(current accountrole.Assignment, request accountrole.Replacement, candidates []accountrole.Candidate) ([]accountrole.Candidate, error) {
	expected := RoleIDs(current, request)
	index := make(map[string]accountrole.Candidate, len(candidates))
	for _, candidate := range candidates {
		if _, exists := index[candidate.RoleID]; exists || candidate.Version < 1 {
			return nil, accountrole.ErrInvalidAssignment
		}
		index[candidate.RoleID] = candidate
	}
	if len(index) != len(expected) {
		return nil, accountrole.ErrNotFound
	}

	ordered := make([]accountrole.Candidate, 0, len(expected))
	for _, id := range expected {
		candidate, exists := index[id]
		if !exists {
			return nil, accountrole.ErrNotFound
		}
		ordered = append(ordered, candidate)
	}
	return ordered, nil
}

// ValidateEligibility applies to proposed roles only; removed roles may be inactive.
func ValidateEligibility(request accountrole.Replacement, candidate accountrole.Candidate) error {
	if ProposedRole(request, candidate.RoleID) && (candidate.Status != domainconstants.RoleActive || len(candidate.Codes) == 0) {
		return accountrole.ErrIneligible
	}
	return nil
}

// ValidateCandidates additionally enforces the approved role version snapshot
// at persistence time. Missing or malformed candidates invalidate that snapshot.
func ValidateCandidates(current accountrole.Assignment, request accountrole.Replacement, candidates []accountrole.Candidate) error {
	if err := ValidateTarget(current, request); err != nil {
		return err
	}
	ordered, err := OrderedCandidates(current, request, candidates)
	if err != nil || len(ordered) != len(request.RoleVersions) {
		return accountrole.ErrVersionConflict
	}
	versions := make(map[string]int64, len(request.RoleVersions))
	for _, item := range request.RoleVersions {
		if _, exists := versions[item.RoleID]; exists || item.Version < 1 {
			return accountrole.ErrVersionConflict
		}
		versions[item.RoleID] = item.Version
	}
	for _, candidate := range ordered {
		if versions[candidate.RoleID] != candidate.Version {
			return accountrole.ErrVersionConflict
		}
	}
	for _, candidate := range ordered {
		if err := ValidateEligibility(request, candidate); err != nil {
			return err
		}
	}
	return nil
}
