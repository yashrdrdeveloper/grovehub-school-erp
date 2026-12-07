package mailreconcile

import (
	"time"

	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
)

const (
	commandName             = "identity-mail-reconcile"
	tenantFlag              = "tenant-id"
	databaseFlag            = "database"
	afterFlag               = "after"
	limitFlag               = "limit"
	tenantFlagDescription   = "Exact tenant identifier"
	databaseFlagDescription = "Expected database name"
	afterFlagDescription    = "Continuation delivery UUID"
	limitFlagDescription    = "Maximum rows (1-500)"
	databaseURLEnv          = "DATABASE_URL"

	batchSize        = 256
	defaultRowLimit  = 100
	maximumRowLimit  = integrationaccessor.MaximumReceiptPageSize
	minimumRowLimit  = integrationaccessor.MinimumReceiptPageSize
	lookaheadRows    = 1
	maximumRunTime   = 15 * time.Second
	staleDispatchAge = 2 * time.Minute

	jsonIndent = "  "

	identityStateMissing    = "MISSING"
	identityStatePending    = "PENDING"
	identityStateSent       = "SENT"

	dispositionReceiptWithoutJob     = "RECEIPT_WITHOUT_JOB"
	dispositionReviewUncertain       = "REVIEW_UNCERTAIN"
	dispositionAcceptedWithoutSent   = "ACCEPTED_WITHOUT_SENT"
	dispositionSentWithoutAcceptance = "SENT_WITHOUT_ACCEPTANCE"
	dispositionStaleDispatch         = "STALE_DISPATCH"

	clientUnavailableMessage = "Integration receipt client is unavailable"
	argumentScopeMessage     = "exact --tenant-id and --database are required"
	databaseURLMessage       = "DATABASE_URL is required"
	databaseConnectMessage   = "could not connect to configured database"
	databaseVerifyMessage    = "could not verify database name"
	databaseMismatchMessage  = "configured database does not match --database"
	queryFailedMessage       = "reconciliation query failed; verify scope and migrations"
	invalidScopeMessage      = "invalid mail reconciliation scope"
	invalidCursorMessage     = "invalid mail reconciliation cursor"
	receiptScopeMessage      = "Integration receipt scope mismatch"
	pageOrderMessage         = "mail reconciliation page order is invalid"
)
