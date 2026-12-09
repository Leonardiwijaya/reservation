package service

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid input")
	ErrConflict            = errors.New("resource conflict")
	ErrNotFound            = errors.New("resource not found")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)

type AppError struct {
	Code    error
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Code
}
