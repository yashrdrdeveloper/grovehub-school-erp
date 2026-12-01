package errors

import (
	stderrors "errors"

	"github.com/jackc/pgx/v5/pgconn"
	"grovehub/libs/core/utils"
)

const uniqueViolation = "23505"

// IsUniqueViolation reports whether err identifies the specified unique constraint.
func IsUniqueViolation(err error, constraint string) bool {
	var postgresError *pgconn.PgError
	return stderrors.As(err, &postgresError) && utils.IsNotNull(postgresError) &&
		utils.IsEqual(postgresError.Code, uniqueViolation) && utils.IsEqual(postgresError.ConstraintName, constraint)
}
