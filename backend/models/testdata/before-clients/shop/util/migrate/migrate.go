// Package migrate — SQL-миграции сервиса из MIGRATIONS_DIR: файлы

// <YYYYMMDDhhmmss>.up.sql и .down.sql, каждая миграция в транзакции.
package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/uptrace/bun"
	bunmigrate "github.com/uptrace/bun/migrate"
)

// File — миграция: имя (время UTC) и SQL; нет файла down — пустой down.
type File struct {
	Name string
	Up   string
	Down string
}

var fileName = regexp.MustCompile(`^(\d{14})\.(up|down)\.sql$`)

// Load читает миграции из dir по возрастанию имени. Файл .sql с именем не по
// формату — ошибка: молча пропущенная миграция хуже явной ошибки.
func Load(dir string) ([]File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	byName := map[string]*File{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		m := fileName.FindStringSubmatch(e.Name())
		if m == nil {
			return nil, fmt.Errorf("migrate: %s: name must be <YYYYMMDDhhmmss>.up.sql or .down.sql", e.Name())
		}
		text, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}

		f, ok := byName[m[1]]
		if !ok {
			f = &File{Name: m[1]}
			byName[m[1]] = f
		}
		if m[2] == "up" {
			f.Up = string(text)
		} else {
			f.Down = string(text)
		}
	}

	files := make([]File, 0, len(byName))
	for _, f := range byName {
		files = append(files, *f)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })

	return files, nil
}

// Run выполняет команду миграций: up — все неприменённые, down — одну последнюю.
func Run(ctx context.Context, db *bun.DB, dir string, args []string) error {
	if len(args) != 1 || (args[0] != "up" && args[0] != "down") {
		return fmt.Errorf("usage: migrate up|down")
	}

	files, err := Load(dir)
	if err != nil {
		return err
	}

	migrations := bunmigrate.NewMigrations()
	for _, f := range files {
		migrations.Add(bunmigrate.Migration{Name: f.Name, Up: execInTx(db, f.Up), Down: execInTx(db, f.Down)})
	}
	// применённой миграция отмечается только после успешного выполнения
	migrator := bunmigrate.NewMigrator(db, migrations, bunmigrate.WithMarkAppliedOnSuccess(true))
	if err := migrator.Init(ctx); err != nil {
		return err
	}

	if args[0] == "up" {
		return up(ctx, migrator, files)
	}

	return down(ctx, migrator, db, files)
}

func up(ctx context.Context, migrator *bunmigrate.Migrator, files []File) error {
	if len(files) == 0 {
		return nil
	}

	group, err := migrator.Migrate(ctx)
	applied := group.Migrations
	if err != nil && len(applied) > 0 {
		// последняя в группе — упавшая, она не применена
		applied = applied[:len(applied)-1]
	}
	for _, m := range applied {
		fmt.Println("migrate up:", m.Name)
	}

	return err
}

// down откатывает ровно одну последнюю применённую миграцию (не группу bun).
func down(ctx context.Context, migrator *bunmigrate.Migrator, db *bun.DB, files []File) error {
	applied, err := migrator.AppliedMigrations(ctx)
	if err != nil || len(applied) == 0 {
		return err
	}

	last := applied[0]
	for _, m := range applied {
		if m.Name > last.Name {
			last = m
		}
	}

	i := sort.Search(len(files), func(i int) bool { return files[i].Name >= last.Name })
	if i == len(files) || files[i].Name != last.Name {
		return fmt.Errorf("migrate: %s is applied, but its files are missing", last.Name)
	}

	if err := execInTx(db, files[i].Down)(ctx, migrator, &last); err != nil {
		return fmt.Errorf("%s: down: %w", last.Name, err)
	}
	fmt.Println("migrate down:", last.Name)

	return migrator.MarkUnapplied(ctx, &last)
}

// execInTx — функция миграции bun: SQL в транзакции, пустой SQL ничего не делает.
func execInTx(db *bun.DB, query string) func(context.Context, *bunmigrate.Migrator, *bunmigrate.Migration) error {
	return func(ctx context.Context, _ *bunmigrate.Migrator, _ *bunmigrate.Migration) error {
		if strings.TrimSpace(query) == "" {
			return nil
		}

		return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			_, err := tx.ExecContext(ctx, query)
			return err
		})
	}
}
