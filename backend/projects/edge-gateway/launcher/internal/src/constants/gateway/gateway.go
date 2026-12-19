package gateway

const (
	HealthPath             = "/health"
	HTTPProtocol           = "http"
	HTTPSProtocol          = "https"
	DefaultHTTPAddress     = "127.0.0.1:8000"
	HTTPAddressEnvironment = "EDGE_HTTP_ADDR"
	GRPCAddressEnvironment = "EDGE_GRPC_ADDR"
	GRPCCertEnvironment    = "EDGE_GRPC_TLS_CERT_FILE"
	GRPCKeyEnvironment     = "EDGE_GRPC_TLS_KEY_FILE"
)
