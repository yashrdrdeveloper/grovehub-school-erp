package constants

import "time"

const (
	MaximumOAuthResponseBodyBytes = 32768
	DefaultProviderHTTPTimeout    = 20 * time.Second
	OAuthTokenHTTPStatusFormat    = "%s OAuth token response failed (HTTP %d)"
)
