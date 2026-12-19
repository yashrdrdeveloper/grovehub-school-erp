package edgegateway_test

import (
	"strconv"
	"testing"

	"grovehub/libs/core/edgegateway"
)

func TestForwardedHeadersAndCustomMetadataLimits(t *testing.T) {
	if !edgegateway.IsForwardedHeader("authorization") || edgegateway.IsForwardedHeader("x-untrusted") {
		t.Fatal("forwarded header allowlist is incorrect")
	}
	if !edgegateway.IsCustomMetadataHeader("x-gh-meta-team") || edgegateway.IsCustomMetadataHeader("x-other-team") {
		t.Fatal("custom metadata prefix matching is incorrect")
	}
	if !edgegateway.CustomMetadataWithinLimits(map[string][]string{"x-gh-meta-team": {"platform"}}) {
		t.Fatal("expected valid metadata to fit limits")
	}
	large := make(map[string][]string, edgegateway.MaxCustomMetadataFields+1)
	for index := 0; index <= edgegateway.MaxCustomMetadataFields; index++ {
		large["x-gh-meta-"+strconv.Itoa(index)] = []string{"value"}
	}
	if edgegateway.CustomMetadataWithinLimits(large) {
		t.Fatal("expected metadata field limit to be enforced")
	}
}
