package models

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/slices"
	"github.com/vologzhan/maker-common/strcase"
)

const (
	clientNamespace = "client"
	clientName      = "name"
	clientSource    = "source"
	clientEnv       = "env"
	clientTimeoutMs = "timeout_ms"
	clientRetries   = "retries"
)

// Строка <ключ>_URL — отдельный узел сервиса: у неё свой адрес в .env и в .env.example.
const (
	envNamespace  = "env"
	envName       = "name"
	envUrl        = "url"
	envUrlExample = "url_example"
)

// Client — http-клиент сервиса: папка client/<имя>. Методы — Endpoint, Request и Response — по
// одному файлу Dto.
type Client struct {
	dtoSpace
	node      *maker.Node
	service   *Service
	files     map[Section]*DtoFile
	endpoints []*Endpoint
}

func (c *Client) Id() uuid.UUID     { return c.node.Id() }
func (c *Client) Name() string      { return strcase.ToKebab(c.node.ValueString(clientName)) }
func (c *Client) Service() *Service { return c.service }

// Source — имя сервиса-источника; пусто — клиент ручной.
func (c *Client) Source() string { return c.node.ValueString(clientSource) }

// Manual — клиент ручной: методы и Dto вводятся, а не выбираются из источника (№31).
func (c *Client) Manual() bool { return c.Source() == "" }

// EnvKey — начало ключа .env: у USER_SERVICE_URL — USER_SERVICE.
func (c *Client) EnvKey() string { return c.node.ValueString(clientEnv) }

// EnvKeyOf — ключ .env клиента name по умолчанию.
func EnvKeyOf(name string) string { return strcase.ToScreamerSnake(name) }

// Values — значения клиента; ошибка — таймаут или повторы в коде не число (остальные значения всё
// равно возвращаются).
func (c *Client) Values() (ClientValues, error) {
	v := ClientValues{Name: c.Name(), Source: c.Source(), ClientSettings: ClientSettings{EnvKey: c.EnvKey()}}
	env, err := c.service.envNode(c.EnvKey())
	if err != nil {
		return v, err
	}
	v.Url = urlOf(env)

	var errs FieldErrors
	for _, setting := range []struct {
		name string
		to   *int
	}{{clientTimeoutMs, &v.TimeoutMs}, {clientRetries, &v.Retries}} {
		n, err := parseNumber(setting.name, c.node.ValueString(setting.name))
		errs = append(errs, err...)
		if n != nil {
			*setting.to = *n
		} else if len(err) == 0 {
			errs = append(errs, required(setting.name)...)
		}
	}
	if len(errs) > 0 {
		return v, errs
	}

	return v, nil
}

// parseNumber — число из кода; пусто — nil.
func parseNumber(name, value string) (*int, FieldErrors) {
	if value == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return nil, bad(name, "'%s' is not a number", value)
	}

	return &n, nil
}

// DtoFiles — единственный файл раздела: client/<имя>/request.go или response.go.
func (c *Client) DtoFiles(section Section) ([]*DtoFile, error) {
	return []*DtoFile{c.files[section]}, nil
}

// SetDtoFileId — файл раздела нового клиента получает id своего черновика: на него уже ссылаются Dto.
func (c *Client) SetDtoFileId(section Section, id uuid.UUID) { c.files[section].id = id }

// Endpoints — методы клиента в порядке кода.
func (c *Client) Endpoints() ([]*Endpoint, error) {
	if c.endpoints == nil {
		nodes, err := c.node.Children("endpoint")
		if err != nil {
			return nil, err
		}
		c.endpoints = make([]*Endpoint, 0, len(nodes))
		for _, node := range nodes {
			c.endpoints = append(c.endpoints, &Endpoint{node: node, client: c})
		}
	}

	return c.endpoints, nil
}

// Update меняет адрес, таймаут, повторы и ключ .env. Прежний адрес в файлах не переписывается, но
// в существующий файл без строки клиента она дописывается.
func (c *Client) Update(s ClientSettings) error {
	if s.EnvKey == "" {
		s.EnvKey = c.EnvKey()
	}
	if err := c.CheckSettings(s); err != nil {
		return err
	}
	if err := c.setEnvKey(s.EnvKey, s.Url); err != nil {
		return err
	}

	return c.node.SetValues(s.nodeValues())
}

// setEnvKey задаёт ключ и адрес в .env, .env.example и чтение ключа в коде.
func (c *Client) setEnvKey(key, url string) error {
	env, err := c.service.envNode(c.EnvKey())
	if err != nil {
		return err
	}
	if err := c.service.checkEnvKeyFree("env_key", key, c); err != nil {
		return err
	}
	if err := c.service.putEnv(env, key, url); err != nil {
		return err
	}

	return c.node.SetValues(map[string]string{clientEnv: key})
}

// checkName — клиента можно назвать name: имя допустимо и не занято другим клиентом сервиса.
func (c *Client) checkName(name string) error {
	if errs := CheckClientName(name); len(errs) > 0 {
		return errs
	}

	return c.service.checkClientNameFree(name, c)
}

// Rename меняет имя клиента: папка, пакет и поля clients — вместе, при Flush. Ключ .env — в Update.
func (c *Client) Rename(name string) error {
	if name == c.Name() {
		return nil
	}
	if err := c.checkName(name); err != nil {
		return err
	}

	return c.node.SetValues(map[string]string{clientName: name})
}

// FollowSourceName — клиент следует за новым именем source своего источника; его имя и ключ .env — name и
// key. Адрес в файлах прежний.
func (c *Client) FollowSourceName(source, name, key string) error {
	v, err := c.Values()
	var errs FieldErrors // неразобранные таймаут и повторы остаются в коде как есть
	if err != nil && !errors.As(err, &errs) {
		return err
	}
	if err := c.Rename(name); err != nil {
		return err
	}
	if key != c.EnvKey() {
		if err := c.setEnvKey(key, v.Url); err != nil {
			return err
		}
	}

	return c.node.SetValues(map[string]string{clientSource: source})
}

// CheckSettings — ошибки новых значений записанного клиента.
func (c *Client) CheckSettings(s ClientSettings) error {
	env, err := c.service.envNode(c.EnvKey())
	if err != nil {
		return err
	}
	if errs := s.validate(s.Url != urlOf(env)); len(errs) > 0 {
		return errs
	}

	return nil
}

// Delete удаляет клиента вместе с папкой и строками .env.
func (c *Client) Delete() error {
	env, err := c.service.envNode(c.EnvKey())
	if err != nil {
		return err
	}
	if err := c.node.Delete(); err != nil {
		return err
	}
	c.service.clients = slices.Delete(c.service.clients, c)

	// ключ, вписанный руками и другому клиенту, остаётся
	if env == nil || c.service.checkEnvKeyFree("env_key", c.EnvKey(), nil) != nil {
		return nil
	}

	return env.Delete()
}

// HasClients — у сервиса есть раздел клиентов: файл client/di.go, а не только место в шаблоне (№18).
func (s *Service) HasClients() bool { return s.hasClients }

// CheckClients — в сервисе можно создать клиента.
func (s *Service) CheckClients() error {
	if s.hasClients {
		return nil
	}

	return badRequest("service '%s' has no clients section: file '%s' is missing", s.Name(), s.root.namespaceFile(clientNamespace))
}

// Clients — клиенты сервиса; пусто, если раздела нет.
func (s *Service) Clients() ([]*Client, error) {
	if !s.hasClients {
		return []*Client{}, nil
	}

	if s.clients == nil {
		nodes, err := s.node.Children(clientNamespace)
		if err != nil {
			return nil, err
		}
		s.clients = make([]*Client, 0, len(nodes))
		for _, node := range nodes {
			s.clients = append(s.clients, newClient(node, s))
		}
	}

	return s.clients, nil
}

// NewClient создаёт клиента без методов и Dto. Пустой EnvKey — ключ по имени клиента.
func NewClient(s *Service, id uuid.UUID, v ClientValues) (*Client, error) {
	if err := s.CheckClients(); err != nil {
		return nil, err
	}
	v, err := s.checkNewClient(v)
	if err != nil {
		return nil, err
	}
	env, err := s.envNode(v.EnvKey)
	if err != nil {
		return nil, err
	}
	if err := s.putEnv(env, v.EnvKey, v.Url); err != nil {
		return nil, err
	}

	values := v.nodeValues()
	values[clientName], values[clientSource] = v.Name, v.Source
	node, err := s.node.CreateChild(clientNamespace, id, values)
	if err != nil {
		return nil, err
	}

	client := newClient(node, s)
	s.clients = append(s.clients, client)

	return client, nil
}

// checkNewClient проверяет значения нового клиента и выводит ключ .env.
func (s *Service) checkNewClient(v ClientValues) (ClientValues, error) {
	// ключ выведен из имени — его ошибка относится к имени
	keyField := "env_key"
	if v.EnvKey == "" {
		keyField, v.EnvKey = "name", EnvKeyOf(v.Name)
	}
	if errs := v.Validate(); len(errs) > 0 {
		return v, errs
	}
	if err := s.checkClientNameFree(v.Name, nil); err != nil {
		return v, err
	}

	return v, s.checkEnvKeyFree(keyField, v.EnvKey, nil)
}

func newClient(node *maker.Node, s *Service) *Client {
	c := &Client{node: node, service: s, files: map[Section]*DtoFile{}}
	c.dtoSpace = dtoSpace{c.DtoFiles, c.Endpoints, CheckClientDtoNameFree}
	for _, section := range Sections {
		c.files[section] = &DtoFile{id: uuid.New(), node: node, service: s, client: c, space: &c.dtoSpace, section: section}
	}

	return c
}

// checkClientNameFree — имя не занято другим клиентом, кроме self: сравниваются имена полей в client/di.go.
func (s *Service) checkClientNameFree(name string, self *Client) error {
	clients, err := s.Clients()
	if err != nil {
		return err
	}
	for _, c := range clients {
		if c != self && strcase.ToPascal(c.Name()) == strcase.ToPascal(name) {
			return NameTaken("name", "client '%s' already exists", name)
		}
	}

	return s.CheckClientFolder(name)
}

// CheckClientFolder — папки клиента name нет на диске: она могла появиться после чтения исходников.
func (s *Service) CheckClientFolder(name string) error {
	return checkNoFolder(s.Dir(), filepath.Join(filepath.Dir(s.root.namespaceFile(clientNamespace)), name))
}

// checkNoFolder — в папке dir нет папки или файла name; иначе — ошибка поля name.
func checkNoFolder(dir, name string) error {
	_, err := os.Lstat(filepath.Join(dir, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	return NameTaken("name", "folder '%s' already exists", name)
}

// checkEnvKeyFree — ключ .env не занят другим клиентом; ошибка — у поля field.
func (s *Service) checkEnvKeyFree(field, key string, self *Client) error {
	clients, err := s.Clients()
	if err != nil {
		return err
	}
	for _, c := range clients {
		if c != self && c.EnvKey() == key {
			return FieldErr(field, "key '%s_URL' is used by client '%s'", key, c.Name())
		}
	}

	return nil
}

// CheckNewEnvKey — ключ .env нового клиента name не занят ни клиентом, ни посторонней строкой.
func (s *Service) CheckNewEnvKey(name string) error {
	key := EnvKeyOf(name)
	if err := s.checkEnvKeyFree("name", key, nil); err != nil {
		return err
	}
	env, err := s.envNode(key)
	if err != nil || env == nil {
		return err
	}

	return FieldErr("name", "key '%s_URL' is already used in .env or .env.example", key)
}

// envNode — строка <key>_URL файлов .env и .env.example; nil — её нет ни в одном.
func (s *Service) envNode(key string) (*maker.Node, error) {
	nodes, err := s.node.Children(envNamespace)
	if err != nil {
		return nil, err
	}
	for _, node := range nodes {
		if node.ValueString(envName) == key {
			return node, nil
		}
	}

	return nil, nil
}

// urlOf — действующий адрес: из .env, без файла, строки или значения — из .env.example (№9).
func urlOf(env *maker.Node) string {
	if env == nil {
		return ""
	}
	if url := env.ValueString(envUrl); url != "" {
		return url
	}

	return env.ValueString(envUrlExample)
}

// putEnv приводит строку env (nil — её ещё нет) к ключу key и адресу url в каждом существующем
// файле. Прежний адрес остаётся в каждом файле своим. Файлов нет — ошибка, если адрес новый.
func (s *Service) putEnv(env *maker.Node, key, url string) error {
	hasFiles, err := s.hasEnvFiles()
	if err != nil {
		return err
	}
	if !hasFiles {
		if url == urlOf(env) {
			return nil
		}
		return FieldErr("url", "service '%s' has neither .env nor .env.example", s.Name())
	}

	env, err = s.claimEnvKey(env, key)
	if err != nil {
		return err
	}
	if env == nil {
		_, err := s.node.CreateChildInExistingFiles(envNamespace, uuid.New(), map[string]string{envName: key, envUrl: url, envUrlExample: url})
		return err
	}

	values := envUrls(env, url)
	values[envName] = key
	if err := env.SetValues(values); err != nil {
		return err
	}

	return env.AddMissingEntries()
}

// claimEnvKey — строка, которая получит ключ key: уже лежащая в файлах с этим ключом (прежняя строка
// env тогда удаляется), иначе env.
func (s *Service) claimEnvKey(env *maker.Node, key string) (*maker.Node, error) {
	taken, err := s.envNode(key)
	if err != nil {
		return nil, err
	}
	if taken == nil || taken == env {
		return env, nil
	}
	if env != nil {
		if err := env.Delete(); err != nil {
			return nil, err
		}
	}

	return taken, nil
}

// envUrls — адреса, которые нужно записать строке env: новый — во все файлы, прежний — только туда,
// где строки нет (значение строки прочитано, даже если оно пустое).
func envUrls(env *maker.Node, url string) map[string]string {
	isNew := url != urlOf(env)
	values := map[string]string{}
	for _, name := range []string{envUrl, envUrlExample} {
		if _, ok := env.Values()[name]; !ok || isNew {
			values[name] = url
		}
	}

	return values
}

// hasEnvFiles — в папке сервиса есть .env или .env.example; у незаписанного сервиса они появятся с ним.
func (s *Service) hasEnvFiles() (bool, error) {
	if _, err := os.Stat(s.Dir()); errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	for _, name := range envFiles {
		_, err := os.Stat(filepath.Join(s.Dir(), name))
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
	}

	return false, nil
}
