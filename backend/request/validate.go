package request

import (
	"fmt"
	"regexp"
	"slices"
)

var snakeName = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)

// HttpMethods — методы, которые можно выбрать для endpoint.
var HttpMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

func validateName(field, value string) error {
	if !snakeName.MatchString(value) {
		return fmt.Errorf("%s: '%s' must be snake_case (a-z, 0-9, _), e.g. get_active", field, value)
	}
	return nil
}

// routePath — путь маршрута: пустой или из сегментов "/seg", "/:param".
var routePath = regexp.MustCompile(`^(/[A-Za-z0-9_.*:\-]*)*$`)

func validatePath(value string) error {
	if !routePath.MatchString(value) {
		return fmt.Errorf("path: '%s' must be empty or like /items/:id", value)
	}
	return nil
}

func validateMethod(value string) error {
	if !slices.Contains(HttpMethods, value) {
		return fmt.Errorf("method: '%s' must be one of %v", value, HttpMethods)
	}
	return nil
}
