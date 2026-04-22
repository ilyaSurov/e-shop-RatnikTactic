package util

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// IsPostgresUniqueViolation reports a unique constraint violation (SQLSTATE 23505).
func IsPostgresUniqueViolation(err error) bool {
	var e *pgconn.PgError
	return errors.As(err, &e) && e.Code == "23505"
}
