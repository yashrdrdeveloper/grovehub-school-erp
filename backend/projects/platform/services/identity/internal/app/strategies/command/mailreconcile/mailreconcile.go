package mailreconcile

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"grovehub/libs/platform/command"
	invitation "grovehub/services/identity/client/invitation"
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	invitationclient "grovehub/services/identity/internal/app/client/invitation/impl"
	identityevents "grovehub/services/identity/internal/app/constants/events"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation/impl"
)

type OperatorRow struct {
	DeliveryID        string     `json:"deliveryId"`
	AccountID         *string    `json:"accountId,omitempty"`
	Purpose           *string    `json:"purpose,omitempty"`
	IdentityState     string     `json:"identityState"`
	IntegrationState  string     `json:"integrationState"`
	SuppressionReason *string    `json:"suppressionReason,omitempty"`
	ReservedAt        *time.Time `json:"reservedAt,omitempty"`
	AcceptedAt        *time.Time `json:"acceptedAt,omitempty"`
	Disposition       string     `json:"disposition"`
}

type OperatorReport struct {
	TenantID   string        `json:"tenantId"`
	Rows       []OperatorRow `json:"rows"`
	NextCursor string        `json:"nextCursor,omitempty"`
}

type SearchOperation func(context.Context, *gorm.DB, integrationaccessor.SearchRequest) (OperatorReport, error)

// @Strategy
type strategy struct {
	database command.Database[*gorm.DB]
	search   SearchOperation
}

func New(db command.Database[*gorm.DB], clientFactory func(context.Context) (integrationaccessor.MailClient, func(), error)) command.Command {
	return NewWithSearch(db, func(ctx context.Context, db *gorm.DB, request integrationaccessor.SearchRequest) (OperatorReport, error) {
		if clientFactory == nil {
			return OperatorReport{}, errors.New(clientUnavailableMessage)
		}
		client, closeClient, err := clientFactory(ctx)
		if err != nil {
			return OperatorReport{}, err
		}
		if closeClient != nil {
			defer closeClient()
		}
		return reconcile(ctx, db, client, request)
	})
}

func NewWithSearch(db command.Database[*gorm.DB], search SearchOperation) command.Command {
	return &strategy{database: db, search: search}
}

func (s *strategy) Run(args []string, output, diagnostics io.Writer) int {
	if err := s.run(args, output, diagnostics); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}

		_, _ = fmt.Fprintln(diagnostics, commandName+":", err)
		return 1
	}

	return 0
}

func (s *strategy) run(args []string, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet(commandName, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	tenant := flags.String(tenantFlag, "", tenantFlagDescription)
	database := flags.String(databaseFlag, "", databaseFlagDescription)
	after := flags.String(afterFlag, "", afterFlagDescription)
	limit := flags.Int(limitFlag, defaultRowLimit, limitFlagDescription)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *tenant == "" || strings.TrimSpace(*tenant) != *tenant || *database == "" {
		return errors.New(argumentScopeMessage)
	}
	if os.Getenv(databaseURLEnv) == "" {
		return errors.New(databaseURLMessage)
	}

	ctx, cancel := context.WithTimeout(context.Background(), maximumRunTime)
	defer cancel()

	db, closeDB, err := s.database.Business(ctx)
	if err != nil {
		return errors.New(databaseConnectMessage)
	}
	defer closeDB()

	current, err := s.database.CurrentName(ctx, db)
	if err != nil {
		return errors.New(databaseVerifyMessage)
	}
	if current != *database {
		return errors.New(databaseMismatchMessage)
	}

	report, err := s.search(ctx, db, integrationaccessor.SearchRequest{
		TenantID: *tenant, After: *after, Limit: *limit,
	})
	if err != nil {
		return errors.New(queryFailedMessage)
	}

	encoder := json.NewEncoder(output)
	encoder.SetIndent("", jsonIndent)
	return encoder.Encode(report)
}

type DeliveryPair struct {
	ID      string
	Job     *invitation.Delivery
	Receipt *integrationaccessor.Receipt
}

func reconcile(ctx context.Context, db *gorm.DB, client integrationaccessor.MailClient, request integrationaccessor.SearchRequest) (OperatorReport, error) {
	if client == nil || db == nil || request.TenantID == "" || strings.TrimSpace(request.TenantID) != request.TenantID || request.Limit < minimumRowLimit || request.Limit > maximumRowLimit {
		return OperatorReport{}, errors.New(invalidScopeMessage)
	}
	after := request.After
	if after == "" {
		after = uuid.Nil.String()
	}
	parsed, err := uuid.Parse(after)
	if err != nil || parsed.String() != after {
		return OperatorReport{}, errors.New(invalidCursorMessage)
	}
	jobs := invitationclient.NewInvitationClient(invitationrepo.NewDeliveryReader(db))
	result := OperatorReport{TenantID: request.TenantID, Rows: make([]OperatorRow, 0, request.Limit+lookaheadRows)}
	now := time.Now().UTC()
	for {
		if err := ctx.Err(); err != nil {
			return OperatorReport{}, err
		}
		jobPage, err := jobs.ListDeliveryPage(ctx, request.TenantID, after, batchSize)
		if err != nil {
			return OperatorReport{}, err
		}
		receiptPage, err := client.Search(ctx, integrationaccessor.SearchRequest{TenantID: request.TenantID, After: after, Limit: batchSize})
		if err != nil {
			return OperatorReport{}, err
		}
		if receiptPage.TenantID != request.TenantID {
			return OperatorReport{}, errors.New(receiptScopeMessage)
		}
		pairs := Merge(jobPage, receiptPage.Receipts, batchSize)
		for _, pair := range pairs {
			if pair.ID <= after {
				return OperatorReport{}, errors.New(pageOrderMessage)
			}
			after = pair.ID
			row := Classify(pair, now)
			if row.Disposition == "" {
				continue
			}
			result.Rows = append(result.Rows, row)
			if len(result.Rows) > request.Limit {
				result.Rows = result.Rows[:request.Limit]
				result.NextCursor = result.Rows[request.Limit-1].DeliveryID
				return result, nil
			}
		}
		if len(pairs) < batchSize {
			return result, nil
		}
	}
}

func Merge(jobs []invitation.Delivery, receipts []integrationaccessor.Receipt, limit int) []DeliveryPair {
	pairs := make([]DeliveryPair, 0, limit)
	i, j := 0, 0
	for len(pairs) < limit && (i < len(jobs) || j < len(receipts)) {
		var pair DeliveryPair
		if j == len(receipts) || (i < len(jobs) && jobs[i].DeliveryID < receipts[j].DeliveryID) {
			pair = DeliveryPair{ID: jobs[i].DeliveryID, Job: &jobs[i]}
			i++
		} else if i == len(jobs) || receipts[j].DeliveryID < jobs[i].DeliveryID {
			pair = DeliveryPair{ID: receipts[j].DeliveryID, Receipt: &receipts[j]}
			j++
		} else {
			pair = DeliveryPair{ID: jobs[i].DeliveryID, Job: &jobs[i], Receipt: &receipts[j]}
			i++
			j++
		}
		pairs = append(pairs, pair)
	}
	return pairs
}

func Classify(pair DeliveryPair, now time.Time) OperatorRow {
	row := OperatorRow{DeliveryID: pair.ID, IdentityState: identityStateMissing, IntegrationState: identityStateMissing}
	job, receipt := pair.Job, pair.Receipt
	if receipt != nil {
		row.IntegrationState = receipt.State
		row.ReservedAt = receipt.ReservedAt
		row.AcceptedAt = receipt.AcceptedAt
	}
	if job == nil {
		row.Disposition = dispositionReceiptWithoutJob
		return row
	}
	row.AccountID = &job.AccountID
	row.Purpose = &job.Purpose
	row.SuppressionReason = job.SuppressionReason
	row.IdentityState = identityStatePending
	if job.SentAt != nil {
		row.IdentityState = identityStateSent
	} else if job.SuppressedAt != nil {
		row.IdentityState = identityevents.Suppressed
	}
	switch {
	case job.SuppressionReason != nil && *job.SuppressionReason == identityevents.ReasonDeliveryUncertain:
		row.Disposition = dispositionReviewUncertain
	case receipt != nil && receipt.State == integrationaccessor.ReceiptStateAccepted && job.SentAt == nil:
		row.Disposition = dispositionAcceptedWithoutSent
	case receipt != nil && receipt.State == integrationaccessor.ReceiptStateDispatching && job.SentAt != nil:
		row.Disposition = dispositionSentWithoutAcceptance
	case receipt != nil && receipt.State == integrationaccessor.ReceiptStateDispatching && receipt.ReservedAt != nil &&
		receipt.ReservedAt.Before(now.Add(-staleDispatchAge)) && (job.LeaseUntil == nil || job.LeaseUntil.Before(now)):
		row.Disposition = dispositionStaleDispatch
	}
	return row
}
