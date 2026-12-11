package models

import (
	"errors"
	"fmt"
	"net/http"
)

// Основы имён по умолчанию (FAQ 4): колонка, DTO-тип и поле, созданные без имени,
// получают первое свободное из основа, основа_1, основа_2… Сервис, таблица,
// контроллер и endpoint без имени не создаются (FAQ 19).
const (
	DefaultAttributeName = "new_column"
	DefaultDtoName       = "new_dto"
	DefaultFieldName     = "new_field"
)

// OrDefaultName — name, если оно задано и free его принимает, иначе (пустое name)
// первое имя по умолчанию от base, которое free не отвергает как занятое (409).
// Другие ошибки free возвращаются.
func OrDefaultName(name, base string, free func(string) error) (string, error) {
	if name != "" {
		return name, free(name)
	}

	for i := 0; ; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s_%d", base, i)
		}

		err := free(candidate)
		if !nameTaken(err) {
			return candidate, err
		}
	}
}

// nameTaken — ошибка «имя занято» (409 модели).
func nameTaken(err error) bool {
	var status *StatusError
	return errors.As(err, &status) && status.status == http.StatusConflict
}
