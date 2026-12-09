package models

import "net/http"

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
