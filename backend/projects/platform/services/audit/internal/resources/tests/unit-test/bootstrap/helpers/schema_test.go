package helpers_test

import (
	"context"
	"errors"
	"testing"

	coreerrors "grovehub/libs/core/errors"
	"grovehub/services/audit/internal/app/bootstrap/constants"
	"grovehub/services/audit/internal/app/bootstrap/contracts"
	"grovehub/services/audit/internal/app/bootstrap/helpers"
)

type schemaRepository struct {
	failAt int
	calls  int
	cause  error
}

func (r *schemaRepository) check(context.Context) error {
	r.calls++
	if r.calls == r.failAt {
		return r.cause
	}
	return nil
}

func (r *schemaRepository) checks() contracts.SchemaChecks {
	return contracts.SchemaChecks{
		constants.ActivitySchema:        {Run: r.check, Definition: constants.ActivityMigrationRequired},
		constants.RejectionSchema:       {Run: r.check, Definition: constants.RejectionMigrationRequired},
		constants.EventReceiptsSchema:   {Run: r.check, Definition: constants.ReceiptMigrationRequired},
		constants.ProjectActivitySchema: {Run: r.check, Definition: constants.ProjectActivityMigrationRequired},
		constants.MutationReceiptSchema: {Run: r.check, Definition: constants.MutationReceiptMigrationRequired},
	}
}

func TestCheckSchema(t *testing.T) {
	cause := errors.New("missing column")
	definitions := []coreerrors.Definition{
		constants.ActivityMigrationRequired,
		constants.RejectionMigrationRequired,
		constants.ReceiptMigrationRequired,
		constants.ProjectActivityMigrationRequired,
		constants.MutationReceiptMigrationRequired,
	}

	for i, definition := range definitions {
		t.Run(string(definition.Code()), func(t *testing.T) {
			repository := &schemaRepository{failAt: i + 1, cause: cause}
			err := helpers.CheckSchema(context.Background(), repository.checks())
			var application *coreerrors.Error
			if !errors.As(err, &application) || application.Definition().Code() != definition.Code() {
				t.Fatalf("wrong error: %v", err)
			}
			if !errors.Is(err, cause) || repository.calls != i+1 {
				t.Fatalf("schema check must stop at the first failure: %v, %d", err, repository.calls)
			}
		})
	}

	repository := &schemaRepository{}
	if err := helpers.CheckSchema(context.Background(), repository.checks()); err != nil || repository.calls != len(definitions) {
		t.Fatalf("schema check: %v, calls=%d", err, repository.calls)
	}
}
