package sql

import (
	"slices"

	"github.com/google/uuid"
)

// RecreatedRefs — сколько ссылок на ключ таблицы table пересоздаёт миграция от base к cur вместе
// с самим ключом (recreate, int ↔ uuid) и есть ли среди них NOT NULL (№15, №24). Ключ не
// пересоздаётся — 0. Новые колонки не считаются.
func RecreatedRefs(base, cur Schema, table uuid.UUID) (n int, notNull bool) {
	i := slices.IndexFunc(cur.Tables, func(t Table) bool { return t.Id == table })
	if i < 0 {
		return 0, false
	}
	pairs := pairTables(base, cur)
	key := recreatedKey(pairs[i])
	if key == nil {
		return 0, false
	}
	for _, p := range pairs {
		for _, c := range p.columns {
			if c.new != nil && c.new.FkTable == pairs[i].new.Name && c.new.FkColumn == key.Name && recreate(c) {
				n++
				notNull = notNull || !c.new.Nullable
			}
		}
	}

	return n, notNull
}

// RecreatedColumns — сколько колонок columns схемы cur, получив тип typ, пересоздаёт миграция от base и
// есть ли среди них NOT NULL. Новые колонки не считаются.
func RecreatedColumns(base, cur Schema, columns []uuid.UUID, typ string) (n int, notNull bool) {
	for _, p := range pairTables(base, cur) {
		for _, c := range p.columns {
			if c.new == nil || !slices.Contains(columns, c.new.Id) {
				continue
			}
			next := *c.new
			next.Type = typ
			if recreate(columnPair{c.old, &next}) {
				n++
				notNull = notNull || !next.Nullable
			}
		}
	}

	return n, notNull
}

// recreatedKey — колонка ключа таблицы p после перехода, если переход её пересоздаёт (в том числе
// ключ или таблицу удалили и создали заново); иначе nil.
func recreatedKey(p tablePair) *Column {
	for _, c := range p.columns {
		if c.new != nil && c.new.Pk && (recreate(c) || c.old == nil) {
			return c.new
		}
	}

	return nil
}

// WithKey — схема s после правки ключа таблицы table: ключ получает имя name и тип keyType,
// ссылки на него — то же имя и тип refType (как SyncFks). s не меняется.
func WithKey(s Schema, table uuid.UUID, name, keyType, refType string) Schema {
	out := Schema{Tables: make([]Table, len(s.Tables))}
	var tableName, oldKey string
	for i, t := range s.Tables {
		out.Tables[i] = t
		out.Tables[i].Columns = slices.Clone(t.Columns)
		if t.Id != table {
			continue
		}
		tableName = t.Name
		for j := range out.Tables[i].Columns {
			if c := &out.Tables[i].Columns[j]; c.Pk {
				oldKey, c.Name, c.Type = c.Name, name, keyType
			}
		}
	}
	for i := range out.Tables {
		for j := range out.Tables[i].Columns {
			if c := &out.Tables[i].Columns[j]; c.FkTable == tableName && c.FkColumn == oldKey {
				c.FkColumn, c.Type = name, refType
			}
		}
	}

	return out
}
