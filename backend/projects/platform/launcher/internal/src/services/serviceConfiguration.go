// Package services owns Launcher-provided service configuration APIs.
package services

import (
	"context"
	"net/http"

	platformbootstrap "grovehub/libs/platform/bootstrap"
)

type Configuration struct {
	Name                 string   `json:"name"`
	Dependencies         []string `json:"dependencies"`
	DeferredDependencies []string `json:"deferredDependencies,omitempty"`
}

type ServiceConfiguration interface {
	GetAll() []Configuration
	Routes() platformbootstrap.Routes
	VerifyWorkload(context.Context, *http.Request) (context.Context, error)
}
