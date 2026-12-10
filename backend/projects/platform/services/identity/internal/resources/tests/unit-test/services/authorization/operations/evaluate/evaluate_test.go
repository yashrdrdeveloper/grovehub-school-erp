package evaluate_test

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"testing"

	schoolgateway "grovehub/libs/platform/session"
	authconstants "grovehub/services/identity/internal/app/constants/authorization"

	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
	authorizationrepo "grovehub/services/identity/internal/app/services/authorization/readmodel"
)

func TestAllowed(t *testing.T) {
	principal := schoolgateway.Principal{AccountID: "account-1", TenantID: "school-1", SessionID: "session-1"}
	ctx := schoolgateway.WithPrincipal(context.Background(), principal)
	valid := func() authorizationrepo.Snapshot {
		return authorizationrepo.Snapshot{
			AccountID: "account-1",
			TenantID:  "school-1",
			Status:    domainconstants.Active,
			Roles: []authorizationrepo.RoleGrant{
				{RoleID: "primary", TenantID: "school-1", Active: true},
				{RoleID: "secondary", TenantID: "school-1", Active: true, Permissions: []authconstants.PermissionCode{authconstants.AccountSearch}},
			},
			Permissions: map[authconstants.PermissionCode]authorizationrepo.PermissionState{authconstants.AccountSearch: {Active: true, Feature: authconstants.AccountManagement}},
			Features:    map[authconstants.FeatureCode]authorizationrepo.FeatureState{authconstants.AccountManagement: {Active: true, Enabled: true}},
		}
	}

	if !evaluate.Allowed(ctx, authconstants.AccountSearch, valid()) {
		t.Fatal("an active secondary role must grant its registered permission")
	}

	cases := map[string]func(*authorizationrepo.Snapshot){
		"foreign tenant":          func(s *authorizationrepo.Snapshot) { s.TenantID = "school-2" },
		"foreign account":         func(s *authorizationrepo.Snapshot) { s.AccountID = "account-2" },
		"suspended account":       func(s *authorizationrepo.Snapshot) { s.Status = domainconstants.Suspended },
		"unregistered permission": func(s *authorizationrepo.Snapshot) { delete(s.Permissions, authconstants.AccountSearch) },
		"disabled permission": func(s *authorizationrepo.Snapshot) {
			s.Permissions[authconstants.AccountSearch] = authorizationrepo.PermissionState{Feature: authconstants.AccountManagement}
		},
		"missing feature association": func(s *authorizationrepo.Snapshot) {
			s.Permissions[authconstants.AccountSearch] = authorizationrepo.PermissionState{Active: true}
		},
		"disabled feature": func(s *authorizationrepo.Snapshot) {
			s.Features[authconstants.AccountManagement] = authorizationrepo.FeatureState{Active: true}
		},
		"inactive feature": func(s *authorizationrepo.Snapshot) {
			s.Features[authconstants.AccountManagement] = authorizationrepo.FeatureState{Enabled: true}
		},
		"missing entitlement": func(s *authorizationrepo.Snapshot) { delete(s.Features, authconstants.AccountManagement) },
		"foreign role":        func(s *authorizationrepo.Snapshot) { s.Roles[1].TenantID = "school-2" },
		"inactive role":       func(s *authorizationrepo.Snapshot) { s.Roles[1].Active = false },
		"no matching grant":   func(s *authorizationrepo.Snapshot) { s.Roles[1].Permissions = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			snapshot := valid()
			mutate(&snapshot)
			if evaluate.Allowed(ctx, authconstants.AccountSearch, snapshot) {
				t.Fatal("invalid snapshot must deny access")
			}
		})
	}
	if evaluate.Allowed(context.Background(), authconstants.AccountSearch, valid()) {
		t.Fatal("missing verified principal must deny access")
	}
	if evaluate.Allowed(ctx, authconstants.PermissionCode("UNKNOWN"), valid()) {
		t.Fatal("unknown capability must deny access")
	}
	self := valid()
	self.Roles[1].Permissions = []authconstants.PermissionCode{authconstants.AccountSelfView}
	self.Permissions[authconstants.AccountSelfView] = authorizationrepo.PermissionState{Active: true}
	if !evaluate.Allowed(ctx, authconstants.AccountSelfView, self) {
		t.Fatal("registered featureless capability must not require an entitlement")
	}
	self.Permissions[authconstants.AccountSelfView] = authorizationrepo.PermissionState{Active: true, Feature: authconstants.AccountManagement}
	if evaluate.Allowed(ctx, authconstants.AccountSelfView, self) {
		t.Fatal("unexpected feature association must deny access even when enabled")
	}
	principal.Admin = true
	if evaluate.Allowed(schoolgateway.WithPrincipal(context.Background(), principal), authconstants.AccountDeactivate, valid()) {
		t.Fatal("legacy admin flag must not bypass RBAC")
	}
}
