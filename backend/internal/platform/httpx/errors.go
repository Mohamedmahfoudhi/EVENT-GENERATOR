// Package httpx holds the HTTP conventions shared by every module.
package httpx

import (
	"net/http"
	"time"
)

// FieldError describes one invalid field. Code is stable and used by clients for translation.
type FieldError struct {
	Field string `json:"field"`
	Code  string `json:"code"`
	Param string `json:"param,omitempty"`
}

// Error is an error that is safe to show to the client. Every other error becomes a 500.
type Error struct {
	Status     int
	Code       string
	Message    string
	Fields     []FieldError
	RetryAfter time.Duration
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func NewError(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func BadRequest(code, message string) *Error { return NewError(http.StatusBadRequest, code, message) }
func Forbidden(code, message string) *Error  { return NewError(http.StatusForbidden, code, message) }
func Conflict(code, message string) *Error   { return NewError(http.StatusConflict, code, message) }

func Invalid(fields ...FieldError) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: "validation_failed", Message: "Some fields are invalid.", Fields: fields}
}

func TooManyRequests(retryAfter time.Duration) *Error {
	return &Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "Too many requests. Try again later.", RetryAfter: retryAfter}
}

var (
	ErrNotFound        = NewError(http.StatusNotFound, "not_found", "The resource does not exist.")
	ErrUnauthenticated = NewError(http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
	ErrForbidden       = NewError(http.StatusForbidden, "forbidden", "You do not have permission to do this.")
	ErrUnavailable     = NewError(http.StatusServiceUnavailable, "service_unavailable", "The service is temporarily unavailable.")
)
