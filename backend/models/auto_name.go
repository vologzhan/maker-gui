package models

import (
	"strconv"
)

// Автоимена (№3, №4, №14): имя FK-колонки <таблица>_<pk>[_N], у связующей ещё <таблица>_id[_N];
// имя связки — имена двух её целей в любом порядке, с номером или без.

// FkName — имя новой FK-колонки на таблицу table с PK pk: <таблица>_<pk>, занятое — следующий
// свободный номер (FreeName). Имена сравниваются в Go-написании: в taken и имена колонок, и имена
// связей bun (TakenColumnNames).
func FkName(table, pk string, taken []Named) string {
	return FreeName(table+"_"+pk, taken, goName)
}

// TakenColumnNames — имена, занятые для новой колонки таблицы: её колонки и ручные имена связей
// bun (checkRelationNameFree). Черновики колонок добавляет репозиторий.
func (e *Entity) TakenColumnNames() ([]Named, error) {
	attrs, err := e.Attributes()
	if err != nil {
		return nil, err
	}
	taken := make([]Named, 0, len(attrs))
	for _, a := range attrs {
		taken = append(taken, Named{Id: a.Id(), Name: a.NameDb()})
	}
	if !e.hasRelations() {
		return taken, nil
	}
	rels, manual, err := e.service.manualRelations()
	if err != nil {
		return nil, err
	}
	for _, r := range rels {
		if r.Table == e.NameDb() && manual[r.Key] != "" {
			taken = append(taken, Named{Name: r.Name})
		}
	}

	return taken, nil
}

// AutoFkName — имя name FK-колонки на таблицу table с PK pk собрано автоматически; у связующей
// колонки (link) автоматическое и <таблица>_id[_N].
func AutoFkName(name, table, pk string, link bool) bool {
	return numbered(name, table+"_"+pk) || link && numbered(name, table+"_id")
}

// AutoLinkTableName — имя name связки собрано из имён её целей targets, в любом порядке.
func AutoLinkTableName(name string, targets [LinkSlots]string) bool {
	_, ok := linkTableParts(name, targets)

	return ok
}

// RenamedLinkTableName — новое имя связки с автоименем name, когда её цель from переименована
// в to: заменяются все части с целью from, порядок и номер сохраняются (Р2). false — имя ручное.
func RenamedLinkTableName(name string, targets [LinkSlots]string, from, to string) (string, bool) {
	stem, suffix, ok := renamedLinkTable(name, targets, from, to)

	return stem + suffix, ok
}

// renamedLinkTable — RenamedLinkTableName по частям: новое имя без номера и номер (_N или пусто).
func renamedLinkTable(name string, targets [LinkSlots]string, from, to string) (stem, suffix string, ok bool) {
	parts, ok := linkTableParts(name, targets)
	if !ok {
		return "", "", false
	}
	for i, part := range parts {
		if part == from {
			parts[i] = to
		}
	}

	return parts[0] + "_" + parts[1], name[len(targets[0])+1+len(targets[1]):], true
}

// linkTableParts — цели связки в порядке частей её имени name; false — имя не из целей.
func linkTableParts(name string, targets [LinkSlots]string) ([LinkSlots]string, bool) {
	for _, parts := range [][LinkSlots]string{targets, {targets[1], targets[0]}} {
		if numbered(name, parts[0]+"_"+parts[1]) {
			return parts, true
		}
	}

	return [LinkSlots]string{}, false
}

// numbered — name равно base или base_N, где N от 2 (номера FreeName).
func numbered(name, base string) bool {
	if name == base {
		return true
	}
	if len(name) <= len(base)+1 || name[:len(base)+1] != base+"_" {
		return false
	}
	suffix := name[len(base)+1:]
	n, err := strconv.Atoi(suffix)

	return err == nil && n >= 2 && strconv.Itoa(n) == suffix
}
