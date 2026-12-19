package contracts

import "net/url"

type Project struct {
	Name          string
	Prefix        string
	ProjectID     string
	SetProjectID  bool
	HTTPTarget    *url.URL
	GRPCTarget    string
	GRPCTLSCAFile string
	GRPCServices  []string
}
