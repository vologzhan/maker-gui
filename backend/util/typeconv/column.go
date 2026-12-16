package typeconv

import (
	"fmt"
	"regexp"
	"strconv"
)

// ColumnFk — логический тип внешнего ключа: цель — таблица (fk_table), колонка и тип выводятся из её PK.
const ColumnFk = "fk"

// ColumnEk — логический тип внешнего ключа в другой сервис (external key): цель — таблица
// (ek_service, ek_table), колонка и тип выводятся из её PK; в БД — без REFERENCES (FAQ 4).
const ColumnEk = "ek"

// ColumnTypes — логические типы колонок таблицы: типы полей и date, time, text (FAQ 8), fk и ek последними (TASK),
// в порядке списка в интерфейсе.
var ColumnTypes = []string{"int", "float", "bool", "string", "text", "uuid", "json", "datetime", "date", "time", ColumnFk, ColumnEk}

// defaultVarcharLength — длина string-колонки, если не задана (FAQ 8).
const defaultVarcharLength = 255

// ColumnType — тип колонки: логический тип и длина (только у string; 0 — не задана).
type ColumnType struct {
	Name   string
	Length int
}

var columnDb = map[string]string{
	"datetime": "timestamp(0)", "uuid": "uuid", "float": "double precision", "json": "jsonb",
	"bool": "boolean", "date": "date", "time": "time", "text": "text",
}

var columnGo = map[string]string{"date": "time.Time", "time": "time.Time", "text": "string"}

// Db — тип в БД; у int-колонки первичный ключ — serial.
func (c ColumnType) Db(pk bool) string {
	switch c.Name {
	case "":
		return ""
	case "int":
		if pk {
			return "serial"
		}
		return "integer"
	case "string":
		return fmt.Sprintf("varchar(%d)", c.length())
	}

	return columnDb[c.Name]
}

// Go — базовый Go-тип колонки.
func (c ColumnType) Go() string {
	if goType, ok := columnGo[c.Name]; ok {
		return goType
	}

	return ScalarGo(c.Name)
}

func (c ColumnType) length() int {
	if c.Length == 0 {
		return defaultVarcharLength
	}

	return c.Length
}

// CheckLength — длина задаётся только у string (400 иначе), неотрицательная.
func (c ColumnType) CheckLength() error {
	if c.Length < 0 {
		return fmt.Errorf("length: must not be negative")
	}
	if c.Length > 0 && c.Name != "string" {
		return fmt.Errorf("length: only for type string")
	}

	return nil
}

var varcharDb = regexp.MustCompile(`^varchar\((\d+)\)$`)

// dbColumnTypes — написания типа в БД (старые и новые) → логический тип.
var dbColumnTypes = map[string]string{
	"int": "int", "integer": "int", "serial": "int",
	"bool": "bool", "boolean": "bool",
	"json": "json", "jsonb": "json",
	"timestamp(0)": "datetime", "uuid": "uuid", "double precision": "float",
	"date": "date", "time": "time", "text": "text",
}

// ParseColumnType — разбор типа колонки из type_db файла; пусто — тип не задан.
func ParseColumnType(db string) (ColumnType, error) {
	if db == "" {
		return ColumnType{}, nil
	}
	if m := varcharDb.FindStringSubmatch(db); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return ColumnType{}, fmt.Errorf("unknown type '%s'", db)
		}
		return ColumnType{Name: "string", Length: n}, nil
	}
	name, ok := dbColumnTypes[db]
	if !ok {
		return ColumnType{}, fmt.Errorf("unknown type '%s'", db)
	}

	return ColumnType{Name: name}, nil
}
