package resend_test

import (
	"context"
	"errors"
	"testing"
	"time"

	authconstants "grovehub/services/identity/internal/app/constants/authorization"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	accountrole "grovehub/services/identity/internal/app/repository/accountrole"
	invitation "grovehub/services/identity/internal/app/repository/invitation"
	"grovehub/services/identity/internal/app/services/approvalpolicy"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	resendimpl "grovehub/services/identity/internal/app/services/registration/operations/resend/impl"
	"grovehub/services/identity/internal/app/services/security/principal"
)

type locker struct{}

func (locker) Run(ctx context.Context, _ string, operation func(context.Context) error) error {
	return operation(ctx)
}

type readiness struct{}

func (readiness) Require(context.Context, string) error { return nil }

type authorizer struct {
	effective []authconstants.PermissionCode
}

func (a authorizer) Require(context.Context, authconstants.PermissionCode) error { return nil }
func (a authorizer) Effective(context.Context) ([]authconstants.PermissionCode, error) {
	return a.effective, nil
}

type assignments struct {
	assignment accountrole.Assignment
	candidates []accountrole.Candidate
}

func (a assignments) Find(context.Context, string, string) (accountrole.Assignment, error) {
	return a.assignment, nil
}
func (a assignments) Candidates(context.Context, string, []string) ([]accountrole.Candidate, error) {
	return a.candidates, nil
}

type sender struct{ calls int }

func (s *sender) Queue(context.Context, string, accountrole.Assignment) error {
	s.calls++
	return nil
}

type cooldown struct{ recent bool }

func (c cooldown) RecentSetup(context.Context, string, time.Time) (bool, error) { return c.recent, nil }

var _ authority.Locker = locker{}
var _ approvalpolicy.Readiness = readiness{}
var _ authorization.Service = authorizer{}
var _ accountrole.Repository = assignments{}
var _ invitation.CooldownReader = cooldown{}

func TestExecuteQueuesOnlyEligiblePendingSetupAssignments(t *testing.T) {
	tests := []struct {
		name       string
		candidate  accountrole.Candidate
		wantError  error
		wantQueued int
	}{
		{
			name: "active role",
			candidate: accountrole.Candidate{
				RoleID: "role", Status: domainconstants.RoleActive,
				Codes: []authconstants.PermissionCode{authconstants.AccountView},
			},
			wantQueued: 1,
		},
		{
			name: "inactive role",
			candidate: accountrole.Candidate{
				RoleID: "role", Status: domainconstants.RoleInactive,
				Codes: []authconstants.PermissionCode{authconstants.AccountView},
			},
			wantError: accountrole.ErrIneligible,
		},
		{
			name: "role without permissions",
			candidate: accountrole.Candidate{
				RoleID: "role", Status: domainconstants.RoleActive,
			},
			wantError: accountrole.ErrIneligible,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			queued := &sender{}
			assignment := accountrole.Assignment{
				AccountID: "account", Status: domainconstants.PendingSetup, Version: 1,
				PrimaryRoleID: "role",
			}
			operation := resendimpl.NewNormalized(
				locker{}, readiness{}, authorizer{effective: []authconstants.PermissionCode{
					authconstants.AccountResendInvitation, authconstants.AccountView,
				}}, assignments{assignment: assignment, candidates: []accountrole.Candidate{test.candidate}},
				queued, cooldown{},
			)
			ctx := principal.With(context.Background(), principal.Principal{TenantID: "tenant", AccountID: "actor", SessionID: "session"})

			err := operation.Execute(ctx, assignment.AccountID)
			if !errors.Is(err, test.wantError) {
				t.Fatalf("Execute error = %v, want %v", err, test.wantError)
			}
			if queued.calls != test.wantQueued {
				t.Fatalf("queued invitations = %d, want %d", queued.calls, test.wantQueued)
			}
		})
	}
}
