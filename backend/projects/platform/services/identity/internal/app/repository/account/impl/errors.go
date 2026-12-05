package impl

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"grovehub/libs/core/utils"
	accountrepo "grovehub/services/identity/internal/app/repository/account"
	"grovehub/services/identity/internal/app/repository/account/constants"
)

func mapWriteError(err error) error {
	if err == nil {
		return nil
	}
	var postgres *pgconn.PgError
	if errors.As(err, &postgres) && utils.IsEqual(postgres.Code, constants.UniqueViolationSQLState) {
		return accountrepo.ErrConflict
	}
	return err
}
