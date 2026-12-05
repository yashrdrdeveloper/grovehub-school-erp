package routepolicy

import (
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
)

type Rule struct {
	Permission          authconstants.PermissionCode
	SelfService         bool
	BlockedUntilCutover bool
	ScopedRead          bool
	ScopedMutation      bool
}

var rules = map[string]Rule{
	"POST /audit/protected/search": {ScopedRead: true},
	AuditTenantSearch:              {Permission: authconstants.AuditView},
	RoleCreate:                     {Permission: authconstants.RoleCreate},
	RoleUpdate:                     {Permission: authconstants.RoleUpdate},
	"GET /identity/protected/capabilities/me":                     {ScopedRead: true},
	CapabilityPermissions:                                         {Permission: authconstants.PermissionView},
	"POST /identity/protected/approvals/lifecycle":                {ScopedMutation: true},
	ApprovalPermissions:                                           {Permission: authconstants.RolePermissionManage},
	ApprovalAssignments:                                           {Permission: authconstants.AccountRoleAssign},
	"POST /identity/protected/approvals/{requestId}/approve":      {ScopedMutation: true},
	"POST /identity/protected/approvals/{requestId}/reject":       {ScopedMutation: true},
	"POST /identity/protected/approvals/{requestId}/cancel":       {ScopedMutation: true},
	ApprovalExecute:                                               {BlockedUntilCutover: true},
	RoleSearch:                                                    {Permission: authconstants.RoleView},
	RoleGet:                                                       {Permission: authconstants.RoleView},
	RolePermissions:                                               {Permission: authconstants.RolePermissionView},
	"POST /identity/protected/roles/{roleId}/permissions/preview": {Permission: authconstants.RolePermissionManage},
	AccountRoleGet:                                                {Permission: authconstants.AccountRoleView},
	"POST /identity/protected/account-roles/{accountId}/preview":  {Permission: authconstants.AccountRoleAssign},
	"POST /identity/protected/approvals/history/search":           {ScopedRead: true},
	"POST /identity/protected/approvals/inbox/search":             {ScopedRead: true},
	"GET /identity/protected/approvals/inbox/count":               {ScopedRead: true},
	"GET /identity/protected/approvals/{requestId}":               {ScopedRead: true},

	AccountCreate:     {Permission: authconstants.AccountCreate, BlockedUntilCutover: true},
	AccountSearch:     {Permission: authconstants.AccountSearch},
	AccountRoles:      {Permission: authconstants.RoleView},
	AccountGet:        {Permission: authconstants.AccountView},
	AccountPerson:     {Permission: authconstants.AccountView},
	AccountUpdate:     {Permission: authconstants.AccountUpdate, BlockedUntilCutover: true},
	AccountSuspend:    {Permission: authconstants.AccountSuspend, BlockedUntilCutover: true},
	AccountActivate:   {Permission: authconstants.AccountActivate, BlockedUntilCutover: true},
	AccountDeactivate: {Permission: authconstants.AccountDeactivate, BlockedUntilCutover: true},
	AccountResend:     {Permission: authconstants.AccountResendInvitation, BlockedUntilCutover: true},

	AuthLogout:    {SelfService: true},
	AuthLogoutAll: {SelfService: true},
	"POST /identity/protected/auth/change-password": {SelfService: true},
	"POST /identity/protected/auth/reauthenticate":  {SelfService: true},
	"GET /identity/protected/auth/sessions":         {SelfService: true},
	AuthRevokeSession:                               {SelfService: true},
	"GET /identity/protected/auth/me":               {SelfService: true},
}

func Lookup(pattern string) (Rule, bool) {
	rule, known := rules[pattern]
	return rule, known
}
