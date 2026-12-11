package request

import (
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

var snakeName = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// HttpMethods — методы, которые можно выбрать для endpoint.
var HttpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// validateName — имя в snake_case; пустое — имя по умолчанию (FAQ 4).
func validateName(field, value string) error {
	if value != "" && !snakeName.MatchString(value) {
		return fmt.Errorf("%s: '%s' must be snake_case (a-z, 0-9, _), e.g. get_active", field, value)
	}
	return nil
}

// validateRequiredName — обязательное имя в snake_case: у таблицы, контроллера и
// endpoint имени по умолчанию нет (FAQ 19).
func validateRequiredName(value string) error {
	if value == "" {
		return errNameRequired
	}
	return validateName("name", value)
}

var errNameRequired = errors.New("name: required")

var kebabName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// validateServiceName — обязательное имя сервиса в kebab-case (FAQ 5, 37, 19), e.g. service-1.
func validateServiceName(value string) error {
	if value == "" {
		return errNameRequired
	}
	if !kebabName.MatchString(value) {
		return fmt.Errorf("name: '%s' must be kebab-case (a-z, 0-9, -), e.g. service-1", value)
	}
	return nil
}

func (r ServiceCreate) Validate() error { return validateServiceName(r.Name) }
func (r ServiceUpdate) Validate() error { return validateServiceName(r.Name) }

// routePath — путь маршрута: пустой или из сегментов "/seg", "/:param".
var routePath = regexp.MustCompile(`^(/[A-Za-z0-9_.*:\-]*)*$`)

func validatePath(value string) error {
	if !routePath.MatchString(value) {
		return fmt.Errorf("path: '%s' must be empty or like /items/:id", value)
	}
	return nil
}

// validateMethod — метод endpoint; пустой допустим (черновик).
func validateMethod(value string) error {
	if value != "" && !slices.Contains(HttpMethods, value) {
		return fmt.Errorf("method: '%s' must be one of %v", value, HttpMethods)
	}
	return nil
}

func (r DtoCreate) Validate() error { return validateName("name", r.Name) }
func (r DtoUpdate) Validate() error { return validateName("name", r.Name) }

// fieldParts — части, в которых лежит поле DTO.
var fieldParts = []string{"request", "response", "dto"}

var fieldSources = []string{typeconv.SourcePath, typeconv.SourceQuery, typeconv.SourceBody}

func (r FieldCreate) Validate() error {
	var partErr error
	if !slices.Contains(fieldParts, r.Part) {
		partErr = fmt.Errorf("part: '%s' must be one of %v", r.Part, fieldParts)
	}
	return errors.Join(partErr, validateField(r.Name, r.Type, r.Source))
}

func (r FieldUpdate) Validate() error { return validateField(r.Name, r.Type, r.Source) }

// validateField — формат поля DTO; пустые тип и источник допустимы (черновик).
func validateField(name, typeName, source string) error {
	errs := []error{validateName("name", name)}
	if typeName != "" {
		errs = append(errs, validateName("type", typeName))
	}
	if source != "" && !slices.Contains(fieldSources, source) {
		errs = append(errs, fmt.Errorf("source: '%s' must be one of %v", source, fieldSources))
	}
	return errors.Join(errs...)
}

func (r EntityCreate) Validate() error { return validateRequiredName(r.Name) }
func (r EntityUpdate) Validate() error {
	return errors.Join(validateRequiredName(r.Name), validateLinkColumns(r.M2m, r.LinkColumns))
}

// validateLinkColumns — связующая пара связки (FAQ 11, 13, 18): без галочки m2m пусто, с ней —
// пусто (пара не меняется) или две разные колонки.
func validateLinkColumns(m2m bool, ids []uuid.UUID) error {
	switch {
	case !m2m && len(ids) > 0:
		return errors.New("link_columns: must be empty when m2m is false")
	case len(ids) != 0 && len(ids) != 2:
		return errors.New("link_columns: must be empty or contain 2 columns")
	case len(ids) == 2 && ids[0] == ids[1]:
		return errors.New("link_columns: columns must differ")
	}
	return nil
}

// у колонки type может быть пустым — черновик (FAQ 13)
func (r AttributeCreate) Validate() error { return validateName("name_db", r.NameDb) }
func (r AttributeUpdate) Validate() error { return validateName("name_db", r.NameDb) }

func (r ControllerCreate) Validate() error {
	return errors.Join(validateRequiredName(r.Name), validatePath(r.Path))
}
func (r ControllerUpdate) Validate() error {
	return errors.Join(validateRequiredName(r.Name), validatePath(r.Path))
}

func (r EndpointCreate) Validate() error { return validateEndpoint(r.Name, r.Method, r.Path) }
func (r EndpointUpdate) Validate() error { return validateEndpoint(r.Name, r.Method, r.Path) }

func validateEndpoint(name, method, path string) error {
	return errors.Join(validateRequiredName(name), validateMethod(method), validatePath(path))
}

// goExported — идентификатор Go, экспортируемый: имя поля struct модели (FAQ 45).
var goExported = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

// Validate — имя связи; пустое — автоимя.
func (r RelationUpdate) Validate() error {
	if r.Name != "" && !goExported.MatchString(r.Name) {
		return fmt.Errorf("name: '%s' must be an exported Go identifier, e.g. Children", r.Name)
	}
	return nil
}
