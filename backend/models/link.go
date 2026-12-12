package models

import (
	"maps"
	"slices"

	"github.com/google/uuid"
)

// Связующая пара связки (FAQ 7, 9, 17, 19): две колонки связки. Выводится из кода связей и из
// схемы, без меток. Колонки пары — в порядке колонок файла таблицы.

// linkPair — связующая пара связки t по записанным связям files (таблица → её связи):
// колонки с ,pk (PK выключен), иначе m2m-связь в любой цели, иначе — если пару не разорвали
// (pairBroken) — правило №9.
func linkPair(t RelTable, files map[string][]fileRelation) ([2]uuid.UUID, bool) {
	if pair, ok := pkPair(t); ok {
		return pair, true
	}
	if pair, ok := m2mPair(t, files); ok {
		return pair, true
	}
	if pairBroken(t, files) {
		return [2]uuid.UUID{}, false
	}

	return defaultLinkPair(t)
}

// pairBroken — связи связки записаны, m2m-связи нет, а FK-колонок с таблицами две (Р7): пару
// разорвали, вторая FK может быть посторонней — пара не угадывается.
func pairBroken(t RelTable, files map[string][]fileRelation) bool {
	written := slices.ContainsFunc(files[t.Name], func(r fileRelation) bool { return r.tag == "rel:"+RelBelongsTo })
	if !written {
		return false
	}
	_, two := defaultLinkPair(t)

	return two
}

// defaultLinkPair — правило №9: ровно две FK-колонки с таблицей — они, иначе пары нет.
func defaultLinkPair(t RelTable) ([2]uuid.UUID, bool) {
	var ids []uuid.UUID
	for _, c := range t.Columns {
		if c.FkTable != "" {
			ids = append(ids, c.Id)
		}
	}

	return filePairOf(t, ids...)
}

// pkPair — колонки с ,pk: при выключенном PK их ровно две (DisablePk), с таблицей или без (№6).
func pkPair(t RelTable) ([2]uuid.UUID, bool) {
	var ids []uuid.UUID
	for _, c := range t.Columns {
		if c.Pk {
			ids = append(ids, c.Id)
		}
	}

	return filePairOf(t, ids...)
}

// m2mPair — пара по m2m-связи с тегом m2m:<связка t> в любой таблице: её join — имена belongs-to
// связки, их FK-колонки и есть пара. Таблицы идут по имени, чтобы выбор был стабилен.
func m2mPair(t RelTable, files map[string][]fileRelation) ([2]uuid.UUID, bool) {
	tag := "m2m:" + t.Name
	for _, table := range slices.Sorted(maps.Keys(files)) {
		for _, r := range files[table] {
			if r.tag != tag {
				continue
			}
			a, okA := joinColumn(t, files, r.joinFrom)
			b, okB := joinColumn(t, files, r.joinTo)
			if !okA || !okB {
				continue
			}
			if pair, ok := filePairOf(t, a, b); ok {
				return pair, true
			}
		}
	}

	return [2]uuid.UUID{}, false
}

// joinColumn — FK-колонка связки t, на которую указывает belongs-to с именем name в её записях.
func joinColumn(t RelTable, files map[string][]fileRelation, name string) (uuid.UUID, bool) {
	for _, r := range files[t.Name] {
		if r.tag != "rel:"+RelBelongsTo || r.name != name {
			continue
		}
		for _, c := range t.Columns {
			if c.Name == r.joinFrom && c.FkTable != "" {
				return c.Id, true
			}
		}
	}

	return uuid.Nil, false
}

// filePairOf — колонки с ids в порядке колонок таблицы t; ровно две — пара, иначе пары нет.
func filePairOf(t RelTable, ids ...uuid.UUID) ([2]uuid.UUID, bool) {
	var out []uuid.UUID
	for _, c := range t.Columns {
		if slices.Contains(ids, c.Id) {
			out = append(out, c.Id)
		}
	}
	if len(out) != 2 {
		return [2]uuid.UUID{}, false
	}

	return [2]uuid.UUID{out[0], out[1]}, true
}
