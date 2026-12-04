package routepolicy

import (
	"grovehub/services/identity/internal/app/constants/permission"
)

type Rule struct {
	Permission          permission.Code
	SelfService         bool
	BlockedUntilCutover bool
	ScopedRead          bool
	ScopedMutation      bool
}

var rules = map[string]Rule{
	"POST /audit/protected/search":                                {ScopedRead: true},
	AuditTenantSearch:                                             {Permission: permission.AuditView},
	RoleCreate:                                                    {Permission: permission.RoleCreate},
	RoleUpdate:                                                    {Permission: permission.RoleUpdate},
	"GET /identity/protected/capabilities/me":                     {ScopedRead: true},
	CapabilityPermissions:                                         {Permission: permission.PermissionView},
	"POST /identity/protected/approvals/lifecycle":                {ScopedMutation: true},
	ApprovalPermissions:                                           {Permission: permission.RolePermissionManage},
	ApprovalAssignments:                                           {Permission: permission.AccountRoleAssign},
	"POST /identity/protected/approvals/{requestId}/approve":      {ScopedMutation: true},
	"POST /identity/protected/approvals/{requestId}/reject":       {ScopedMutation: true},
	"POST /identity/protected/approvals/{requestId}/cancel":       {ScopedMutation: true},
	"POST /identity/protected/approvals/{requestId}/execute":      {BlockedUntilCutover: true},
	RoleSearch:                                                    {Permission: permission.RoleView},
	RoleGet:                                                       {Permission: permission.RoleView},
	RolePermissions:                                               {Permission: permission.RolePermissionView},
	"POST /identity/protected/roles/{roleId}/permissions/preview": {Permission: permission.RolePermissionManage},
	AccountRoleGet:                                                {Permission: permission.AccountRoleView},
	"POST /identity/protected/account-roles/{accountId}/preview":  {Permission: permission.AccountRoleAssign},
	"POST /identity/protected/approvals/history/search":           {ScopedRead: true},
	"POST /identity/protected/approvals/inbox/search":             {ScopedRead: true},
	"GET /identity/protected/approvals/inbox/count":               {ScopedRead: true},
	"GET /identity/protected/approvals/{requestId}":               {ScopedRead: true},

	AccountCreate:     {Permission: permission.AccountCreate, BlockedUntilCutover: true},
	AccountSearch:     {Permission: permission.AccountSearch},
	AccountRoles:      {Permission: permission.RoleView},
	AccountGet:        {Permission: permission.AccountView},
	AccountPerson:     {Permission: permission.AccountView},
	AccountUpdate:     {Permission: permission.AccountUpdate, BlockedUntilCutover: true},
	AccountSuspend:    {Permission: permission.AccountSuspend, BlockedUntilCutover: true},
	AccountActivate:   {Permission: permission.AccountActivate, BlockedUntilCutover: true},
	AccountDeactivate: {Permission: permission.AccountDeactivate, BlockedUntilCutover: true},
	AccountResend:     {Permission: permission.AccountResendInvitation, BlockedUntilCutover: true},

	"POST /identity/protected/auth/logout":                 {SelfService: true},
	"POST /identity/protected/auth/logout-all":             {SelfService: true},
	"POST /identity/protected/auth/change-password":        {SelfService: true},
	"POST /identity/protected/auth/reauthenticate":         {SelfService: true},
	"GET /identity/protected/auth/sessions":                {SelfService: true},
	"DELETE /identity/protected/auth/sessions/{sessionId}": {SelfService: true},
	"GET /identity/protected/auth/me":                      {SelfService: true},
}

func Lookup(pattern string) (Rule, bool) {
	rule, known := rules[pattern]
	return rule, known
}
