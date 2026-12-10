package helpers

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"grovehub/services/identity/internal/app/repository/role"
)

func MapWriteError(err error) error {
	var postgres *pgconn.PgError
	if errors.As(err, &postgres) && postgres.Code == "23505" && postgres.ConstraintName == "roles_tenant_id_normalized_name_key" {
		return role.ErrConflict
	}
	return err
}
