package models

import (
	"fmt"
	"net/http"
)

// StatusError — ошибка модели с HTTP-статусом: 400 — недопустимое значение,
// 409 — имя занято или узел используется.
type StatusError struct {
	status int
	msg    string
}

func (e *StatusError) Error() string   { return e.msg }
func (e *StatusError) StatusCode() int { return e.status }

func badRequest(format string, args ...any) error {
	return &StatusError{http.StatusBadRequest, fmt.Sprintf(format, args...)}
}

func conflict(format string, args ...any) error {
	return &StatusError{http.StatusConflict, fmt.Sprintf(format, args...)}
}

func forbidden(format string, args ...any) error {
	return &StatusError{http.StatusForbidden, fmt.Sprintf(format, args...)}
}
