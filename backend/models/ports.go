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

var servicePorts = []portKey{
	{value: "postgres_port", key: "POSTGRES_PORT", def: 5432},
	{value: "http_port", key: "HTTP_PORT", def: 8080},
}

// NextPort — порт нового сервиса: максимум значения key среди строк KEY=VALUE плюс 1; таких строк нет — def (FAQ 5, 26).
func NextPort(lines []string, key string, def int) int {
	maxPort := -1
	for _, line := range lines {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.TrimSpace(k) != key {
			continue
		}
		p, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			continue
		}
		maxPort = max(maxPort, p)
	}
	if maxPort < 0 {
		return def
	}
	return maxPort + 1
}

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
		for _, name := range []string{".env", ".env.example"} {
			b, err := os.ReadFile(filepath.Join(dir, entry.Name(), name))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			lines = append(lines, strings.Split(string(b), "\n")...)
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
			values[p.value] = strconv.Itoa(NextPort(lines, p.key, p.def))
		}
	}

	return values, nil
}
