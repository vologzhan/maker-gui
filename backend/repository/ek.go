package repository

import (
	"errors"

	"github.com/google/uuid"
	"github.com/vologzhan/maker-gui/models"
)

// ekService — сервис набора цели EK для колонки таблицы parentId: записанный, не свой (FAQ 4).
// Набор — записанного сервиса или черновика (по имени набора в черновике).
func (r *Repositories) ekService(parentId uuid.UUID, name string) (*models.Service, error) {
	own := r.parentOf(parentId)
	root, err := r.setOfService(own)
	if err != nil {
		return nil, err
	}

	return models.EkTargetService(root, name, r.services[own])
}

// setOfService — набор сервиса serviceId: записанного или черновика.
func (r *Repositories) setOfService(serviceId uuid.UUID) (*models.Root, error) {
	if s, ok := r.services[serviceId]; ok {
		return s.Root(), nil
	}
	if d := r.serviceDrafts.find(serviceId); d != nil {
		return r.Root(d.Values.Template)
	}

	return nil, models.FieldErr("ek_service", "service of table not found")
}

// ekErrors — ошибки ссылки EK колонки таблицы parentId (FAQ 4, 39): таблица записана и её PK
// int или uuid; незаписанная таблица — «not saved», как у FK.
func (r *Repositories) ekErrors(parentId uuid.UUID, v models.AttributeValues) (models.FieldErrors, error) {
	target, err := r.ekService(parentId, v.Ek.Service)
	if err != nil {
		return fieldErrorsOf(err)
	}
	written, drafts, err := r.tableTargets(target.Id())
	if err != nil {
		return nil, err
	}
	if errs := models.RefErrors("ek_table", v.Ek.Table, "table", written, drafts); len(errs) > 0 {
		return errs, nil
	}
	table, err := target.EkTable(v.Ek.Table)
	if err != nil || table == nil {
		return nil, err
	}
	if _, _, err := table.PrimaryKeyTarget("ek_table"); err != nil {
		return fieldErrorsOf(err)
	}

	return nil, nil
}

// EkColumnName — имя EK-колонки id таблицы entityId на записанную таблицу table сервиса service по
// правилу FK (FAQ 4): PK берётся из цели.
func (r *Repositories) EkColumnName(entityId, id uuid.UUID, service, table string) (string, error) {
	target, err := r.ekService(entityId, service)
	if err != nil {
		return "", err
	}
	entity, err := target.EkTable(table)
	if err != nil {
		return "", err
	}
	if entity == nil {
		return "", models.FieldErr("ek_table", "table '%s' not found", table)
	}
	pk, _, err := entity.PrimaryKeyTarget("ek_table")
	if err != nil {
		return "", err
	}
	taken, err := r.takenColumnNames(entityId, id)
	if err != nil {
		return "", err
	}

	return models.FkName(table, pk, taken), nil
}

// fieldErrorsOf — ошибки полей как результат проверки; прочие ошибки возвращаются как есть.
func fieldErrorsOf(err error) (models.FieldErrors, error) {
	var fieldErrs models.FieldErrors
	if errors.As(err, &fieldErrs) {
		return fieldErrs, nil
	}

	return nil, err
}
