package models

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/vologzhan/maker"
	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker-gui/backend/util/sql"
	"github.com/vologzhan/maker-gui/backend/util/typeconv"
)

const (
	migrationNamespace = "sql"
	migrationName      = "name"
	migrationUp        = "up"
	migrationDown      = "down"
	// migrationsDir — папка миграций в папке сервиса (шаблон go)
	migrationsDir = "migrations"
	// migrationTime — формат имени файла миграции: время UTC (FAQ 16)
	migrationTime = "20060102150405"
	// migrateTimeout — предел `make migrate-up` (Контракт: 2 минуты)
	migrateTimeout = 2 * time.Minute
)

// Migration — файлы <name>.up.sql и <name>.down.sql сервиса.
type Migration struct {
	node *maker.Node
}

func (m *Migration) Name() string { return m.node.ValueString(migrationName) }
func (m *Migration) Up() string   { return m.node.ValueString(migrationUp) }
func (m *Migration) Down() string { return m.node.ValueString(migrationDown) }

// Set перезаписывает up и down; на диск — при Flush сервиса.
func (m *Migration) Set(up, down string) error {
	return m.node.SetValues(map[string]string{migrationUp: up, migrationDown: down})
}

// Delete удаляет файлы миграции при Flush сервиса.
func (m *Migration) Delete() error { return m.node.Delete() }

// HasMigrations — в шаблоне сервиса есть файлы миграций.
func (s *Service) HasMigrations() bool { return s.node.HasNamespace(migrationNamespace) }

// NewMigration создаёт файлы миграции; на диск — при Flush сервиса.
func (s *Service) NewMigration(name, up, down string) (*Migration, error) {
	node, err := s.node.CreateChild(migrationNamespace, uuid.New(), map[string]string{
		migrationName: name,
		migrationUp:   up,
		migrationDown: down,
	})
	if err != nil {
		return nil, err
	}

	return &Migration{node}, nil
}

// Dir — папка сервиса на диске (имя в kebab-case).
func (s *Service) Dir() string {
	return filepath.Join(s.root.set.SrcDir, strcase.ToKebab(s.Name()))
}

// MigrateUp запускает `make migrate-up` в папке сервиса (FAQ 23–24). Ошибка — 422 с выводом команды.
func (s *Service) MigrateUp(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, migrateTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "make", "migrate-up")
	cmd.Dir = s.Dir()
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return unprocessable("%s", msg)
	}

	return nil
}

// MigrationFiles — имена файлов в папке миграций сервиса на диске; нет папки — пусто.
func (s *Service) MigrationFiles() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(s.Dir(), migrationsDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	names := make([]string, len(entries))
	for i, e := range entries {
		names[i] = e.Name()
	}

	return names, nil
}

// MigrationName — имя новой миграции: время now в UTC, но не раньше последней
// миграции из files + 1 с (имя не совпадает с записанным, порядок не нарушается
// при сдвиге часов). Файлы с именем не по формату не учитываются.
func MigrationName(now time.Time, files []string) string {
	name := now.UTC().Truncate(time.Second)
	for _, f := range files {
		ts, _, ok := strings.Cut(f, ".")
		last, err := time.Parse(migrationTime, ts)
		if !ok || err != nil {
			continue
		}
		if !last.Before(name) {
			name = last.Add(time.Second)
		}
	}

	return name.Format(migrationTime)
}

// Schema — схема БД сервиса по записанным моделям (черновики не входят).
func (s *Service) Schema() (sql.Schema, error) {
	entities, err := s.Entities()
	if err != nil {
		return sql.Schema{}, err
	}

	schema := sql.Schema{Tables: make([]sql.Table, 0, len(entities))}
	for _, e := range entities {
		attrs, err := e.Attributes()
		if err != nil {
			return sql.Schema{}, err
		}

		table := sql.Table{Id: e.Id(), Name: e.NameDb(), Columns: make([]sql.Column, 0, len(attrs))}
		for _, a := range attrs {
			table.Columns = append(table.Columns, a.column())
		}
		schema.Tables = append(schema.Tables, table)
	}

	return schema, nil
}

// column — колонка в схеме БД; неизвестный тип из файла остаётся как написан.
func (a *Attribute) column() sql.Column {
	typ := a.node.ValueString(attrTypeDb)
	if ct, err := typeconv.ParseColumnType(typ); err == nil {
		typ = ct.Db(a.pkRow())
	}

	return sql.Column{
		Id:       a.Id(),
		Name:     a.NameDb(),
		Type:     typ,
		Default:  a.Default(),
		FkTable:  a.FkTable(),
		FkColumn: a.FkColumn(),
		Nullable: a.Nullable(),
		Pk:       a.PrimaryKey(),
		Unique:   a.Unique(),
	}
}
