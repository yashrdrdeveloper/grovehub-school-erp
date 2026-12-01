package helpers

import (
	"net"
	"net/url"

	"grovehub/libs/core/utils"
)

// TrustedOrigin allows HTTP only for a genuine loopback development host.
func TrustedOrigin(value string) bool {
	origin, err := url.Parse(value)
	if err != nil || utils.IsEmpty(origin.Hostname()) || utils.IsNotNull(origin.User) ||
		utils.IsNotEmpty(origin.Path) || utils.IsNotEmpty(origin.RawPath) ||
		utils.IsNotEmpty(origin.RawQuery) || origin.ForceQuery || utils.IsNotEmpty(origin.Fragment) ||
		utils.IsNotEmpty(origin.Opaque) {
		return false
	}
	switch origin.Scheme {
	case "https":
		return true
	case "http":
		host := origin.Hostname()
		if utils.IsEqual(host, "localhost") {
			return true
		}
		address := net.ParseIP(host)
		return utils.IsNotNull(address) && address.IsLoopback()
	default:
		return false
	}
}

// TrustedProofURL accepts configured HTTPS links, never embedded credentials or
// fragments. It does not use any request-supplied redirect destination.
func TrustedProofURL(value string) bool {
	link, err := url.Parse(value)
	return err == nil && utils.IsEqual(link.Scheme, "https") &&
		utils.IsNotEmpty(link.Hostname()) && utils.IsNull(link.User) &&
		utils.IsEmpty(link.Fragment) && utils.IsEmpty(link.Opaque)
}
