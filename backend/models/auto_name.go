package models

import (
	"strconv"
	"strings"
)

// Автоимена (№3, №4, №14): имя новой FK-колонки <таблица>_<pk>[_N], у связующей ещё <таблица>_id[_N];
// при переименовании каждая часть имени следует за своим источником (RenamedFkName);
// имя связки — имена двух её целей в любом порядке, с номером или без.

// FkName — имя новой FK-колонки на таблицу table с PK pk: <таблица>_<pk>, занятое — следующий
// свободный номер (FreeName). Имена сравниваются в Go-написании: в taken и имена колонок, и имена
// связей bun (TakenColumnNames). Длиннее maxDbName — имя таблицы в нём обрезается.
func FkName(table, pk string, taken []Named) string {
	for {
		name := FreeName(table+"_"+pk, taken, goName)
		over := len(name) - maxDbName
		if over <= 0 || over >= len(table) {
			return name
		}
		table = strings.TrimRight(table[:len(table)-over], "_")
	}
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

// FkParts — имена, за которыми следует имя FK-колонки: таблица-цель и её PK.
type FkParts struct{ Table, Pk string }

// RenamedFkName — имя name FK-колонки после смены имён цели from на to: имя без номера и прежний
// номер после PK (_N или пусто). Части независимы: окончание _<pk> следует за PK (inviter_id → inviter_uuid), имя таблицы
// в начале или конце остатка — за таблицей (user_fk → people_fk). false — меняющейся части в имени нет.
func RenamedFkName(name string, from, to FkParts, link bool) (base, suffix string, ok bool) {
	stem, pk, suffix := cutPk(name, from, link)
	newStem := renamedTablePart(stem, from.Table, to.Table)
	newPk := pk
	if pk != "" && from.Pk != to.Pk {
		newPk = to.Pk
	}
	if newStem == stem && newPk == pk {
		return "", "", false
	}
	if newPk == "" {
		return newStem, "", true
	}

	return newStem + "_" + newPk, suffix, true
}

// cutPk — имя FK-колонки без окончания _<pk>[_N], сам PK и номер (_N или пусто); у связующей колонки (link)
// окончанием считается и id в <таблица>_id[_N]. Окончания нет — имя как есть.
func cutPk(name string, target FkParts, link bool) (stem, pk, suffix string) {
	names := []string{name}
	if i := strings.LastIndexByte(name, '_'); i > 0 && numbered(name, name[:i]) {
		names = append(names, name[:i])
	}
	for _, n := range names {
		if stem, ok := strings.CutSuffix(n, "_"+target.Pk); ok && stem != "" && target.Pk != "" {
			return stem, target.Pk, name[len(n):]
		}
		if link && target.Table != "" && n == target.Table+"_id" {
			return target.Table, "id", name[len(n):]
		}
	}

	return name, "", ""
}

// renamedTablePart — stem, где имя таблицы from целиком, в начале или в конце (по границе _)
// заменено на to; такой части нет — stem как есть.
func renamedTablePart(stem, from, to string) string {
	if from == "" {
		return stem
	}
	if stem == from {
		return to
	}
	if rest, ok := strings.CutPrefix(stem, from+"_"); ok {
		return to + "_" + rest
	}
	if rest, ok := strings.CutSuffix(stem, "_"+from); ok {
		return rest + "_" + to
	}

	return stem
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

// DtoParts — имена, из которых составлено автоимя Dto, выбранного у endpoint (№25).
type DtoParts struct{ Controller, Endpoint string }

// empty — у черновика нет имени: автоимя из одной части не отличить от ручного.
func (p DtoParts) empty() bool { return p.Controller == "" || p.Endpoint == "" }

func (p DtoParts) base() string { return SnakeName(p.Controller + "_" + p.Endpoint) }

// DtoAutoName — свободное имя Dto для endpoint: <контроллер>_<endpoint>, занятое — с номером от 2.
// taken — имена Dto раздела; имена их фабрик тоже заняты (CheckDtoNameFree).
func DtoAutoName(controller, endpoint string, taken []string) string {
	return freeDtoName(DtoParts{controller, endpoint}.base(), taken)
}

func freeDtoName(base string, taken []string) string {
	var names []Named
	for _, name := range taken {
		names = append(names, Named{Name: name}, Named{Name: factoryPrefix + name})
		if dto, ok := strings.CutPrefix(name, factoryPrefix); ok {
			names = append(names, Named{Name: dto})
		}
	}

	return SnakeName(FreeName(base, names, SnakeName))
}

// MethodDtoName — свободное имя Dto для метода ручного клиента: имя метода, занятое — с номером от 2.
func MethodDtoName(method string, taken []string) string {
	return freeMethodDtoName(SnakeName(method), taken)
}

func freeMethodDtoName(base string, taken []string) string {
	names := make([]Named, 0, len(taken))
	for _, name := range taken {
		names = append(names, Named{Name: name})
	}

	return SnakeName(FreeName(base, names, SnakeName))
}

// RenamedMethodDtoName — RenamedDtoName для метода ручного клиента: автоимя Dto — имя метода.
func RenamedMethodDtoName(name, from, to string, taken []string) (string, bool) {
	return renamedAuto(name, SnakeName(from), SnakeName(to), func(base string) string { return freeMethodDtoName(base, taken) })
}

// RenamedDtoName — имя Dto с автоименем name, когда контроллер или endpoint переименован: номер
// сохраняется, а если такое имя занято (taken — остальные Dto раздела) — берётся свободный. false —
// имя ручное или не меняется (№29).
func RenamedDtoName(name string, from, to DtoParts, taken []string) (string, bool) {
	if from.empty() || to.empty() {
		return "", false
	}

	return renamedAuto(name, from.base(), to.base(), func(base string) string { return freeDtoName(base, taken) })
}

// renamedAuto — имя, которое получит name с автоименем from, когда автоимя стало to; имена — в записи
// SnakeName, free — свободное имя по основе. false — имя ручное или не меняется.
func renamedAuto(name, from, to string, free func(string) string) (string, bool) {
	// номер без подчёркивания: user_create2 (SnakeName)
	number, ok := strings.CutPrefix(name, from)
	if !ok || number != "" && !numbered(from+"_"+number, from) || from == to {
		return "", false
	}
	if renamed := to + number; free(renamed) == renamed {
		return renamed, true
	}

	return free(to), true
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
