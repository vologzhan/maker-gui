package models

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Основы имён по умолчанию (FAQ 4, 29): узел, созданный без имени, получает
// первое свободное из основа, основа_1, основа_2… (у сервиса — через дефис).
const (
	DefaultServiceName    = "new-service"
	DefaultEntityName     = "new_table"
	DefaultAttributeName  = "new_column"
	DefaultControllerName = "new_controller"
	DefaultEndpointName   = "new_endpoint"
	DefaultDtoName        = "new_dto"
	DefaultFieldName      = "new_field"
)

// OrDefaultName — name, если оно задано и free его принимает, иначе (пустое name)
// первое имя по умолчанию от base, которое free не отвергает как занятое (409).
// Другие ошибки free возвращаются.
func OrDefaultName(name, base string, free func(string) error) (string, error) {
	if name != "" {
		return name, free(name)
	}

	sep := "_"
	if strings.Contains(base, "-") {
		sep = "-"
	}

	for i := 0; ; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s%s%d", base, sep, i)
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
