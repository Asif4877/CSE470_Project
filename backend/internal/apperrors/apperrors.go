// Package apperrors defines the small set of business-rule errors shared by the
// service layer. Services return these errors; controllers translate them into
// HTTP responses in one place (controllers.respondError). This keeps HTTP
// details out of the services and business rules out of the controllers.
package apperrors

import (
	"errors"
	"net/http"
)

// Kind classifies a business-rule failure.
type Kind int

const (
	KindValidation   Kind = iota + 1 // the request data is invalid          -> 400
	KindUnauthorized                 // not signed in                         -> 401
	KindForbidden                    // signed in but not allowed             -> 403
	KindNotFound                     // resource missing or not visible       -> 404
	KindConflict                     // state conflict / duplicate            -> 409
)

// Error is a business-rule error with a message that is safe to show users.
type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

func Validation(message string) *Error   { return &Error{KindValidation, message} }
func Unauthorized(message string) *Error { return &Error{KindUnauthorized, message} }
func Forbidden(message string) *Error    { return &Error{KindForbidden, message} }
func NotFound(message string) *Error     { return &Error{KindNotFound, message} }
func Conflict(message string) *Error     { return &Error{KindConflict, message} }

// HTTPStatus returns the HTTP status and user-safe message for err.
// ok is false when err is not an *Error (an unexpected/internal failure).
func HTTPStatus(err error) (status int, message string, ok bool) {
	var appErr *Error
	if !errors.As(err, &appErr) {
		return http.StatusInternalServerError, "something went wrong, please try again", false
	}

	switch appErr.Kind {
	case KindValidation:
		return http.StatusBadRequest, appErr.Message, true
	case KindUnauthorized:
		return http.StatusUnauthorized, appErr.Message, true
	case KindForbidden:
		return http.StatusForbidden, appErr.Message, true
	case KindNotFound:
		return http.StatusNotFound, appErr.Message, true
	case KindConflict:
		return http.StatusConflict, appErr.Message, true
	}

	return http.StatusInternalServerError, "something went wrong, please try again", false
}

// Is reports whether err is an *Error of the given kind.
func Is(err error, kind Kind) bool {
	var appErr *Error
	return errors.As(err, &appErr) && appErr.Kind == kind
}
