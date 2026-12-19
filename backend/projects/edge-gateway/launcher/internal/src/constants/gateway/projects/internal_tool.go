package projects

const (
	InternalToolName            = "internal-tool"
	InternalToolPrefix          = "/internal-tool"
	InternalToolDefaultHTTPURL  = "http://127.0.0.1:8003"
	InternalToolHTTPTargetEnv   = "INTERNAL_TOOL_HTTP_TARGET"
	InternalToolGRPCTargetEnv   = "INTERNAL_TOOL_GRPC_TARGET"
	InternalToolGRPCCACertEnv   = "INTERNAL_TOOL_GRPC_TLS_CA_FILE"
	InternalToolGRPCServicesEnv = "INTERNAL_TOOL_GRPC_SERVICES"
	InternalToolProjectIDEnv    = "INTERNAL_TOOL_PLATFORM_PROJECT_ID"
)
