// Package apperror defines the common application error type and its
// mapping to HTTP status codes / response bodies, per the fail-fast
// error propagation pattern decided in nfr-design/nfr-design-patterns.md.
package apperror

import "net/http"

// Code identifies the category of an application error.
type Code string

const (
	CodeValidation   Code = "VALIDATION_ERROR"
	CodeNotFound     Code = "NOT_FOUND"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeConflict     Code = "CONFLICT"
	CodeInternal     Code = "INTERNAL_ERROR"
)

// AppError is the common error type propagated from Domain/Service layers
// up to the Handler layer, where it is converted into an HTTP response.
type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates an AppError without an underlying cause.
func New(code Code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Wrap creates an AppError that wraps an underlying cause for logging,
// while exposing only Code/Message to the client.
func Wrap(code Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// HTTPStatus maps an error Code to the HTTP status code returned to clients.
func (c Code) HTTPStatus() int {
	switch c {
	case CodeValidation:
		return http.StatusBadRequest
	case CodeNotFound:
		return http.StatusNotFound
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// Body is the JSON shape returned to clients for any error response,
// e.g. {"error": {"code": "VALIDATION_ERROR", "message": "..."}}.
type Body struct {
	Error BodyDetail `json:"error"`
}

type BodyDetail struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

// ToBody converts an AppError into the client-facing response body,
// never leaking the wrapped internal error.
func (e *AppError) ToBody() Body {
	return Body{Error: BodyDetail{Code: e.Code, Message: e.Message}}
}
