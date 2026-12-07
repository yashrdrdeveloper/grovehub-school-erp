package bootstrapadmin

import "time"

const (
	Name                            = "registry-bootstrap-admin"
	IssuerFlag                      = "issuer"
	SubjectFlag                     = "subject"
	KeyIDFlag                       = "key-id"
	PublicKeyFlag                   = "public-key"
	ValidFromFlag                   = "valid-from"
	ValidUntilFlag                  = "valid-until"
	IssuerHelp                      = "credential issuer"
	SubjectHelp                     = "administrator workload subject"
	KeyIDHelp                       = "public key identifier"
	PublicKeyHelp                   = "base64url Ed25519 public key (no padding)"
	ValidFromHelp                   = "RFC3339 key validity start"
	ValidUntilHelp                  = "RFC3339 key validity end"
	RequiredFlagsMessage            = "all administrator flags are required; positional arguments are not accepted"
	InvalidValidFromMessage         = "invalid --valid-from timestamp"
	InvalidValidUntilMessage        = "invalid --valid-until timestamp"
	DatabaseProviderRequiredMessage = "registry database provider required"
	OpenDatabaseFailureMessage      = "could not open registry database"
	InitializationFailureMessage    = "registry administrator initialization failed:"
	CommandTimeout                  = 30 * time.Second
	ExitSuccess                     = 0
	ExitInvalidArguments            = 2
	ExitUnavailable                 = 1
)
