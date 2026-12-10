package impl_test

import (
	"context"
	"errors"
	"testing"

	coresearch "grovehub/libs/core/search"
	"grovehub/libs/platform/session"
	"grovehub/services/audit/internal/app/accessor/identity"
	definitions "grovehub/services/audit/internal/app/constants/error"
	dto "grovehub/services/audit/internal/app/dto/activity"
	"grovehub/services/audit/internal/app/entity"
	activitymapper "grovehub/services/audit/internal/app/mappers/activity/impl"
	"grovehub/services/audit/internal/app/services/activity"
	"grovehub/services/audit/internal/app/services/activity/impl"
	activityvalidator "grovehub/services/audit/internal/app/validators/activity/impl"
)

const project = "11111111-1111-4111-8111-111111111111"
const tenant = "22222222-2222-4222-8222-222222222222"
const account = "33333333-3333-4333-8333-333333333333"

func newService(repo *repository, access *authorizer) activity.Service {
	return impl.New(repo, access, activityvalidator.New(), activitymapper.NewActivityMapper())
}

type authorizer struct {
	deny  bool
	calls int
}

func (a *authorizer) Check(_ context.Context, request identity.CheckRequest) (identity.CheckResponse, error) {
	a.calls++
	if len(request.Permissions) != 1 {
		return identity.CheckResponse{}, errors.New("unexpected permission request")
	}
	if request.Permissions[0] != "AUDIT_ACTIVITY_VIEW" {
		return identity.CheckResponse{}, errors.New("unexpected permission code")
	}
	return identity.CheckResponse{Permissions: []identity.Decision{{Code: request.Permissions[0], Allowed: !a.deny}}}, nil
}

func (a *authorizer) Register(context.Context, identity.Registration) (identity.RegistrationResult, error) {
	return identity.RegistrationResult{}, nil
}

func (*authorizer) AccessVerifier() session.AccessVerifier { return nil }

type repository struct {
	rows                  coresearch.QueryResult[entity.Activity]
	err                   error
	calls                 int
	project, tenant, self string
}

func (*repository) Insert(context.Context, entity.Activity) error { return nil }

func (r *repository) Search(_ context.Context, project, tenant, self string, _ coresearch.Query[string]) (coresearch.QueryResult[entity.Activity], error) {
	r.calls++
	r.project, r.tenant, r.self = project, tenant, self
	return r.rows, r.err
}

func actorContext() context.Context {
	return session.WithPrincipal(context.Background(), session.Principal{
		ProjectID: project, TenantID: tenant, AccountID: account, SessionID: "session",
	})
}

func TestAuditSearchAuthorization(t *testing.T) {
	for _, tc := range []struct {
		name, scope string
		ctx         context.Context
		deny        bool
		allow       bool
	}{
		{"missing actor", "", context.Background(), false, false},
		{"tenant denied", "", actorContext(), true, false},
		{"self permitted", "ME", actorContext(), true, true},
		{"tenant permitted", "", actorContext(), false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &authorizer{deny: tc.deny}
			r := &repository{}
			_, err := newService(r, a).Search(tc.ctx, dto.Search{Scope: tc.scope})
			if !tc.allow {
				if err != definitions.ErrForbidden || r.calls != 0 {
					t.Fatalf("unauthorized search reached repository: %v", err)
				}
				return
			}
			if err != nil || r.calls != 1 || r.project != project || r.tenant != tenant {
				t.Fatalf("authorized search not scoped correctly: %v", err)
			}
			if tc.scope == "ME" && (r.self != account || a.calls != 0) {
				t.Fatal("self search was not restricted to the actor")
			}
			if tc.scope == "" && (r.self != "" || a.calls != 1) {
				t.Fatal("tenant search did not require tenant-wide authorization")
			}
		})
	}
}

func TestAuditSearchPageAndErrors(t *testing.T) {
	r := &repository{}
	a := &authorizer{}
	s := newService(r, a)
	if _, err := s.Search(actorContext(), dto.Search{Scope: "invalid"}); err == nil || r.calls != 0 {
		t.Fatal("invalid search reached storage")
	}
	r.err = errors.New("storage unavailable")
	if _, err := s.Search(actorContext(), dto.Search{}); err == nil {
		t.Fatal("storage error suppressed")
	}
	r.err = nil
	r.rows = coresearch.QueryResult[entity.Activity]{
		Items:   []entity.Activity{{AuditID: account}},
		HasNext: true,
	}
	input := dto.Search{Request: coresearch.Request{PageInfo: coresearch.PageRequest{PageNumber: 1, RowSize: 1}}}
	page, err := s.Search(actorContext(), input)
	if err != nil || len(page.Items) != 1 || !page.PageInfo.HasNext || page.PageInfo.NextCursor == "" {
		t.Fatalf("invalid page: %+v, %v", page, err)
	}
	cursor, err := coresearch.DecodeCursor(page.PageInfo.NextCursor)
	if err != nil || cursor.CursorId != account || cursor.PageNumber != 2 {
		t.Fatalf("invalid continuation: %+v, %v", cursor, err)
	}
	r.rows.HasNext = false
	page, err = s.Search(actorContext(), input)
	if err != nil || page.PageInfo.NextCursor != "" {
		t.Fatal("terminal page contains a continuation")
	}
	for _, unavailable := range []activity.Service{newService(nil, a), newService(r, nil)} {
		if _, err := unavailable.Search(actorContext(), input); err != definitions.ErrForbidden {
			t.Fatal("missing dependency accepted")
		}
	}
}
