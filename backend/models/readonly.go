package models

import (
	"fmt"
	"net/http"
)

// ReadOnlyError — изменение сервиса из набора шаблонов только для просмотра.
type ReadOnlyError struct {
	Set string
}

func (e *ReadOnlyError) Error() string {
	return fmt.Sprintf("template set '%s' is read-only", e.Set)
}

func (e *ReadOnlyError) StatusCode() int { return http.StatusForbidden }

// writable возвращает ошибку, если сервис нельзя изменять.
func (s *Service) writable() error {
	if s.root.set.ReadOnly {
		return &ReadOnlyError{s.root.set.Name}
	}

	return nil
}

// ReadOnly — сервис только для просмотра.
func (s *Service) ReadOnly() bool { return s.root.set.ReadOnly }

// ChangedOnDiskError — файл изменился вне maker-gui после чтения; изменение
// не записано, исходники перечитаны.
type ChangedOnDiskError struct {
	err error
}

func (e *ChangedOnDiskError) Error() string {
	return e.err.Error() + ": sources were reloaded, repeat the action"
}

func (e *ChangedOnDiskError) Unwrap() error   { return e.err }
func (e *ChangedOnDiskError) StatusCode() int { return http.StatusConflict }
