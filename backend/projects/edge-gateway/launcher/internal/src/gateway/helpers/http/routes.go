package httphelpers

import (
	"net/http"
	"strings"

	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants/gateway"
	"github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/contracts"
)

func NewHTTPHandler(projects []contracts.HTTPProject) (http.Handler, error) {
	proxies, err := createProjectProxies(projects)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == gateway.HealthPath && request.Method == http.MethodGet {
			writer.WriteHeader(http.StatusOK)
			_, _ = writer.Write([]byte("ok\n"))
			return
		}
		for _, project := range proxies {
			if request.URL.Path == project.prefix || strings.HasPrefix(request.URL.Path, project.prefix+"/") {
				if !customMetadataWithinLimits(request.Header) {
					http.Error(writer, http.StatusText(http.StatusRequestHeaderFieldsTooLarge), http.StatusRequestHeaderFieldsTooLarge)
					return
				}
				project.proxy.ServeHTTP(writer, request)
				return
			}
		}
		http.NotFound(writer, request)
	}), nil
}
