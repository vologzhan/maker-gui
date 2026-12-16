package models

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// portKey — порт сервиса: значение в шаблоне (`value`), ключ в .env (`key`), значение по умолчанию.
type portKey struct {
	value string
	key   string
	def   int
}

const httpPortKey = "HTTP_PORT"

var servicePorts = []portKey{
	{value: "postgres_port", key: "POSTGRES_PORT", def: 5432},
	{value: "http_port", key: httpPortKey, def: 8080},
}

// NextPort — наименьший свободный порт не меньше def: занятые — значения любого порт-ключа servicePorts в строках KEY=VALUE; значения вне 1–65535 и нечисловые не учитываются (FAQ 2).
func NextPort(lines []string, def int) int {
	taken := takenPorts(lines)
	p := def
	for taken[p] {
		p++
	}
	return p
}

// takenPorts — порты, занятые значениями порт-ключей в строках KEY=VALUE.
func takenPorts(lines []string) map[int]bool {
	taken := map[int]bool{}
	for _, line := range lines {
		if key, port := portLine(line); isPortKey(key) && port != 0 {
			taken[port] = true
		}
	}
	return taken
}

// portLine — ключ и порт строки KEY=VALUE; значение — не порт — 0.
func portLine(line string) (string, int) {
	k, v, _ := strings.Cut(strings.TrimSpace(line), "=")
	p, err := strconv.Atoi(strings.Trim(strings.TrimSpace(v), `"'`))
	if err != nil || p < 1 || p > 65535 {
		p = 0
	}

	return strings.TrimSpace(k), p
}

// LocalUrl — адрес сервиса на этой машине: порт из .env, без файла, строки или порта в ней — из
// .env.example (№9). Порта нет нигде — ошибка поля url.
func (s *Service) LocalUrl() (string, error) {
	for _, name := range envFiles {
		lines, err := fileLines(filepath.Join(s.Dir(), name))
		if err != nil {
			return "", err
		}
		port := 0
		for _, line := range lines {
			if key, p := portLine(line); key == httpPortKey {
				port = p // действует последняя строка
			}
		}
		if port != 0 {
			return "http://localhost:" + strconv.Itoa(port), nil
		}
	}

	return "", FieldErr("url", "service '%s' has no %s in .env or .env.example", s.Name(), httpPortKey)
}

// fileLines — строки файла path; файла нет — пусто.
func fileLines(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	return strings.Split(string(b), "\n"), err
}

// isPortKey — ключ .env, который хранит порт сервиса.
func isPortKey(key string) bool {
	for _, pk := range servicePorts {
		if pk.key == key {
			return true
		}
	}
	return false
}

// envFiles — файлы окружения сервиса; .env — первый: его значения действуют.
var envFiles = []string{".env", ".env.example"}

// envLines — строки .env и .env.example всех папок в dir (папки сервисов набора).
func envLines(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var lines []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		for _, name := range envFiles {
			file, err := fileLines(filepath.Join(dir, entry.Name(), name))
			if err != nil {
				return nil, err
			}
			lines = append(lines, file...)
		}
	}

	return lines, nil
}

// servicePortValues — порты для создания сервиса; только для значений, которые есть в шаблоне сервиса.
func servicePortValues(root *Root) (map[string]string, error) {
	values := map[string]string{}
	ns := root.set.Template.Children["service"]
	if ns == nil {
		return values, nil
	}

	lines, err := envLines(root.set.SrcDir)
	if err != nil {
		return nil, err
	}

	for _, p := range servicePorts {
		if ns.Values[p.value] {
			values[p.value] = strconv.Itoa(NextPort(lines, p.def))
		}
	}

	return values, nil
}
