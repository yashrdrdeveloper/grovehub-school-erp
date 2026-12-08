package constants

const (
	AuthorizationHeader                 = "Authorization"
	CookieHeader                        = "Cookie"
	IdentityProofHeader                 = "X-GH-Identity-Proof"
	ProjectIDHeader                     = "X-GH-Project-ID"
	GmailWebhookPath                    = "/integrations/restricted/webhooks/gmail"
	CacheControlHeader                  = "Cache-Control"
	NoStoreCacheControl                 = "no-store"
	ConnectionIDPathValue               = "id"
	ProviderPathValue                   = "provider"
	ActionPathValue                     = "action"
	OAuthErrorQuery                     = "error"
	OAuthStateQuery                     = "state"
	OAuthCodeQuery                      = "code"
	OAuthPublicCallbackRoutePattern     = "GET /integrations/public/connections/oauth/{provider}/callback"
	OAuthRestrictedCallbackRoutePattern = "GET /integrations/restricted/connections/oauth/{provider}/callback"
	OAuthPublicGmailCallbackPath        = "/integrations/public/connections/oauth/gmail/callback"
	OAuthPublicOutlookCallbackPath      = "/integrations/public/connections/oauth/outlook/callback"
	OAuthRestrictedGmailCallbackPath    = "/integrations/restricted/connections/oauth/gmail/callback"
	OAuthRestrictedOutlookCallbackPath  = "/integrations/restricted/connections/oauth/outlook/callback"
	OAuthCallbackCodeMaximumBytes       = 4096
	OAuthCallbackStateBytes             = 32
	OAuthCallbackQueryParameterCount    = 2
	OAuthSingleQueryValueCount          = 1
)
