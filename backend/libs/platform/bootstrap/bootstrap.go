// Package bootstrap exposes shared Platform registration and runtime contracts.
package bootstrap

import (
	"context"
	"fmt"
	"sort"

	"grovehub/libs/platform/bootstrap/internal/src/constants"
	"grovehub/libs/platform/bootstrap/internal/src/contracts"
	routehelpers "grovehub/libs/platform/bootstrap/internal/src/helpers/routes"
	lifecycleimpl "grovehub/libs/platform/bootstrap/internal/src/operations/lifecycle/impl"
	registrationimpl "grovehub/libs/platform/bootstrap/internal/src/operations/registration/impl"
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

func ValidateRoutes(routes Routes) error { return routehelpers.Validate(routes) }

func BuildAll(ctx context.Context, entries []Entry) ([]Runtime, error) {
	return lifecycle.BuildAll(ctx, entries)
}

func CollectRoutes(runtimes []Runtime) (Routes, error) {
	return lifecycle.CollectRoutes(runtimes)
}

// CollectCapabilities derives the capability catalog from owning-service
// route metadata. It does not register capabilities or grant workloads.
func CollectCapabilities(runtimes []Runtime) ([]CapabilityDefinition, error) {
	byCode := make(map[string]string)
	for _, runtime := range runtimes {
		if runtime == nil {
			return nil, fmt.Errorf("cannot collect capabilities from a nil runtime")
		}
		for _, route := range runtime.Routes() {
			if route.Policy.Capability == "" {
				continue
			}
			code, target := route.Policy.Capability, route.Policy.TargetScope
			if code == "" || target == "" || (target != "PLATFORM" && target != "PROJECT" && target != "TENANT") {
				return nil, fmt.Errorf("invalid capability metadata on %s %s", route.Method, route.Pattern)
			}
			if previous, exists := byCode[code]; exists && previous != target {
				return nil, fmt.Errorf("capability %q has conflicting scopes %s and %s", code, previous, target)
			}
			byCode[code] = target
		}
	}
	result := make([]CapabilityDefinition, 0, len(byCode))
	for code, target := range byCode {
		result = append(result, CapabilityDefinition{Code: code, Scope: target})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result, nil
}

func StartAll(ctx context.Context, runtimes []Runtime) error {
	return lifecycle.StartAll(ctx, runtimes)
}

func ReadyAll(ctx context.Context, runtimes []Runtime) error {
	return lifecycle.ReadyAll(ctx, runtimes)
}

func CloseAll(ctx context.Context, runtimes []Runtime) error {
	return lifecycle.CloseAll(ctx, runtimes)
}
