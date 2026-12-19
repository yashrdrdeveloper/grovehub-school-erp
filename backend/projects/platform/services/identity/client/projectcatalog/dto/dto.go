// Package dto exposes Identity project catalog wire contracts without internal service access.
package dto

import (
	public "grovehub/services/identity/client/projectcatalog"
	internal "grovehub/services/identity/internal/app/dto/projectcatalog"
)

type (
	Feature             = public.Feature
	Permission          = public.Permission
	Request             = public.Request
	Result              = public.Result
	ActivationRequest   = public.ActivationRequest
	ActivationResult    = public.ActivationResult
	EntitlementRequest  = public.EntitlementRequest
	EntitlementResult   = public.EntitlementResult
	ProvisionRequest    = public.ProvisionRequest
	ProvisionResult     = public.ProvisionResult
	RegisterContract    = internal.RegisterRequest
	ActivateContract    = internal.ActivateRequest
	EntitlementContract = internal.EntitlementRequest
	ProvisionContract   = internal.ProvisionRequest
)
