package errorcode

const (
	InvalidConnectionMessage  = "invalid integration connection"
	ConnectionNotReadyMessage = "provider authorization is not implemented"
	OAuthUnavailableMessage   = "provider OAuth is not configured"
	OAuthInvalidMessage       = "invalid OAuth callback"
	ConnectionInactiveMessage = "connection not active"
	PushUnavailableMessage    = "Gmail Pub/Sub push is not configured"
)
