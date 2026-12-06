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
	invitationrepo "grovehub/services/identity/internal/app/repository/invitation/impl"
)

const batchSize = 256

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
			return OperatorReport{}, errors.New("Integration receipt client is unavailable")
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

		_, _ = fmt.Fprintln(diagnostics, "identity-mail-reconcile:", err)
		return 1
	}

	return 0
}

func (s *strategy) run(args []string, output, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("identity-mail-reconcile", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	tenant := flags.String("tenant-id", "", "Exact tenant identifier")
	database := flags.String("database", "", "Expected database name")
	after := flags.String("after", "", "Continuation delivery UUID")
	limit := flags.Int("limit", 100, "Maximum rows (1-500)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *tenant == "" || strings.TrimSpace(*tenant) != *tenant || *database == "" {
		return errors.New("exact --tenant-id and --database are required")
	}
	if os.Getenv("DATABASE_URL") == "" {
		return errors.New("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, closeDB, err := s.database.Business(ctx)
	if err != nil {
		return errors.New("could not connect to configured database")
	}
	defer closeDB()

	current, err := s.database.CurrentName(ctx, db)
	if err != nil {
		return errors.New("could not verify database name")
	}
	if current != *database {
		return errors.New("configured database does not match --database")
	}

	report, err := s.search(ctx, db, integrationaccessor.SearchRequest{
		TenantID: *tenant, After: *after, Limit: *limit,
	})
	if err != nil {
		return errors.New("reconciliation query failed; verify scope and migrations")
	}

	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

type DeliveryPair struct {
	ID      string
	Job     *invitation.Delivery
	Receipt *integrationaccessor.Receipt
}

func reconcile(ctx context.Context, db *gorm.DB, client integrationaccessor.MailClient, request integrationaccessor.SearchRequest) (OperatorReport, error) {
	if client == nil || db == nil || request.TenantID == "" || strings.TrimSpace(request.TenantID) != request.TenantID || request.Limit < 1 || request.Limit > 500 {
		return OperatorReport{}, errors.New("invalid mail reconciliation scope")
	}
	after := request.After
	if after == "" {
		after = uuid.Nil.String()
	}
	parsed, err := uuid.Parse(after)
	if err != nil || parsed.String() != after {
		return OperatorReport{}, errors.New("invalid mail reconciliation cursor")
	}
	jobs := invitationclient.NewInvitationClient(invitationrepo.NewDeliveryReader(db))
	result := OperatorReport{TenantID: request.TenantID, Rows: make([]OperatorRow, 0, request.Limit+1)}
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
			return OperatorReport{}, errors.New("Integration receipt scope mismatch")
		}
		pairs := Merge(jobPage, receiptPage.Receipts, batchSize)
		for _, pair := range pairs {
			if pair.ID <= after {
				return OperatorReport{}, errors.New("mail reconciliation page order is invalid")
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
	row := OperatorRow{DeliveryID: pair.ID, IdentityState: "MISSING", IntegrationState: "MISSING"}
	job, receipt := pair.Job, pair.Receipt
	if receipt != nil {
		row.IntegrationState = receipt.State
		row.ReservedAt = receipt.ReservedAt
		row.AcceptedAt = receipt.AcceptedAt
	}
	if job == nil {
		row.Disposition = "RECEIPT_WITHOUT_JOB"
		return row
	}
	row.AccountID = &job.AccountID
	row.Purpose = &job.Purpose
	row.SuppressionReason = job.SuppressionReason
	row.IdentityState = "PENDING"
	if job.SentAt != nil {
		row.IdentityState = "SENT"
	} else if job.SuppressedAt != nil {
		row.IdentityState = "SUPPRESSED"
	}
	switch {
	case job.SuppressionReason != nil && *job.SuppressionReason == "DELIVERY_UNCERTAIN":
		row.Disposition = "REVIEW_UNCERTAIN"
	case receipt != nil && receipt.State == "ACCEPTED" && job.SentAt == nil:
		row.Disposition = "ACCEPTED_WITHOUT_SENT"
	case receipt != nil && receipt.State == "DISPATCHING" && job.SentAt != nil:
		row.Disposition = "SENT_WITHOUT_ACCEPTANCE"
	case receipt != nil && receipt.State == "DISPATCHING" && receipt.ReservedAt != nil &&
		receipt.ReservedAt.Before(now.Add(-2*time.Minute)) && (job.LeaseUntil == nil || job.LeaseUntil.Before(now)):
		row.Disposition = "STALE_DISPATCH"
	}
	return row
}
