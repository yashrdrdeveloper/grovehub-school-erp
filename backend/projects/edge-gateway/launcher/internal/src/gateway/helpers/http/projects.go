package httphelpers

import (
	"fmt"
	"net/http/httputil"
	"net/url"
	"strings"

	gatewayconstants "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants/gateway"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

type projectProxy struct {
	prefix       string
	projectID    string
	setProjectID bool
	proxy        *httputil.ReverseProxy
}

func createProjectProxies(projects []contracts.HTTPProject) ([]projectProxy, error) {
	proxies := make([]projectProxy, 0, len(projects))
	seen := make(map[string]struct{}, len(projects))
	for _, project := range projects {
		if err := validatePrefix(project.Prefix); err != nil {
			return nil, err
		}
		target, err := parseTarget(project.Target)
		if err != nil {
			return nil, fmt.Errorf("invalid HTTP target for prefix %s", project.Prefix)
		}
		if _, duplicate := seen[project.Prefix]; duplicate {
			return nil, fmt.Errorf("duplicate project prefix %q", project.Prefix)
		}
		seen[project.Prefix] = struct{}{}
		proxies = append(proxies, projectProxy{
			prefix: project.Prefix, projectID: project.ProjectID, setProjectID: project.SetProjectID,
			proxy: newProjectProxy(project.Prefix, target, project.ProjectID, project.SetProjectID),
		})
	}
	return proxies, nil
}

func validatePrefix(prefix string) error {
	if !strings.HasPrefix(prefix, "/") || prefix == "/" || strings.Contains(prefix[1:], "/") {
		return fmt.Errorf("invalid project prefix %q", prefix)
	}
	return nil
}

func parseTarget(value string) (*url.URL, error) {
	target, err := url.Parse(value)
	if err != nil || target == nil || (target.Scheme != gatewayconstants.HTTPProtocol && target.Scheme != gatewayconstants.HTTPSProtocol) || target.Host == "" || target.User != nil || (target.Path != "" && target.Path != "/") || target.RawQuery != "" || target.Fragment != "" {
		return nil, fmt.Errorf("target must be an absolute HTTP(S) URL")
	}
	return target, nil
}
