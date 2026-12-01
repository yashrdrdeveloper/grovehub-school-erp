package impl

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	accountrepo "grovehub/services/identity/internal/app/repository/account"
)

func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	var postgres *pgconn.PgError
	if errors.As(err, &postgres) && postgres.Code == "23505" {
		return accountrepo.ErrConflict
	}
	return err
}
