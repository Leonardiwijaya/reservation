package service

import (
	"database/sql"
	"errors"
	"fmt"
	"reservation/internal/repository"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func TranslateDatabaseError(err error) error {
	if errors.Is(err, repository.ErrRoomUnavailable) {
		return fmt.Errorf("%w: room is not available for the selected dates", ErrConflict)
	}

	if errors.Is(err, repository.ErrBookingCancellationNotAllowed) {
		return fmt.Errorf("%w: booking cancellation not allowed", ErrConflict)
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = sql.ErrNoRows
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return err
	}

	field := extractConstraintField(pgErr)
	fmt.Printf("TABLE: %q", pgErr.TableName)
	fmt.Printf("REFERENCED TABLE: %q", extractReferencedTable(pgErr.Detail))

	switch pgErr.Code {
	case "23001":
		resource := extractReferencedResource(pgErr.ConstraintName)
		referencedTable := formatFieldName(extractReferencedTable(pgErr.Detail))

		message := "Cannot delete resource"

		if resource != "" {
			message = "Cannot delete " + resource
		}

		if referencedTable != "" {
			message += " because it is still referenced by " + referencedTable
		}

		return &AppError{
			Code:    ErrConflict,
			Message: message,
		}

	case "23505":
		return &AppError{
			Code:    ErrConflict,
			Message: field + " already exists",
		}

	case "23503":
		return &AppError{
			Code:    ErrInvalidInput,
			Message: field + " references a resource that does not exist",
		}

	case "23514":
		return &AppError{
			Code:    ErrInvalidInput,
			Message: field + " has an invalid value",
		}

	case "23502":
		field = formatFieldName(pgErr.ColumnName)

		return &AppError{
			Code:    ErrInvalidInput,
			Message: field + " is required",
		}
	}

	return err
}

func extractConstraintField(pgErr *pgconn.PgError) string {
	constraint := pgErr.ConstraintName

	constraint = strings.TrimSuffix(constraint, "_key")
	constraint = strings.TrimSuffix(constraint, "_fkey")
	constraint = strings.TrimSuffix(constraint, "_check")

	constraint = strings.TrimPrefix(constraint, "fk_")
	constraint = strings.TrimPrefix(constraint, "chk_")

	if pgErr.TableName != "" {
		constraint = strings.TrimPrefix(
			constraint,
			pgErr.TableName+"_",
		)
	}

	return formatFieldName(constraint)
}

func formatFieldName(field string) string {
	if field == "" {
		return "A field"
	}

	field = strings.ReplaceAll(field, "_", " ")
	words := strings.Fields(field)

	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}

func extractReferencedTable(detail string) string {
	const marker = "is referenced from table \""

	start := strings.Index(detail, marker)
	if start == -1 {
		return ""
	}

	start += len(marker)

	end := strings.Index(detail[start:], "\"")
	if end == -1 {
		return ""
	}

	return detail[start : start+end]
}

func extractReferencedResource(constraint string) string {
	const prefix = "fk_"

	if !strings.HasPrefix(constraint, prefix) {
		return ""
	}

	parts := strings.SplitN(strings.TrimPrefix(constraint, prefix), "_", 2)
	if len(parts) != 2 {
		return ""
	}

	return formatFieldName(parts[1])
}
