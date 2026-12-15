package constants

const (
	AuthorizationURL           = "https://accounts.google.com/o/oauth2/v2/auth"
	TokenURL                   = "https://oauth2.googleapis.com/token"
	APIBaseURL                 = "https://gmail.googleapis.com/gmail/v1/users/me"
	JWKSURL                    = "https://www.googleapis.com/oauth2/v3/certs"
	PageTokenParameter         = "pageToken"
	HistoryIdentifierBitSize   = 64
	DecimalParseBase           = 10
	MaximumResultsParameter    = "maxResults"
	MaximumResultsPerPage      = "100"
	StartHistoryIDParameter    = "startHistoryId"
	MessageResourcePath        = "/messages"
	HistoryResourcePath        = "/history"
	WatchResourcePath          = "/watch"
	FullMessageFormatParameter = "format=full"
	MaximumPushBodyBytes       = 32768
)
