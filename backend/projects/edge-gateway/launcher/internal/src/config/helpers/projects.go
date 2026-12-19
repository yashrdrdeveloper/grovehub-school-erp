package helpers

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants/gateway"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

func projectFromEnv(environment projectEnvironment) (contracts.Project, bool, error) {
	httpValue := getEnvironment(environment.httpKey, environment.httpDefault)
	grpcTarget := getEnvironment(environment.grpcKey, "")
	if httpValue == "" && grpcTarget == "" {
		return contracts.Project{}, false, nil
	}
	project := contracts.Project{
		Name:          environment.name,
		Prefix:        environment.prefix,
		ProjectID:     getEnvironment(environment.projectIDKey, ""),
		SetProjectID:  environment.projectIDKey != "",
		GRPCTarget:    grpcTarget,
		GRPCTLSCAFile: getEnvironment(environment.caKey, ""),
		GRPCServices:  splitList(getEnvironment(environment.servicesKey, "")),
	}
	if httpValue != "" {
		target, err := parseHTTPTarget(httpValue)
		if err != nil {
			return contracts.Project{}, false, fmt.Errorf("invalid %s HTTP target: %w", environment.name, err)
		}
		project.HTTPTarget = target
	}
	if err := validateProject(project, environment.servicesKey); err != nil {
		return contracts.Project{}, false, err
	}
	return project, true, nil
}

func validateProject(project contracts.Project, servicesKey string) error {
	if project.GRPCTarget != "" && len(project.GRPCServices) == 0 {
		return fmt.Errorf("%s gRPC target requires at least one fully qualified service in %s", project.Name, servicesKey)
	}
	if project.GRPCTarget == "" && len(project.GRPCServices) > 0 {
		return fmt.Errorf("%s gRPC services require a gRPC target", project.Name)
	}
	for _, service := range project.GRPCServices {
		if service == "" || strings.ContainsAny(service, "/ \t\r\n") {
			return fmt.Errorf("invalid %s gRPC service name %q", project.Name, service)
		}
	}
	return nil
}

func parseHTTPTarget(value string) (*url.URL, error) {
	target, err := url.Parse(strings.TrimSpace(value))
	if err != nil || target == nil || (target.Scheme != gateway.HTTPProtocol && target.Scheme != gateway.HTTPSProtocol) || target.Host == "" || target.User != nil || (target.Path != "" && target.Path != "/") || target.RawQuery != "" || target.Fragment != "" {
		return nil, errors.New("target must be an absolute HTTP(S) URL without credentials, query, or fragment")
	}
	return target, nil
}

func splitList(value string) []string {
	var values []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}
