package lifecycle_test

import (
	"context"
	domainconstants "grovehub/services/identity/internal/app/constants/domain"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"grovehub/services/identity/internal/app/entity"
	"grovehub/services/identity/internal/app/repository/permission"
	"grovehub/services/identity/internal/app/repository/role"
	"grovehub/services/identity/internal/app/services/authorization"
	"grovehub/services/identity/internal/app/services/authorization/authority"
	lifecycle "grovehub/services/identity/internal/app/services/role/operations/lifecycle/impl"
)

func TestLifecycle(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Role Lifecycle Suite")
}

type guard struct {
	tenant string
	after  error
}

func (g *guard) Run(ctx context.Context, tenantID string, operation func(context.Context) error) error {
	g.tenant = tenantID
	if err := operation(ctx); err != nil {
		return err
	}
	return g.after
}

type writer struct {
	request role.Transition
	calls   int
	state   *state
}

func (w *writer) Transition(ctx context.Context, request role.Transition) error {
	w.calls++
	w.request = request
	w.state.current.Status = request.Status
	w.state.current.Version++
	return nil
}

type state struct{ current role.State }

func (s *state) LockState(context.Context, string, string) (role.State, error) { return s.current, nil }
func (s *state) FindByID(context.Context, string, string) (role.Detail, error) {
	return role.Detail{Role: entity.Role{Status: s.current.Status, Version: s.current.Version}}, nil
}
func (s *state) Permissions(context.Context, string, string) (role.PermissionSet, error) {
	return role.PermissionSet{}, nil
}

type assignmentCounter struct{}

func (assignmentCounter) CountForRole(context.Context, string, string) (int64, error) { return 0, nil }

type permissionCatalog struct{}

func (permissionCatalog) FindActiveForTenant(context.Context, string, string, string) (permission.TenantPermission, error) {
	return permission.TenantPermission{}, nil
}

type featureReader struct{}

func (featureReader) IsEnabled(context.Context, string, string) (bool, error) { return true, nil }

func newOperation(g *guard, w *writer) *state {
	s := &state{current: role.State{Status: domainconstants.RoleActive, Version: 1}}
	w.state = s
	return s
}

func operation(g *guard, w *writer) interface {
	Execute(context.Context, role.Transition) (role.Detail, error)
} {
	s := newOperation(g, w)
	return lifecycle.New(g, s, s, assignmentCounter{}, permissionCatalog{}, featureReader{}, w)
}

func request() role.Transition {
	return role.Transition{TenantID: "school", ActorID: "11111111-1111-4111-8111-111111111111", RoleID: "22222222-2222-4222-8222-222222222222", Version: 1, Status: domainconstants.RoleActive}
}

var _ = Describe("Execute", func() {
	It("runs the transition within the tenant authority guard", func() {
		g := &guard{}
		w := &writer{}
		req := request()
		req.Status = domainconstants.RoleInactive
		result, err := operation(g, w).Execute(context.Background(), req)
		Expect(err).NotTo(HaveOccurred())
		Expect(g.tenant).To(Equal("school"))
		Expect(w.request.Status).To(Equal(domainconstants.RoleInactive))
		Expect(result.Role.Version).To(Equal(int64(2)))
	})
	It("discards the result on a failed authority postcondition", func() {
		req := request()
		req.Status = domainconstants.RoleInactive
		result, err := operation(&guard{after: authority.ErrLastAdministrator}, &writer{}).Execute(context.Background(), req)
		Expect(err).To(MatchError(authority.ErrLastAdministrator))
		Expect(result).To(Equal(role.Detail{}))
	})
	It("rejects invalid transitions and absent dependencies", func() {
		w := &writer{}
		invalid := request()
		invalid.Status = "UNKNOWN"
		_, err := operation(&guard{}, w).Execute(context.Background(), invalid)
		Expect(err).To(MatchError(role.ErrInvalidTransition))
		_, err = lifecycle.New(nil, nil, nil, nil, nil, nil, nil).Execute(context.Background(), request())
		Expect(err).To(MatchError(authorization.ErrUnavailable))
		Expect(w.calls).To(BeZero())
	})
})
