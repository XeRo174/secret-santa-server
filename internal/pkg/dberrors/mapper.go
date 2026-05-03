package dberrors

import (
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mattn/go-sqlite3"
	"gorm.io/gorm"
	"secret-santa/internal/pkg/types"
	"strings"
)

func Map(err error, message, debug string) *types.AppError {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return types.ExtendAppError(message, debug, err, types.ErrNotFound)
	}

	//--sqlite
	//https://www.sqlite.org/c3ref/c_abort.html
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) {
		if errors.Is(sqliteErr.Code, sqlite3.ErrConstraint) {
			if strings.Contains(err.Error(), "UNIQUE") {
				return types.ExtendAppError(message, debug, err, types.ErrConflict)
			}
			if strings.Contains(err.Error(), "FOREIGN KEY") {
				return types.ExtendAppError(message, debug, err, types.ErrBadRequest)
			}
			if strings.Contains(err.Error(), "NOT NULL") {
				return types.ExtendAppError(message, debug, err, types.ErrBadRequest)
			}
			if strings.Contains(err.Error(), "CHECK constraint failed") {
				return types.ExtendAppError(message, debug, err, types.ErrBadRequest)
			}
		}
	}

	//--postgresql
	//https://www.postgresql.org/docs/11/errcodes-appendix.html
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": //unique_violation
			return types.ExtendAppError(message, debug, err, types.ErrConflict)
		case "23503": //foreign key violation
			return types.ExtendAppError(message, debug, err, types.ErrBadRequest)
		case "23502": //not null violation
			return types.ExtendAppError(message, debug, err, types.ErrBadRequest)
		case "23514":
			return types.ExtendAppError(message, debug, err, types.ErrBadRequest)
		}
	}
	//unpredicted err
	return types.ExtendAppError(message, debug, err, types.ErrInternal)
}
