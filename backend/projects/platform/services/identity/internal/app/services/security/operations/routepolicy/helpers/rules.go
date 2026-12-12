package helpers

import (
	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	routeconstants "grovehub/services/identity/internal/app/services/security/operations/routepolicy/constants"
)

var rules = map[string]routeconstants.Rule{
	routeconstants.RoleCreate:             {Permission: authconstants.RoleCreate},
	routeconstants.RoleUpdate:             {Permission: authconstants.RoleUpdate},
	routeconstants.CapabilityMe:           {ScopedRead: true},
	routeconstants.CapabilityPermissions:  {Permission: authconstants.PermissionView},
	routeconstants.ApprovalLifecycle:      {ScopedMutation: true},
	routeconstants.ApprovalPermissions:    {Permission: authconstants.RolePermissionManage},
	routeconstants.ApprovalAssignments:    {Permission: authconstants.AccountRoleAssign},
	routeconstants.ApprovalApprove:        {ScopedMutation: true},
	routeconstants.ApprovalReject:         {ScopedMutation: true},
	routeconstants.ApprovalCancel:         {ScopedMutation: true},
	routeconstants.ApprovalExecute:        {BlockedUntilCutover: true},
	routeconstants.RoleSearch:             {Permission: authconstants.RoleView},
	routeconstants.RoleGet:                {Permission: authconstants.RoleView},
	routeconstants.RolePermissions:        {Permission: authconstants.RolePermissionView},
	routeconstants.RolePermissionPreview:  {Permission: authconstants.RolePermissionManage},
	routeconstants.AccountRoleGet:         {Permission: authconstants.AccountRoleView},
	routeconstants.AccountRolePreview:     {Permission: authconstants.AccountRoleAssign},
	routeconstants.ApprovalHistorySearch:  {ScopedRead: true},
	routeconstants.ApprovalInboxSearch:    {ScopedRead: true},
	routeconstants.ApprovalInboxCount:     {ScopedRead: true},
	routeconstants.ApprovalRequestGet:     {ScopedRead: true},
	routeconstants.AccountCreate:          {Permission: authconstants.AccountCreate, BlockedUntilCutover: true},
	routeconstants.AccountSearch:          {Permission: authconstants.AccountSearch},
	routeconstants.AccountRoles:           {Permission: authconstants.RoleView},
	routeconstants.AccountGet:             {Permission: authconstants.AccountView},
	routeconstants.AccountPerson:          {Permission: authconstants.AccountView},
	routeconstants.AccountUpdate:          {Permission: authconstants.AccountUpdate, BlockedUntilCutover: true},
	routeconstants.AccountSuspend:         {Permission: authconstants.AccountSuspend, BlockedUntilCutover: true},
	routeconstants.AccountActivate:        {Permission: authconstants.AccountActivate, BlockedUntilCutover: true},
	routeconstants.AccountDeactivate:      {Permission: authconstants.AccountDeactivate, BlockedUntilCutover: true},
	routeconstants.AccountResend:          {Permission: authconstants.AccountResendInvitation, BlockedUntilCutover: true},
	routeconstants.AuthLogout:             {SelfService: true},
	routeconstants.AuthLogoutAll:          {SelfService: true},
	routeconstants.AuthenticationChange:   {SelfService: true},
	routeconstants.AuthenticationReauth:   {SelfService: true},
	routeconstants.AuthenticationSessions: {SelfService: true},
	routeconstants.AuthRevokeSession:      {SelfService: true},
	routeconstants.AuthenticationMe:       {SelfService: true},
}

func Lookup(pattern string) (routeconstants.Rule, bool) {
	rule, known := rules[pattern]
	return rule, known
}
