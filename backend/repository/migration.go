package repository

import (
	"context"
	"maps"
	"time"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
	"github.com/vologzhan/maker-gui/util/sql"
)

// migration — текущая (незафиксированная) миграция сервиса (FAQ 14, 17–19):
// схема до первой правки и записанные файлы (nil — разница пуста).
type migration struct {
	name string
	base sql.Schema
	file *models.Migration
}

// Migration — текущая миграция сервиса; nil — её нет.
func (r *Repositories) Migration(serviceId uuid.UUID) *models.Migration {
	if m, ok := r.migrations[serviceId]; ok {
		return m.file
	}

	return nil
}

// MigrateUp применяет миграции сервиса (`make migrate-up`) при запущенном docker: не был
// запущен — поднимается на время миграции и останавливается после. При успехе текущая миграция
// забывается — зафиксирована (FAQ 23, 27). При ошибке миграция остаётся.
func (r *Repositories) MigrateUp(ctx context.Context, s *models.Service) error {
	if err := models.WithCompose(ctx, s.Dir(), func() error { return s.MigrateUp(ctx) }); err != nil {
		return err
	}

	delete(r.migrations, s.Id())

	return nil
}

// ChangeTables выполняет правку таблиц или колонок сервиса и перезаписывает
// текущую миграцию: up/down — разница схемы до первой правки и после этой.
// Пустая разница удаляет файлы миграции (FAQ 18). Изменения пишутся одним Flush.
// После правки FK-колонки сервиса следуют за своими целями (FAQ 6), связи bun в моделях
// выводятся заново с сохранением ручных имён (FAQ 31, 39).
func (r *Repositories) ChangeTables(s *models.Service, edit func() error) error {
	return r.changeTables(s, nil, edit, nil)
}

// changeTables — ChangeTables, за которой следуют сервисы others с колонками EK на s: у изменившихся — своя
// текущая миграция, запись у всех одна (FAQ 10, 36). rename (если задан) меняет ручные имена связей s до
// синхронизации файлов.
func (r *Repositories) changeTables(s *models.Service, others []*models.Service, edit func() error, rename func(models.RelationNames) error) error {
	own, err := r.newTableEdit(s)
	if err != nil {
		return err
	}
	targets, err := s.EkTargets()
	if err != nil {
		return err
	}
	followers := make([]*tableEdit, len(others))
	for i, other := range others {
		if followers[i], err = r.newTableEdit(other); err != nil {
			return err
		}
	}

	if err := edit(); err != nil {
		return err
	}
	if err := own.sync(r, rename); err != nil {
		return err
	}
	changed := []*models.Service{s}
	for _, t := range followers {
		ok, err := t.follow(r, s, targets)
		if err != nil {
			return midWrite(err)
		}
		if ok {
			changed = append(changed, t.service)
		}
	}

	return flushServices(changed...)
}

// tableEdit — сервис, снятый до правки таблиц: колонки, цели FK, ручные имена связей и текущая миграция
// (nil — в шаблоне её нет).
type tableEdit struct {
	service   *models.Service
	columns   map[uuid.UUID]models.AttributeValues
	fks       models.FkTargets
	names     models.RelationNames
	migration *migration
}

func (r *Repositories) newTableEdit(s *models.Service) (*tableEdit, error) {
	t := &tableEdit{service: s}
	var err error
	if t.columns, err = columnsOf(s); err != nil {
		return nil, err
	}
	if t.fks, err = s.FkTargets(); err != nil {
		return nil, err
	}
	if t.names, err = s.ManualRelationNames(); err != nil {
		return nil, err
	}
	if s.HasMigrations() {
		t.migration, err = r.currentMigration(s)
	}

	return t, err
}

// follow приводит сервис к изменённым таблицам сервиса target, снятым до правки в before; false — его
// колонки не изменились.
func (t *tableEdit) follow(r *Repositories, target *models.Service, before models.EkTargets) (bool, error) {
	if err := t.service.FollowEks(target, before); err != nil {
		return false, err
	}
	columns, err := columnsOf(t.service)
	if err != nil || maps.Equal(t.columns, columns) {
		return false, err
	}

	return true, t.sync(r, nil)
}

// sync приводит ссылки FK, связи и текущую миграцию сервиса к изменённым таблицам; на диск — при Flush.
func (t *tableEdit) sync(r *Repositories, rename func(models.RelationNames) error) error {
	if err := t.service.SyncFks(t.fks); err != nil {
		return err
	}
	if rename != nil {
		if err := rename(t.names); err != nil {
			return err
		}
	}
	if err := t.service.SyncRelations(t.names); err != nil || t.migration == nil {
		return err
	}
	cur, err := t.service.Schema()
	if err != nil {
		return err
	}
	if err := t.migration.write(t.service, cur); err != nil {
		return err
	}
	if t.migration.file == nil {
		delete(r.migrations, t.service.Id())
	} else {
		r.migrations[t.service.Id()] = t.migration
	}

	return nil
}

// columnsOf — записанные колонки сервиса по id.
func columnsOf(s *models.Service) (map[uuid.UUID]models.AttributeValues, error) {
	entities, err := s.Entities()
	if err != nil {
		return nil, err
	}
	out := map[uuid.UUID]models.AttributeValues{}
	for _, e := range entities {
		attrs, err := e.Attributes()
		if err != nil {
			return nil, err
		}
		for _, a := range attrs {
			out[a.Id()] = a.Values()
		}
	}

	return out, nil
}

// currentMigration — текущая миграция сервиса или новая: снимок схемы и имя
// по времени первой правки.
func (r *Repositories) currentMigration(s *models.Service) (*migration, error) {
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
