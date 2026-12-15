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
	integrationaccessor "grovehub/services/identity/internal/app/accessor/integration"
	identityevents "grovehub/services/identity/internal/app/constants/events"
	invitationcontract "grovehub/services/identity/internal/app/repository/invitation"
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation/impl"
	mailreconcileconstants "grovehub/services/identity/internal/app/strategies/command/mailreconcile/constants"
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
			return OperatorReport{}, errors.New(mailreconcileconstants.ClientUnavailableMessage)
		}
		client, closeClient, err := clientFactory(ctx)
		if err != nil {
			return OperatorReport{}, err
		}
		if closeClient != nil {
			defer closeClient()
		}
		return Reconcile(ctx, db, client, request)
	})
}

func NewWithSearch(db command.Database[*gorm.DB], search SearchOperation) command.Command {
	return &strategy{database: db, search: search}
}

func (s *strategy) Run(parent context.Context, args []string, output, diagnostics io.Writer) int {
	if err := s.run(parent, args, output, diagnostics); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}

		_, _ = fmt.Fprintln(diagnostics, mailreconcileconstants.DiagnosticPrefix, err)
		return 1
	}

	return 0
}

func (s *strategy) run(parent context.Context, args []string, output, diagnostics io.Writer) error {
	if s.search == nil {
		return errors.New(mailreconcileconstants.ClientUnavailableMessage)
	}
	flags := flag.NewFlagSet(mailreconcileconstants.CommandName, flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	tenant := flags.String(mailreconcileconstants.TenantFlag, "", mailreconcileconstants.TenantFlagDescription)
	database := flags.String(mailreconcileconstants.DatabaseFlag, "", mailreconcileconstants.DatabaseFlagDescription)
	after := flags.String(mailreconcileconstants.AfterFlag, "", mailreconcileconstants.AfterFlagDescription)
	limit := flags.Int(mailreconcileconstants.LimitFlag, mailreconcileconstants.DefaultRowLimit, mailreconcileconstants.LimitFlagDescription)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *tenant == "" || strings.TrimSpace(*tenant) != *tenant || *database == "" {
		return errors.New(mailreconcileconstants.ArgumentScopeMessage)
	}
	if os.Getenv(mailreconcileconstants.DatabaseURLEnv) == "" {
		return errors.New(mailreconcileconstants.DatabaseURLMessage)
	}

	if parent == nil {
		return context.Canceled
	}
	ctx, cancel := context.WithTimeout(parent, mailreconcileconstants.MaximumRunTime)
	defer cancel()

	db, closeDB, err := s.database.Business(ctx)
	if err != nil {
		return errors.New(mailreconcileconstants.DatabaseConnectMessage)
	}
	defer closeDB()

	current, err := s.database.CurrentName(ctx, db)
	if err != nil {
		return errors.New(mailreconcileconstants.DatabaseVerifyMessage)
	}
	if current != *database {
		return errors.New(mailreconcileconstants.DatabaseMismatchMessage)
	}

	report, err := s.search(ctx, db, integrationaccessor.SearchRequest{
		TenantID: *tenant, After: *after, Limit: *limit,
	})
	if err != nil {
		return errors.New(mailreconcileconstants.QueryFailedMessage)
	}

	encoder := json.NewEncoder(output)
	encoder.SetIndent("", mailreconcileconstants.JsonIndent)
	return encoder.Encode(report)
}

type DeliveryPair struct {
	ID      string
	Job     *invitationcontract.Delivery
	Receipt *integrationaccessor.Receipt
}

func Reconcile(ctx context.Context, db *gorm.DB, client integrationaccessor.MailClient, request integrationaccessor.SearchRequest) (OperatorReport, error) {
	if client == nil || db == nil || request.TenantID == "" || strings.TrimSpace(request.TenantID) != request.TenantID || request.Limit < mailreconcileconstants.MinimumRowLimit || request.Limit > mailreconcileconstants.MaximumRowLimit {
		return OperatorReport{}, errors.New(mailreconcileconstants.InvalidScopeMessage)
	}
	after := request.After
	if after == "" {
		after = uuid.Nil.String()
	}
	parsed, err := uuid.Parse(after)
	if err != nil || parsed.String() != after {
		return OperatorReport{}, errors.New(mailreconcileconstants.InvalidCursorMessage)
	}
	jobs := invitationrepo.NewDeliveryReader(db)
	result := OperatorReport{TenantID: request.TenantID, Rows: make([]OperatorRow, 0, request.Limit+mailreconcileconstants.LookaheadRows)}
	now := time.Now().UTC()
	for {
		if err := ctx.Err(); err != nil {
			return OperatorReport{}, err
		}
		jobPage, err := jobs.ListDeliveryPage(ctx, request.TenantID, after, mailreconcileconstants.BatchSize)
		if err != nil {
			return OperatorReport{}, err
		}
		receiptPage, err := client.Search(ctx, integrationaccessor.SearchRequest{TenantID: request.TenantID, After: after, Limit: mailreconcileconstants.BatchSize})
		if err != nil {
			return OperatorReport{}, err
		}
		if receiptPage.TenantID != request.TenantID {
			return OperatorReport{}, errors.New(mailreconcileconstants.ReceiptScopeMessage)
		}
		pairs := Merge(jobPage, receiptPage.Receipts, mailreconcileconstants.BatchSize)
		for _, pair := range pairs {
			if pair.ID <= after {
				return OperatorReport{}, errors.New(mailreconcileconstants.PageOrderMessage)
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
		if len(pairs) < mailreconcileconstants.BatchSize {
			return result, nil
		}
	}
}

func Merge(jobs []invitationcontract.Delivery, receipts []integrationaccessor.Receipt, limit int) []DeliveryPair {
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
	row := OperatorRow{DeliveryID: pair.ID, IdentityState: mailreconcileconstants.IdentityStateMissing, IntegrationState: mailreconcileconstants.IdentityStateMissing}
	job, receipt := pair.Job, pair.Receipt
	if receipt != nil {
		row.IntegrationState = receipt.State
		row.ReservedAt = receipt.ReservedAt
		row.AcceptedAt = receipt.AcceptedAt
	}
	if job == nil {
		row.Disposition = mailreconcileconstants.DispositionReceiptWithoutJob
		return row
	}
	row.AccountID = &job.AccountID
	row.Purpose = &job.Purpose
	row.SuppressionReason = job.SuppressionReason
	row.IdentityState = mailreconcileconstants.IdentityStatePending
	if job.SentAt != nil {
		row.IdentityState = mailreconcileconstants.IdentityStateSent
	} else if job.SuppressedAt != nil {
		row.IdentityState = identityevents.Suppressed
	}
	switch {
	case job.SuppressionReason != nil && *job.SuppressionReason == identityevents.ReasonDeliveryUncertain:
		row.Disposition = mailreconcileconstants.DispositionReviewUncertain
	case receipt != nil && receipt.State == integrationaccessor.ReceiptStateAccepted && job.SentAt == nil:
		row.Disposition = mailreconcileconstants.DispositionAcceptedWithoutSent
	case receipt != nil && receipt.State == integrationaccessor.ReceiptStateDispatching && job.SentAt != nil:
		row.Disposition = mailreconcileconstants.DispositionSentWithoutAcceptance
	case receipt != nil && receipt.State == integrationaccessor.ReceiptStateDispatching && receipt.ReservedAt != nil &&
		receipt.ReservedAt.Before(now.Add(-mailreconcileconstants.StaleDispatchAge)) && (job.LeaseUntil == nil || job.LeaseUntil.Before(now)):
		row.Disposition = mailreconcileconstants.DispositionStaleDispatch
	}
	return row
}
