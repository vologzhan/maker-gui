package models

import (
	"errors"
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

// Conflict — ошибка 409 «имя занято» вне пакета моделей (проверки в обработчиках).
func Conflict(format string, args ...any) error {
	return conflict(format, args...)
}

func unprocessable(format string, args ...any) error {
	return &StatusError{http.StatusUnprocessableEntity, fmt.Sprintf(format, args...)}
}

func forbidden(format string, args ...any) error {
	return &StatusError{http.StatusForbidden, fmt.Sprintf(format, args...)}
}

// FieldError — недопустимое значение поля запроса. Name — json-имя поля (у элементов
// массивов — items[0].name); taken — имя занято (см. nameTaken).
type FieldError struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	// Confirm — значения верны, но запись ждёт выбора в окне связанных сущностей
	Confirm bool `json:"confirm,omitempty"`
	taken   bool
	// unsaved — ссылка на незаписанный черновик: узел ждёт запись цели (FAQ 25.2)
	unsaved bool
}

// FieldErrors — ответ 400 со списком ошибок полей: {"errors": [...]}.
type FieldErrors []FieldError

// Error — первое сообщение (для тоста и логов).
func (e FieldErrors) Error() string {
	if len(e) == 0 {
		return ""
	}
	return e[0].Message
}

func (e FieldErrors) StatusCode() int { return http.StatusBadRequest }

// FieldErrorsBody — тело ответа 400.
func (e FieldErrors) FieldErrorsBody() any {
	return struct {
		Errors FieldErrors `json:"errors"`
	}{e}
}

// FieldErr — ошибка значения поля name (400).
func FieldErr(name, format string, args ...any) error {
	return FieldErrors{{Name: name, Message: fmt.Sprintf(format, args...)}}
}

// NameTaken — имя поля занято (400); nameTaken по умолчанию его узнаёт.
func NameTaken(name, format string, args ...any) error {
	return FieldErrors{{Name: name, Message: fmt.Sprintf(format, args...), taken: true}}
}

// ConfirmErr — запись поля name ждёт выбора в окне связанных сущностей (400).
func ConfirmErr(name, message string) error {
	return FieldErrors{{Name: name, Message: message, Confirm: true}}
}

// WithoutWaiting — ошибки в самих значениях: без ссылок на незаписанные черновики (их снимает запись
// цели) и без ожидания выбора в окне.
func (e FieldErrors) WithoutWaiting() FieldErrors {
	var out FieldErrors
	for _, fe := range e {
		if !fe.unsaved && !fe.Confirm {
			out = append(out, fe)
		}
	}
	return out
}

// nameTaken — ошибка «имя занято» (NameTaken).
func nameTaken(err error) bool {
	var fe FieldErrors
	return errors.As(err, &fe) && len(fe) > 0 && fe[0].taken
}
