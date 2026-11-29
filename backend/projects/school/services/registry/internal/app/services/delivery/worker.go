// Package delivery relays committed School rename receipts through the
// provider-owned Audit SDK. The source database owns delivery state.
package delivery

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/generated/audit"
)

type Config struct {
	Origin, ProjectID, SchoolID, KeyID, PrivateKey, Operation string
	Audience, Issuer, Subject string
}

type RenameReceipt struct {
	ExecutionId, SchoolId string
	PreviousVersion int64
	CorrelationId *string
	OccurredAt time.Time
}

type Publisher func(context.Context, RenameReceipt) (int, error)

type Worker struct {
	db       *sql.DB
	schoolID string
	publish  Publisher
}

func New(db *sql.DB, school string, publish Publisher) *Worker {
	return &Worker{db: db, schoolID: school, publish: publish}
}
func Client(c Config) (Publisher, error) {
	if c.Operation != "rename" {
		return nil, errors.New("invalid rename publisher operation")
	}
	publish, err := newPublisher(c)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, a RenameReceipt) (int, error) {
		if a.SchoolId != c.SchoolID {
			return 0, errors.New("receipt tenant mismatch")
		}
		return publish(ctx, sdk.MutationReceiptInput{
			ExecutionId: a.ExecutionId, ResourceType: "school", ResourceId: a.SchoolId,
			Operation: "RENAME", PreviousVersion: a.PreviousVersion, CorrelationId: a.CorrelationId, OccurredAt: a.OccurredAt,
		})
	}, nil
}

type bounded struct{ base http.RoundTripper }

func (t bounded) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil {
		return nil, errors.New("missing response")
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || len(raw) > 4096 || (resp.StatusCode == 204 && len(raw) != 0) {
		return nil, errors.New("invalid receipt response")
	}
	resp.Body = io.NopCloser(strings.NewReader(string(raw)))
	return resp, nil
}
func (w *Worker) Step(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var a RenameReceipt
	err = tx.QueryRowContext(ctx, "SELECT e.execution_id,e.school_id,e.previous_version,e.correlation_id,e.occurred_at FROM school_registry.rename_outbox o JOIN school_registry.rename_events e ON e.execution_id=o.execution_id WHERE e.school_id=$1 AND o.delivered_at IS NULL AND o.blocked_at IS NULL AND o.next_attempt_at<=now() ORDER BY o.next_attempt_at,o.execution_id LIMIT 1 FOR UPDATE OF o SKIP LOCKED", w.schoolID).Scan(&a.ExecutionId, &a.SchoolId, &a.PreviousVersion, &a.CorrelationId, &a.OccurredAt)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	probe, stop := context.WithTimeout(ctx, 5*time.Second)
	status, sendErr := w.publish(probe, a)
	stop()
	switch {
	case sendErr == nil && status == 204:
		_, err = tx.ExecContext(ctx, "UPDATE school_registry.rename_outbox SET delivered_at=now(),attempts=attempts+1 WHERE execution_id=$1", a.ExecutionId)
	case sendErr == nil && (status == 400 || status == 409):
		_, err = tx.ExecContext(ctx, "UPDATE school_registry.rename_outbox SET blocked_at=now(),attempts=attempts+1 WHERE execution_id=$1", a.ExecutionId)
		slog.Warn("school receipt blocked", "execution_id", a.ExecutionId, "status", status)
	default:
		_, err = tx.ExecContext(ctx, "UPDATE school_registry.rename_outbox SET next_attempt_at=now()+interval '30 seconds',attempts=attempts+1 WHERE execution_id=$1", a.ExecutionId)
	}
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		worked, err := w.Step(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("school receipt relay failed")
		}
		if worked && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
