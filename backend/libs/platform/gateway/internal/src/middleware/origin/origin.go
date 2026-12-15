package origin

import (
	"net/http"
	"net/url"
	"strings"
)

func ValidateConfigured(value string) bool {
	if value == "" {
		return true
	}
	parsed, err := url.Parse(value)
	return err == nil && parsed != nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Hostname() != "" && parsed.User == nil && parsed.Path == "" && parsed.RawQuery == "" && parsed.Fragment == ""
}

func Valid(allowed string, request *http.Request) bool {
	if request == nil {
		return false
	}
	values := request.Header.Values("Origin")
	if len(values) == 0 && (request.Method == http.MethodGet || request.Method == http.MethodHead) {
		return true
	}
	if len(values) != 1 || strings.TrimSpace(values[0]) == "" {
		return false
	}
	origin := values[0]
	if origin == allowed {
		return allowed != ""
	}
	configured, errConfigured := url.Parse(allowed)
	provided, errProvided := url.Parse(origin)
	if errConfigured != nil || errProvided != nil || configured == nil || provided == nil || configured.User != nil || provided.User != nil || configured.RawQuery != "" || provided.RawQuery != "" || configured.Fragment != "" || provided.Fragment != "" || configured.Path != "" || provided.Path != "" || configured.Port() == "" || configured.Port() != provided.Port() || configured.Scheme != provided.Scheme {
		return false
	}
	loopback := func(host string) bool { return host == "localhost" || host == "127.0.0.1" }
	return configured.Scheme == "http" && loopback(configured.Hostname()) && loopback(provided.Hostname())
}
