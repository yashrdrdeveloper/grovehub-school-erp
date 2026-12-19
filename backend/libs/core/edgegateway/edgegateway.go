// Package edgegateway defines the shared transport header policy for project routing.
package edgegateway

import (
	"strings"

	"grovehub/libs/core/edgegateway/internal/src/constants"
)

const (
	AcceptHeader            = constants.AcceptHeader
	AuthorizationHeader     = constants.AuthorizationHeader
	ContentTypeHeader       = constants.ContentTypeHeader
	CookieHeader            = constants.CookieHeader
	CorrelationIDHeader     = constants.CorrelationIDHeader
	CSRFTokenHeader         = constants.CSRFTokenHeader
	IdentityProofHeader     = constants.IdentityProofHeader
	IdempotencyKeyHeader    = constants.IdempotencyKeyHeader
	OriginHeader            = constants.OriginHeader
	ProjectIDHeader         = constants.ProjectIDHeader
	RequestIDHeader         = constants.RequestIDHeader
	TenantIDHeader          = constants.TenantIDHeader
	TraceIDHeader           = constants.TraceIDHeader
	TraceparentHeader       = constants.TraceparentHeader
	TracestateHeader        = constants.TracestateHeader
	ForwardedHostHeader     = constants.ForwardedHostHeader
	ForwardedProtoHeader    = constants.ForwardedProtoHeader
	CustomMetadataPrefix    = constants.CustomMetadataPrefix
	MaxCustomMetadataFields = constants.MaxCustomMetadataFields
	MaxCustomMetadataBytes  = constants.MaxCustomMetadataBytes
)

var forwardedHeaders = []string{
	AcceptHeader, AuthorizationHeader, ContentTypeHeader, CookieHeader,
	IdempotencyKeyHeader, OriginHeader, TraceparentHeader, TracestateHeader,
	CSRFTokenHeader, CorrelationIDHeader, RequestIDHeader, TraceIDHeader,
	IdentityProofHeader, ProjectIDHeader, TenantIDHeader,
}

// ForwardedHeaders returns the common allowlist without exposing mutable package state.
func ForwardedHeaders() []string {
	return append([]string(nil), forwardedHeaders...)
}

func IsForwardedHeader(name string) bool {
	for _, header := range forwardedHeaders {
		if strings.EqualFold(name, header) {
			return true
		}
	}
	return false
}

func IsCustomMetadataHeader(name string) bool {
	return strings.HasPrefix(strings.ToLower(name), strings.ToLower(CustomMetadataPrefix))
}

// CustomMetadataWithinLimits applies the same count and byte limits to HTTP and gRPC metadata.
func CustomMetadataWithinLimits(headers map[string][]string) bool {
	count, size := 0, 0
	for name, values := range headers {
		if !IsCustomMetadataHeader(name) {
			continue
		}
		count++
		for _, value := range values {
			size += len(name) + len(value)
		}
		if count > MaxCustomMetadataFields || size > MaxCustomMetadataBytes {
			return false
		}
	}
	return true
}
