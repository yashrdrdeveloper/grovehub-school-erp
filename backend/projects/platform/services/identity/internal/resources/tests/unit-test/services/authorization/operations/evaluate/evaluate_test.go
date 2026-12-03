package evaluate_test

import (
	"context"
	"testing"

	schoolgateway "grovehub/libs/platform/session"
	"grovehub/services/identity/internal/app/constants/feature"
	"grovehub/services/identity/internal/app/constants/permission"
	"grovehub/services/identity/internal/app/entity"
	authorizationrepo "grovehub/services/identity/internal/app/repository/authorization"
	"grovehub/services/identity/internal/app/services/authorization/operations/evaluate"
)

func TestAllowed(t *testing.T) {
	principal := schoolgateway.Principal{AccountID: "account-1", TenantID: "school-1", SessionID: "session-1"}
	ctx := schoolgateway.WithPrincipal(context.Background(), principal)
	valid := func() authorizationrepo.Snapshot {
		return authorizationrepo.Snapshot{
			AccountID: "account-1",
			TenantID:  "school-1",
			Status:    entity.Active,
			Roles: []authorizationrepo.RoleGrant{
				{RoleID: "primary", TenantID: "school-1", Active: true},
				{RoleID: "secondary", TenantID: "school-1", Active: true, Permissions: []permission.Code{permission.AccountSearch}},
			},
			Permissions: map[permission.Code]authorizationrepo.PermissionState{permission.AccountSearch: {Active: true, Feature: feature.AccountManagement}},
			Features:    map[feature.Code]authorizationrepo.FeatureState{feature.AccountManagement: {Active: true, Enabled: true}},
		}
	}

	if !evaluate.Allowed(ctx, permission.AccountSearch, valid()) {
		t.Fatal("an active secondary role must grant its registered permission")
	}

	cases := map[string]func(*authorizationrepo.Snapshot){
		"foreign tenant":          func(s *authorizationrepo.Snapshot) { s.TenantID = "school-2" },
		"foreign account":         func(s *authorizationrepo.Snapshot) { s.AccountID = "account-2" },
		"suspended account":       func(s *authorizationrepo.Snapshot) { s.Status = entity.Suspended },
		"unregistered permission": func(s *authorizationrepo.Snapshot) { delete(s.Permissions, permission.AccountSearch) },
		"disabled permission": func(s *authorizationrepo.Snapshot) {
			s.Permissions[permission.AccountSearch] = authorizationrepo.PermissionState{Feature: feature.AccountManagement}
		},
		"missing feature association": func(s *authorizationrepo.Snapshot) {
			s.Permissions[permission.AccountSearch] = authorizationrepo.PermissionState{Active: true}
		},
		"disabled feature": func(s *authorizationrepo.Snapshot) {
			s.Features[feature.AccountManagement] = authorizationrepo.FeatureState{Active: true}
		},
		"inactive feature": func(s *authorizationrepo.Snapshot) {
			s.Features[feature.AccountManagement] = authorizationrepo.FeatureState{Enabled: true}
		},
		"missing entitlement": func(s *authorizationrepo.Snapshot) { delete(s.Features, feature.AccountManagement) },
		"foreign role":        func(s *authorizationrepo.Snapshot) { s.Roles[1].TenantID = "school-2" },
		"inactive role":       func(s *authorizationrepo.Snapshot) { s.Roles[1].Active = false },
		"no matching grant":   func(s *authorizationrepo.Snapshot) { s.Roles[1].Permissions = nil },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			snapshot := valid()
			mutate(&snapshot)
			if evaluate.Allowed(ctx, permission.AccountSearch, snapshot) {
				t.Fatal("invalid snapshot must deny access")
			}
		})
	}
	if evaluate.Allowed(context.Background(), permission.AccountSearch, valid()) {
		t.Fatal("missing verified principal must deny access")
	}
	if evaluate.Allowed(ctx, permission.Code("UNKNOWN"), valid()) {
		t.Fatal("unknown capability must deny access")
	}
	self := valid()
	self.Roles[1].Permissions = []permission.Code{permission.AccountSelfView}
	self.Permissions[permission.AccountSelfView] = authorizationrepo.PermissionState{Active: true}
	if !evaluate.Allowed(ctx, permission.AccountSelfView, self) {
		t.Fatal("registered featureless capability must not require an entitlement")
	}
	self.Permissions[permission.AccountSelfView] = authorizationrepo.PermissionState{Active: true, Feature: feature.AccountManagement}
	if evaluate.Allowed(ctx, permission.AccountSelfView, self) {
		t.Fatal("unexpected feature association must deny access even when enabled")
	}
	principal.Admin = true
	if evaluate.Allowed(schoolgateway.WithPrincipal(context.Background(), principal), permission.AccountDeactivate, valid()) {
		t.Fatal("legacy admin flag must not bypass RBAC")
	}
}
