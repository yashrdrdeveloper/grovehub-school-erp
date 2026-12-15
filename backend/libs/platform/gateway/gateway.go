// Package gateway exposes the Platform Gateway contracts and constructor.
// Route execution and security middleware remain in internal implementation packages.
package gateway

import (
	"grovehub/libs/platform/gateway/internal/src/contracts"
	"grovehub/libs/platform/gateway/internal/src/impl"
	"grovehub/libs/platform/session"
)

type Config = contracts.Config
type RouteAuthorizer = session.ProtectedRouteAuthorizer
type Gateway = impl.Gateway

var New = impl.New
var ErrNoExternalRoute = contracts.ErrNoExternalRoute
