// Package apperr carries the errors a caller may see, with the HTTP status they map to.
package apperr

import (
	"fmt"
	"net/http"
)

type Error struct {
	Status int
	Msg    string
}

func (e *Error) Error() string { return e.Msg }

func Invalid(format string, args ...any) error {
	return &Error{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}

func Unauthorized(msg string) error { return &Error{http.StatusUnauthorized, msg} }

func Forbidden(msg string) error { return &Error{http.StatusForbidden, msg} }

func NotFound(what string) error {
	return &Error{http.StatusNotFound, "Không tìm thấy " + what}
}

func Conflict(msg string) error { return &Error{http.StatusConflict, msg} }

func Unavailable(msg string) error { return &Error{http.StatusServiceUnavailable, msg} }
