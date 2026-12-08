package constants

import (
	"time"

	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
)

const (
	CommandName             = "identity-mail-reconcile"
	DiagnosticPrefix        = "identity-mail-reconcile:"
	TenantFlag              = "tenant-id"
	DatabaseFlag            = "database"
	AfterFlag               = "after"
	LimitFlag               = "limit"
	TenantFlagDescription   = "Exact tenant identifier"
	DatabaseFlagDescription = "Expected database name"
	AfterFlagDescription    = "Continuation delivery UUID"
	LimitFlagDescription    = "Maximum rows (1-500)"
	DatabaseURLEnv          = "DATABASE_URL"

	BatchSize        = 256
	DefaultRowLimit  = 100
	MaximumRowLimit  = integrationaccessor.MaximumReceiptPageSize
	MinimumRowLimit  = integrationaccessor.MinimumReceiptPageSize
	LookaheadRows    = 1
	MaximumRunTime   = 15 * time.Second
	StaleDispatchAge = 2 * time.Minute

	JsonIndent = "  "

	IdentityStateMissing = "MISSING"
	IdentityStatePending = "PENDING"
	IdentityStateSent    = "SENT"

	DispositionReceiptWithoutJob     = "RECEIPT_WITHOUT_JOB"
	DispositionReviewUncertain       = "REVIEW_UNCERTAIN"
	DispositionAcceptedWithoutSent   = "ACCEPTED_WITHOUT_SENT"
	DispositionSentWithoutAcceptance = "SENT_WITHOUT_ACCEPTANCE"
	DispositionStaleDispatch         = "STALE_DISPATCH"

	ClientUnavailableMessage = "Integration receipt client is unavailable"
	ArgumentScopeMessage     = "exact --tenant-id and --database are required"
	DatabaseURLMessage       = "DATABASE_URL is required"
	DatabaseConnectMessage   = "could not connect to configured database"
	DatabaseVerifyMessage    = "could not verify database name"
	DatabaseMismatchMessage  = "configured database does not match --database"
	QueryFailedMessage       = "reconciliation query failed; verify scope and migrations"
	InvalidScopeMessage      = "invalid mail reconciliation scope"
	InvalidCursorMessage     = "invalid mail reconciliation cursor"
	ReceiptScopeMessage      = "Integration receipt scope mismatch"
	PageOrderMessage         = "mail reconciliation page order is invalid"
)
