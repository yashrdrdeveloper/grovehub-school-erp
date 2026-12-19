package contracts

type EdgeConfig struct {
	HTTPAddress  string
	GRPCAddress  string
	GRPCCertFile string
	GRPCKeyFile  string
	Projects     []Project
}
