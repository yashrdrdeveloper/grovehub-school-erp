package httphelpers

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"grovehub/libs/core/edgegateway"

	gatewayconstants "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/edge-gateway/launcher/internal/src/constants/gateway"
)

func newProjectProxy(prefix string, target *url.URL, projectID string, setProjectID bool) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
			path := strings.TrimPrefix(request.In.URL.Path, prefix)
			if path == "" {
				path = "/"
			}
			request.Out.URL.Path = path
			request.Out.URL.RawPath = ""
			request.Out.Host = target.Host
			request.Out.Header = make(http.Header)
			copyAllowedHeaders(request.Out.Header, request.In.Header)
			if setProjectID {
				request.Out.Header.Del(edgegateway.ProjectIDHeader)
				request.Out.Header.Del(edgegateway.TenantIDHeader)
				if projectID != "" {
					request.Out.Header.Set(edgegateway.ProjectIDHeader, projectID)
				}
			}
			request.Out.Header.Set(edgegateway.ForwardedHostHeader, request.In.Host)
			request.Out.Header.Set(edgegateway.ForwardedProtoHeader, forwardedProtocol(request.In))
		},
		ErrorHandler: func(writer http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(writer, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		},
	}
}

func forwardedProtocol(request *http.Request) string {
	if request.TLS != nil {
		return gatewayconstants.HTTPSProtocol
	}
	return gatewayconstants.HTTPProtocol
}
