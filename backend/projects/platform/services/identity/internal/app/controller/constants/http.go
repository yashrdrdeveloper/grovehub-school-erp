package constants

const (
	ServiceName               = "identity"
	AccountClientGet          = "GET /identity/restricted/accounts/{accountId}"
	AccountClientSearch       = "POST /identity/restricted/accounts/search"
	CacheControl              = "Cache-Control"
	NoStore                   = "no-store"
	ProofHeader               = "X-GH-Identity-Proof"
	SessionResolve            = "identity.auth.session.resolve"
	MaxProofBytes             = 2048
	MaxJSONBodyBytes    int64 = 1 << 20
	MaxCatalogBodyBytes       = 64 * 1024
	ContentType               = "Content-Type"
	JSONContentType           = "application/json"
)

const InvalidProofCharacters = " \t\r\n,;"
