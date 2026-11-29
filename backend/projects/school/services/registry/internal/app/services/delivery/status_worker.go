package delivery

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	sdk "github.com/yashrdrdeveloper/grovehub-school-erp/backend/projects/school/internal/generated/audit"
)

type StatusReceipt struct {
	ExecutionId, SchoolId, Operation string
	PreviousVersion int64
	CorrelationId *string
	OccurredAt time.Time
}

type StatusPublisher func(context.Context, StatusReceipt) (int, error)

type StatusWorker struct {
	db       *sql.DB
	schoolID string
	publish  StatusPublisher
}

func NewStatus(db *sql.DB, school string, publish StatusPublisher) *StatusWorker {
	return &StatusWorker{db: db, schoolID: school, publish: publish}
}
func StatusClient(c Config) (StatusPublisher, error) {
	if c.Operation != "status" {
		return nil, errors.New("invalid status publisher operation")
	}
	publish, err := newPublisher(c)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, a StatusReceipt) (int, error) {
		if a.SchoolId != c.SchoolID || (a.Operation != "ACTIVATE" && a.Operation != "DISABLE") {
			return 0, errors.New("receipt target or operation mismatch")
		}
		return publish(ctx, sdk.MutationReceiptInput{
			ExecutionId: a.ExecutionId, ResourceType: "school", ResourceId: a.SchoolId,
			Operation: a.Operation, PreviousVersion: a.PreviousVersion, CorrelationId: a.CorrelationId, OccurredAt: a.OccurredAt,
		})
	}, nil
}

func (w *StatusWorker) Step(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var a StatusReceipt
	err = tx.QueryRowContext(ctx, "SELECT e.execution_id,e.school_id,e.previous_version,e.correlation_id,e.occurred_at,CASE WHEN e.new_status='ACTIVE' THEN 'ACTIVATE' ELSE 'DISABLE' END FROM school_registry.status_outbox o JOIN school_registry.status_events e ON e.execution_id=o.execution_id WHERE e.school_id=$1 AND o.delivered_at IS NULL AND o.blocked_at IS NULL AND o.next_attempt_at<=now() ORDER BY o.next_attempt_at,o.execution_id LIMIT 1 FOR UPDATE OF o SKIP LOCKED", w.schoolID).Scan(&a.ExecutionId, &a.SchoolId, &a.PreviousVersion, &a.CorrelationId, &a.OccurredAt, &a.Operation)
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
		_, err = tx.ExecContext(ctx, "UPDATE school_registry.status_outbox SET delivered_at=now(),attempts=attempts+1 WHERE execution_id=$1", a.ExecutionId)
	case sendErr == nil && (status == 400 || status == 409):
		_, err = tx.ExecContext(ctx, "UPDATE school_registry.status_outbox SET blocked_at=now(),attempts=attempts+1 WHERE execution_id=$1", a.ExecutionId)
		slog.Warn("school receipt blocked", "execution_id", a.ExecutionId, "status", status)
	default:
		_, err = tx.ExecContext(ctx, "UPDATE school_registry.status_outbox SET next_attempt_at=now()+interval '30 seconds',attempts=attempts+1 WHERE execution_id=$1", a.ExecutionId)
	}
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}
func (w *StatusWorker) Run(ctx context.Context) {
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
