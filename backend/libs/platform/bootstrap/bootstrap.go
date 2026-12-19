// Package bootstrap exposes shared Platform registration and runtime contracts.
package bootstrap

import (
	"context"

	"grovehub/libs/platform/bootstrap/internal/src/constants"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
	routehelpers "grovehub/libs/platform/bootstrap/internal/src/helpers/routes"
	capabilitiesimpl "grovehub/libs/platform/bootstrap/internal/src/operations/capabilities/impl"
	lifecycleimpl "grovehub/libs/platform/bootstrap/internal/src/operations/lifecycle/impl"
	registrationimpl "grovehub/libs/platform/bootstrap/internal/src/operations/registration/impl"
	workersimpl "grovehub/libs/platform/bootstrap/internal/src/operations/workers/impl"
	"grovehub/libs/platform/command"
)

type (
	DatabaseTarget                          = contracts.DatabaseTarget
	Migration[D any]                        = contracts.Migration[D]
	Service[D any]                          = contracts.Service[D]
	Registration[D any]                     = registrationimpl.OperatorRegistration[D]
	RouteAccess                             = contracts.RouteAccess
	RouteExposure                           = contracts.RouteExposure
	RoutePolicy                             = contracts.RoutePolicy
	Route                                   = contracts.Route
	Routes                                  = contracts.Routes
	Runtime                                 = contracts.Runtime
	GRPCRegistrar                           = contracts.GRPCRegistrar
	Bootstrap[D any, R Runtime]             = contracts.Bootstrap[D, R]
	BootstrapRegistration[D any, R Runtime] = registrationimpl.BootstrapRegistration[D, R]
	Entry                                   = contracts.Entry
	CapabilityDefinition                    = contracts.CapabilityDefinition
)

const (
	BusinessDatabase = constants.BusinessDatabase
	AuditDatabase    = constants.AuditDatabase
	Public           = constants.Public
	Protected        = constants.Protected
	Restricted       = constants.Restricted
	External         = constants.External
	Internal         = constants.Internal
)

var (
	ErrDuplicateService = contracts.ErrDuplicateService
	ErrDuplicateRoute   = contracts.ErrDuplicateRoute
	ErrMissingRoute     = contracts.ErrMissingRoute
)

var lifecycle = lifecycleimpl.New()

func NewRegistration[D any](name string, registerCommands func(command.Database[D]) map[string]command.Command, migration Migration[D]) Service[D] {
	return registrationimpl.NewOperator(name, registerCommands, migration)
}

func NewBootstrap[D any, R Runtime](build func(context.Context, D) (R, error)) Bootstrap[D, R] {
	return registrationimpl.NewRuntime(build)
}

var (
	ValidateRoutes      = routehelpers.Validate
	BuildAll            = lifecycle.BuildAll
	CollectRoutes       = lifecycle.CollectRoutes
	CollectCapabilities = capabilitiesimpl.Collect
)

type Workers = workersimpl.Workers

var ErrContextRequired = workersimpl.ErrContextRequired
var ErrNotStarted = workersimpl.ErrNotStarted
var ErrClosed = workersimpl.ErrClosed
var ErrWorkerStopped = workersimpl.ErrWorkerStopped

var (
	StartAll = lifecycle.StartAll
	ReadyAll = lifecycle.ReadyAll
	CloseAll = lifecycle.CloseAll
)
