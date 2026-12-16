package http

import (
	"bytes"
	"context"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout = 10 * time.Second
	retryPause     = 100 * time.Millisecond
)

type settings struct {
	url     string
	timeout time.Duration
	retries int
}

// Option меняет настройки клиента или одного вызова Call.
type Option func(*settings)

// Timeout — время одной попытки.
func Timeout(d time.Duration) Option {
	return func(s *settings) { s.timeout = d }
}

// Retries — сколько раз повторить попытку после ошибки.
func Retries(n int) Option {
	return func(s *settings) { s.retries = n }
}

// Client — клиент к одному сервису.
type Client struct {
	s settings
}

func NewClient(url string, options ...Option) *Client {
	s := settings{url: url, timeout: defaultTimeout}
	for _, option := range options {
		option(&s)
	}
	return &Client{s: s}
}

// ResponseError — ответ сервиса с кодом 4xx или 5xx. Метода StatusCode у неё нет: иначе
// Handler вернёт наружу чужой код вместо 500.
type ResponseError struct {
	Method string
	URL    string
	Status int
	Body   []byte
}

func (e *ResponseError) Error() string {
	return fmt.Sprintf("%s %s: status %d", e.Method, e.URL, e.Status)
}

type outgoing struct {
	method string
	url    string
	header http.Header
	body   []byte
}

// Call отправляет запрос method path к сервису клиента и разбирает ответ в Res.
// Поля req читаются по тегам path, query, header и json, как в bind. POST и PATCH не
// повторяются, если повтор не задан в самом вызове.
func Call[Res any](ctx context.Context, c *Client, method, path string, req any, options ...Option) (*Res, error) {
	s := c.s
	if method == http.MethodPost || method == http.MethodPatch {
		s.retries = 0
	}
	for _, option := range options {
		option(&s)
	}
	out, err := build(s.url, method, path, req)
	if err != nil {
		return nil, err
	}
	status, data, err := doRetry(ctx, s, out)
	if err != nil {
		return nil, err
	}
	return decode[Res](status, data)
}

// doRetry выполняет попытки, пока не придёт ответ или не кончатся повторы.
func doRetry(ctx context.Context, s settings, out outgoing) (int, []byte, error) {
	for attempt := 0; ; attempt++ {
		status, data, err := do(ctx, s.timeout, out)
		if err == nil || attempt >= s.retries || !retryable(err) || ctx.Err() != nil {
			return status, data, err
		}
		if err := pause(ctx); err != nil {
			return 0, nil, err
		}
	}
}

func decode[Res any](status int, data []byte) (*Res, error) {
	var res Res
	if status == http.StatusNoContent || len(data) == 0 {
		return &res, nil
	}
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, fmt.Errorf("response: %w", err)
	}
	return &res, nil
}

func retryable(err error) bool {
	var re *ResponseError
	if errors.As(err, &re) {
		return re.Status >= http.StatusInternalServerError
	}
	return true
}

func pause(ctx context.Context) error {
	t := time.NewTimer(retryPause)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// do выполняет одну попытку с собственным таймаутом.
func do(ctx context.Context, timeout time.Duration, out outgoing) (int, []byte, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var body io.Reader
	if out.body != nil {
		body = bytes.NewReader(out.body)
	}
	req, err := http.NewRequestWithContext(ctx, out.method, out.url, body)
	if err != nil {
		return 0, nil, err
	}
	req.Header = out.header.Clone()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode > 299 {
		return resp.StatusCode, nil, &ResponseError{Method: out.method, URL: out.url, Status: resp.StatusCode, Body: data}
	}
	return resp.StatusCode, data, nil
}

var placeholder = regexp.MustCompile(`:([A-Za-z_][A-Za-z0-9_]*)`)

// build собирает адрес, заголовки и тело запроса из полей req.
func build(base, method, path string, req any) (outgoing, error) {
	v := reflect.Indirect(reflect.ValueOf(req))
	if !v.IsValid() {
		v = reflect.ValueOf(Empty{})
	}
	if v.Kind() != reflect.Struct {
		return outgoing{}, fmt.Errorf("request must be a struct, got %s", v.Kind())
	}

	p := parts{path: map[string]string{}, query: url.Values{}, header: http.Header{}, body: jsonBody{}}
	for i := range v.NumField() {
		f := v.Type().Field(i)
		if !f.IsExported() || isNil(v.Field(i)) {
			continue
		}
		if err := p.add(f, v.Field(i)); err != nil {
			return outgoing{}, err
		}
	}
	return p.outgoing(base, method, path)
}

// parts — значения полей запроса по местам, куда они уходят.
type parts struct {
	path   map[string]string
	query  url.Values
	header http.Header
	body   jsonBody
}

// add кладёт значение v поля f во все его источники.
func (p parts) add(f reflect.StructField, v reflect.Value) error {
	for _, source := range []struct {
		name string
		set  func(name string, vals []string) error
	}{
		{f.Tag.Get("path"), p.setPath},
		{tagName("query")(f), p.setQuery},
		{headerName(f), p.setHeader},
	} {
		if source.name == "" {
			continue
		}
		vals, err := values(v)
		if err == nil {
			err = source.set(source.name, vals)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", source.name, err)
		}
	}
	return p.addBody(f, v)
}

func (p parts) setPath(name string, vals []string) error {
	if len(vals) != 1 {
		return errors.New("path parameter must have one value")
	}
	p.path[name] = vals[0]
	return nil
}

func (p parts) setQuery(name string, vals []string) error {
	for _, val := range vals {
		p.query.Add(name, val)
	}
	return nil
}

func (p parts) setHeader(name string, vals []string) error {
	p.header.Set(name, strings.Join(vals, ", "))
	return nil
}

func (p parts) addBody(f reflect.StructField, v reflect.Value) error {
	name := jsonName(f)
	if name == "" || hasSource(f) && !hasTag(f, "json") {
		return nil
	}
	data, err := json.Marshal(v.Interface())
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	p.body[name] = data
	return nil
}

// outgoing — запрос method path к сервису base; тело — только если есть поля тела.
func (p parts) outgoing(base, method, path string) (outgoing, error) {
	path, err := expandPath(path, p.path)
	if err != nil {
		return outgoing{}, err
	}
	out := outgoing{method: method, url: strings.TrimRight(base, "/") + path, header: p.header}
	if len(p.query) > 0 {
		out.url += "?" + p.query.Encode()
	}
	if len(p.body) > 0 {
		if out.body, err = json.Marshal(p.body); err != nil {
			return outgoing{}, err
		}
		out.header.Set("Content-Type", "application/json")
	}
	return out, nil
}

// expandPath подставляет значения в :имя; параметр без значения — ошибка до отправки.
func expandPath(path string, vals map[string]string) (string, error) {
	for _, m := range placeholder.FindAllStringSubmatch(path, -1) {
		if vals[m[1]] == "" {
			return "", fmt.Errorf("path %s: no value for %s", path, m[1])
		}
	}
	return placeholder.ReplaceAllStringFunc(path, func(m string) string {
		return url.PathEscape(vals[m[1:]])
	}), nil
}

func hasTag(f reflect.StructField, tag string) bool {
	_, ok := f.Tag.Lookup(tag)
	return ok
}

// hasSource — поле читается из path, query или header; без такого тега поле идёт в тело.
func hasSource(f reflect.StructField) bool {
	return hasTag(f, "path") || hasTag(f, "query") || hasTag(f, "header")
}

func isNil(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// values — строковые значения поля: список — по элементам, остальное — одно значение.
func values(v reflect.Value) ([]string, error) {
	if isNil(v) {
		return nil, nil
	}
	if v.Kind() == reflect.Pointer {
		return values(v.Elem())
	}
	if isList(v.Type()) {
		out := make([]string, 0, v.Len())
		for i := range v.Len() {
			vals, err := values(v.Index(i))
			if err != nil {
				return nil, err
			}
			out = append(out, vals...)
		}
		return out, nil
	}
	s, err := text(v)
	return []string{s}, err
}

// text — значение одного поля: время и uuid — текстом, скаляр — строкой, остальное — JSON.
func text(v reflect.Value) (string, error) {
	ptr := reflect.New(v.Type())
	ptr.Elem().Set(v)
	if m, ok := ptr.Interface().(encoding.TextMarshaler); ok {
		b, err := m.MarshalText()
		return string(b), err
	}
	switch {
	case v.Kind() == reflect.String:
		return v.String(), nil
	case v.Kind() == reflect.Bool:
		return strconv.FormatBool(v.Bool()), nil
	case v.CanInt():
		return strconv.FormatInt(v.Int(), 10), nil
	case v.CanUint():
		return strconv.FormatUint(v.Uint(), 10), nil
	case v.CanFloat():
		return strconv.FormatFloat(v.Float(), 'f', -1, v.Type().Bits()), nil
	}
	b, err := json.Marshal(v.Interface())
	return string(b), err
}
