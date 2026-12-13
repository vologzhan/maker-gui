package http

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
)

// source — источник значений запроса: имя поля в нём и значение типа поля.
// ok=false — значения нет, поле остаётся как было.
type source struct {
	name  func(f reflect.StructField) string
	value func(t reflect.Type, name string) (v reflect.Value, ok bool, err error)
}

// bind заполняет req по тегам полей path, header, json (тело) и query. Поле может
// читаться из нескольких источников: path важнее header, header — тела, тело — query.
func bind(c echo.Context, req any) error {
	if _, ok := req.(*Empty); ok {
		return nil
	}
	path, err := pathValues(c)
	if err != nil {
		return err
	}
	body, err := bodyValues(c.Request())
	if err != nil {
		return err
	}
	query := c.QueryParams()
	header := c.Request().Header

	v := reflect.ValueOf(req).Elem()
	// от младшего к старшему: следующий заменяет значение предыдущего
	for _, src := range []source{
		{tagName("query"), fromStrings(func(name string) []string { return query[name] })},
		{jsonName, body.value},
		{headerName, fromHeader(header)},
		{tagName("path"), fromStrings(func(name string) []string { return path[name] })},
	} {
		if err := src.fill(v); err != nil {
			return err
		}
	}
	return nil
}

func (s source) fill(req reflect.Value) error {
	for i := range req.NumField() {
		field := req.Type().Field(i)
		name := s.name(field)
		if name == "" || !field.IsExported() {
			continue
		}
		v, ok, err := s.value(field.Type, name)
		if err != nil {
			return badRequest(fmt.Errorf("%s: %w", name, err))
		}
		if ok {
			req.Field(i).Set(v)
		}
	}
	return nil
}

func badRequest(err error) error {
	return echo.NewHTTPError(http.StatusBadRequest, err.Error())
}

func tagName(tag string) func(reflect.StructField) string {
	return func(f reflect.StructField) string { return f.Tag.Get(tag) }
}

var wordStart = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// headerName — имя заголовка; пустой тег header — по имени поля: UserId → User-Id.
func headerName(f reflect.StructField) string {
	name, ok := f.Tag.Lookup("header")
	if ok && name == "" {
		return wordStart.ReplaceAllString(f.Name, "$1-$2")
	}
	return name
}

// jsonName — ключ поля в теле, как в encoding/json: без имени в теге — имя поля, "-" — не из тела.
func jsonName(f reflect.StructField) string {
	tag := f.Tag.Get("json")
	if tag == "-" {
		return ""
	}
	if name, _, _ := strings.Cut(tag, ","); name != "" {
		return name
	}
	return f.Name
}

// pathValues — параметры пути. echo берёт их из RawPath, если он есть, и не раскодирует.
func pathValues(c echo.Context) (url.Values, error) {
	out := url.Values{}
	for _, name := range c.ParamNames() {
		value := c.Param(name)
		if c.Request().URL.RawPath != "" {
			var err error
			if value, err = url.PathUnescape(value); err != nil {
				return nil, badRequest(fmt.Errorf("%s: %w", name, err))
			}
		}
		out.Set(name, value)
	}
	return out, nil
}

type jsonBody map[string]json.RawMessage

// bodyValues — поля тела; пустое тело допустимо, непустое — только JSON-объект.
func bodyValues(r *http.Request) (jsonBody, error) {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var httpErr *echo.HTTPError
		if errors.As(err, &httpErr) {
			return nil, httpErr
		}
		return nil, badRequest(err)
	}
	if len(data) == 0 {
		return nil, nil
	}
	if contentType, _, _ := mime.ParseMediaType(r.Header.Get(echo.HeaderContentType)); contentType != echo.MIMEApplicationJSON {
		return nil, echo.ErrUnsupportedMediaType
	}
	var body jsonBody
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, badRequest(err)
	}
	return body, nil
}

func (b jsonBody) value(t reflect.Type, name string) (reflect.Value, bool, error) {
	raw, ok := b.find(name)
	if !ok {
		return reflect.Value{}, false, nil
	}
	v := reflect.New(t)
	return v.Elem(), true, json.Unmarshal(raw, v.Interface())
}

// find ищет ключ, как encoding/json: точное совпадение, затем без учёта регистра.
func (b jsonBody) find(name string) (json.RawMessage, bool) {
	if raw, ok := b[name]; ok {
		return raw, true
	}
	for _, key := range slices.Sorted(maps.Keys(b)) {
		if strings.EqualFold(key, name) {
			return b[key], true
		}
	}
	return nil, false
}

// fromStrings — чтение поля из источника, где значения — строки.
func fromStrings(get func(name string) []string) func(reflect.Type, string) (reflect.Value, bool, error) {
	return func(t reflect.Type, name string) (reflect.Value, bool, error) {
		values := get(name)
		if len(values) == 0 {
			return reflect.Value{}, false, nil
		}
		v, err := parseAll(t, values)
		return v, true, err
	}
}

// fromHeader — чтение поля из заголовка. Для среза значения делятся по запятой: так браузер
// склеивает повторы заголовка; запятая внутри элемента не поддерживается.
func fromHeader(header http.Header) func(reflect.Type, string) (reflect.Value, bool, error) {
	return func(t reflect.Type, name string) (reflect.Value, bool, error) {
		values := header.Values(name)
		if isList(t) || t.Kind() == reflect.Pointer && isList(t.Elem()) {
			var items []string
			for _, value := range values {
				for item := range strings.SplitSeq(value, ",") {
					items = append(items, strings.TrimSpace(item))
				}
			}
			values = items
		}
		return fromStrings(func(string) []string { return values })(t, name)
	}
}

// isList — срез значений; json.RawMessage — одно значение.
func isList(t reflect.Type) bool {
	return t.Kind() == reflect.Slice && t != reflect.TypeFor[json.RawMessage]()
}

// parseAll разбирает значения одного имени: срез получает все, остальные типы — первое.
func parseAll(t reflect.Type, values []string) (reflect.Value, error) {
	if t.Kind() == reflect.Pointer {
		elem, err := parseAll(t.Elem(), values)
		if err != nil {
			return elem, err
		}
		v := reflect.New(t.Elem())
		v.Elem().Set(elem)
		return v, nil
	}
	if !isList(t) {
		return parse(t, values[0])
	}
	list := reflect.MakeSlice(t, 0, len(values))
	for _, s := range values {
		elem, err := parseAll(t.Elem(), []string{s})
		if err != nil {
			return list, err
		}
		list = reflect.Append(list, elem)
	}
	return list, nil
}

// parse разбирает одно значение: TextUnmarshaler (uuid, time), скаляр, остальное — JSON.
// Пустая строка для числа и bool — нулевое значение.
func parse(t reflect.Type, s string) (reflect.Value, error) {
	ptr := reflect.New(t)
	v := ptr.Elem()
	if text, ok := ptr.Interface().(encoding.TextUnmarshaler); ok {
		return v, text.UnmarshalText([]byte(s))
	}
	switch {
	case t.Kind() == reflect.String:
		v.SetString(s)
		return v, nil
	case t.Kind() == reflect.Bool || v.CanInt() || v.CanUint() || v.CanFloat():
		if s == "" {
			return v, nil
		}
		return v, setScalar(v, s)
	}
	return v, json.Unmarshal([]byte(s), ptr.Interface())
}

// setScalar записывает в v число или bool.
func setScalar(v reflect.Value, s string) error {
	switch {
	case v.CanInt():
		n, err := strconv.ParseInt(s, 10, v.Type().Bits())
		v.SetInt(n)
		return err
	case v.CanUint():
		n, err := strconv.ParseUint(s, 10, v.Type().Bits())
		v.SetUint(n)
		return err
	case v.CanFloat():
		n, err := strconv.ParseFloat(s, v.Type().Bits())
		v.SetFloat(n)
		return err
	}
	b, err := strconv.ParseBool(s)
	v.SetBool(b)
	return err
}
