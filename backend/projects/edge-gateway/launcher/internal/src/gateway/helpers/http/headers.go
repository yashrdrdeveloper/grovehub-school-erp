package httphelpers

import (
	"net/http"

	"grovehub/libs/core/edgegateway"
)

func copyAllowedHeaders(destination, source http.Header) {
	for _, name := range edgegateway.ForwardedHeaders() {
		for _, value := range source.Values(name) {
			destination.Add(name, value)
		}
	}
	for name, values := range source {
		if !edgegateway.IsCustomMetadataHeader(name) {
			continue
		}
		for _, value := range values {
			destination.Add(name, value)
		}
	}
}

func customMetadataWithinLimits(source http.Header) bool {
	return edgegateway.CustomMetadataWithinLimits(map[string][]string(source))
}
