package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/backend/models"
	"github.com/vologzhan/maker-gui/backend/util/sql"
)

// migration — текущая (незафиксированная) миграция сервиса (FAQ 14, 17–19):
// схема до первой правки и записанные файлы (nil — разница пуста).
type migration struct {
	name string
	base sql.Schema
	file *models.Migration
}

// Migration — текущая миграция сервиса; nil — её нет.
func (r *Repository) Migration(serviceId uuid.UUID) *models.Migration {
	if m, ok := r.migrations[serviceId]; ok {
		return m.file
	}

	return nil
}

// MigrateUp применяет миграции сервиса (`make migrate-up`); при успехе текущая миграция
// забывается — зафиксирована (FAQ 23, 27). При ошибке миграция остаётся.
func (r *Repository) MigrateUp(ctx context.Context, s *models.Service) error {
	if err := s.MigrateUp(ctx); err != nil {
		return err
	}

	delete(r.migrations, s.Id())

	return nil
}

// ChangeTables выполняет правку таблиц или колонок сервиса и перезаписывает
// текущую миграцию: up/down — разница схемы до первой правки и после этой.
// Пустая разница удаляет файлы миграции (FAQ 18). Изменения пишутся одним Flush.
func (r *Repository) ChangeTables(s *models.Service, change func() error) error {
	if !s.HasMigrations() {
		if err := change(); err != nil {
			return err
		}
		return s.Flush()
	}

	m, err := r.currentMigration(s)
	if err != nil {
		return err
	}
	if err := change(); err != nil {
		return err
	}
	cur, err := s.Schema()
	if err != nil {
		return err
	}
	if err := m.write(s, cur); err != nil {
		return err
	}

	if m.file == nil {
		delete(r.migrations, s.Id())
	} else {
		r.migrations[s.Id()] = m
	}

	return s.Flush()
}

// currentMigration — текущая миграция сервиса или новая: снимок схемы и имя
// по времени первой правки.
func (r *Repository) currentMigration(s *models.Service) (*migration, error) {
	if m, ok := r.migrations[s.Id()]; ok {
		return m, nil
	}

	base, err := s.Schema()
	if err != nil {
		return nil, err
	}
	files, err := s.MigrationFiles()
	if err != nil {
		return nil, err
	}

	return &migration{name: models.MigrationName(time.Now(), files), base: base}, nil
}

// write создаёт, перезаписывает или удаляет файлы миграции по разнице с cur.
func (m *migration) write(s *models.Service, cur sql.Schema) error {
	up, down := sql.Diff(m.base, cur)
	switch {
	case up == "" && m.file == nil:
		return nil
	case up == "":
		err := m.file.Delete()
		m.file = nil
		return err
	case m.file == nil:
		file, err := s.NewMigration(m.name, up, down)
		m.file = file
		return err
	}

	return m.file.Set(up, down)
}
