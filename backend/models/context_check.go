package models

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// Named — соседний узел для проверки имени: id и занятые им имена (имя на диске и имя черновика).
type Named struct {
	Id   uuid.UUID
	Name string
}

// TakenName — ошибка поля field, если непустое имя name занято соседом, кроме self; имена
// сравниваются после norm (snake или kebab, как имена в коде и файлах); format — текст с именем.
func TakenName(field, name string, self uuid.UUID, siblings []Named, norm func(string) string, format string) FieldErrors {
	if name == "" {
		return nil
	}
	for _, s := range siblings {
		if s.Id != self && s.Name != "" && norm(s.Name) == norm(name) {
			return bad(field, format, name)
		}
	}
	return nil
}

// RefErrors — ошибка ссылки value на узел вида kind (FAQ 15): по имени записанного узла
// (written) или по id незаписанного черновика (drafts: id → имя). Ссылка на черновик — ошибка
// «not saved» (у безымянного — его uuid), ни то ни другое — «not found»; пустая ссылка — без ошибки.
func RefErrors(field, value, kind string, written []string, drafts map[uuid.UUID]string) FieldErrors {
	if value == "" || slices.Contains(written, value) {
		return nil
	}
	if id, err := uuid.Parse(value); err == nil {
		if name, ok := drafts[id]; ok {
			if name == "" {
				name = value
			}
			return FieldErrors{{Name: field, Message: fmt.Sprintf("%s '%s' is not saved", kind, name), unsaved: true}}
		}
	}
	return bad(field, "%s '%s' not found", kind, value)
}

// DtoRefErrors — ошибка ссылки id на Dto раздела section: незаписанный черновик (drafts: id → имя) —
// «not saved», ни записанного (written), ни черновика — «not found»; uuid.Nil — без ошибки.
func DtoRefErrors(field string, section Section, id uuid.UUID, written []uuid.UUID, drafts map[uuid.UUID]string) FieldErrors {
	if id == uuid.Nil || slices.Contains(written, id) {
		return nil
	}
	name, ok := drafts[id]
	switch {
	case !ok:
		return bad(field, "Dto is not found in %s", section)
	case name == "":
		return FieldErrors{{Name: field, Message: "Dto is not saved", unsaved: true}}
	}

	return FieldErrors{{Name: field, Message: fmt.Sprintf("Dto '%s' is not saved", name), unsaved: true}}
}

// IsDraftRef — значение ссылки — id черновика, а не имя.
func IsDraftRef(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}

// FreeName — base, если его нет среди taken (сравнение после norm), иначе base_2, base_3…
func FreeName(base string, taken []Named, norm func(string) string) string {
	for n := 1; ; n++ {
		name := base
		if n > 1 {
			name = base + "_" + strconv.Itoa(n)
		}
		if !slices.ContainsFunc(taken, func(t Named) bool { return norm(t.Name) == norm(name) }) {
			return name
		}
	}
}
