// Package contracts defines Platform service registration and runtime contracts.
package contracts

import (
	"context"
	"net/http"

	"google.golang.org/grpc"

	"grovehub/libs/platform/command"
)

type DatabaseTarget uint8

type Migration[D any] struct {
	Target DatabaseTarget
	Run    func(context.Context, D) error
}

type Service[D any] interface {
	Name() string
	Commands(command.Database[D]) map[string]command.Command
	Migration() Migration[D]
}

type RouteAccess string
type RouteExposure string

type RoutePolicy struct {
	Capability           string
	TargetScope          string
	TargetProjectSource  string
	TargetTenantSource   string
	RequireActor         bool
	RequireAuthorization bool
	RequireWorkload      bool
	// RequireProvider identifies external-provider credentials handled by the
	// owning service verifier. It is distinct from Registry capability auth.
	RequireProvider      bool
	RequireIdentityProof bool
	IdentityProofTarget  string
	RequireCSRF          bool
	// AuthorizationRoute explicitly binds a restricted alias to the canonical
	// service policy used for its delegated actor authorization.
	AuthorizationRoute string
}

type Route struct {
	Service   string
	Method    string
	Pattern   string
	Handler   http.Handler
	Access    RouteAccess
	Exposure  RouteExposure
	Policy    RoutePolicy
	RateLimit int
	// RateLimitKey identifies a shared quota across canonical and alias routes.
	RateLimitKey string
	// ExternalSessionVerifier allows a service at a separate application boundary
	// to verify the access proof with its authoritative Identity provider. It
	// verifies authentication only and does not create a local session principal.
	ExternalSessionVerifier func(context.Context, string) error
	// WorkloadVerifier is supplied by the owning service when its route needs
	// workload authentication. The shared gateway only invokes this generic port.
	WorkloadVerifier func(context.Context, *http.Request, RoutePolicy) (context.Context, error)
	// IdentityProofAdapter is owned by the service that interprets the proof.
	IdentityProofAdapter func(http.ResponseWriter, *http.Request, RoutePolicy, context.Context) bool
}

// CapabilityDefinition is provider-owned metadata collected from route
// descriptors for trusted Registry catalog provisioning. It never grants access.
type CapabilityDefinition struct {
	Code  string
	Scope string
}

type Routes []Route

type Runtime interface {
	Routes() Routes
	Start(startup context.Context, workers context.Context) error
	Ready(context.Context) error
	Close(context.Context) error
}

// GRPCRegistrar is optionally implemented by service runtimes that own gRPC
// APIs. The owning service registers its generated service handlers directly
// with the project Launcher-owned server.
type GRPCRegistrar interface {
	RegisterGRPC(grpc.ServiceRegistrar)
}

type Bootstrap[D any, R Runtime] interface {
	Build(context.Context, D) (R, error)
}

type Entry struct {
	Name  string
	Build func(context.Context) (Runtime, error)
}
