// Package contracts defines Platform service registration and runtime contracts.
package contracts

import (
	"context"
	"net/http"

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
	RequireIdentityProof bool
	IdentityProofTarget  string
	RequireCSRF          bool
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
}

type Routes []Route

type Runtime interface {
	Routes() Routes
	Start(context.Context) error
	Ready(context.Context) error
	Close(context.Context) error
}

type Bootstrap[D any, R Runtime] interface {
	Build(context.Context, D) (R, error)
}

type Entry struct {
	Name  string
	Build func(context.Context) (Runtime, error)
}
