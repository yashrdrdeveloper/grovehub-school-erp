package constants

const (
	AcceptHeader            = "Accept"
	AuthorizationHeader     = "Authorization"
	ContentTypeHeader       = "Content-Type"
	CookieHeader            = "Cookie"
	CorrelationIDHeader     = "X-Correlation-ID"
	CSRFTokenHeader         = "X-CSRF-Token"
	IdentityProofHeader     = "X-GH-Identity-Proof"
	IdempotencyKeyHeader    = "Idempotency-Key"
	OriginHeader            = "Origin"
	ProjectIDHeader         = "X-GH-Project-ID"
	RequestIDHeader         = "X-Request-ID"
	TenantIDHeader          = "X-GH-Tenant-ID"
	TraceIDHeader           = "X-Trace-ID"
	TraceparentHeader       = "Traceparent"
	TracestateHeader        = "Tracestate"
	ForwardedHostHeader     = "X-Forwarded-Host"
	ForwardedProtoHeader    = "X-Forwarded-Proto"
	CustomMetadataPrefix    = "X-GH-Meta-"
	MaxCustomMetadataFields = 16
	MaxCustomMetadataBytes  = 16 << 10
)
