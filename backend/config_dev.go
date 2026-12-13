//go:build dev

package main

import (
	"io/fs"
	"os"
	"path/filepath"
)

// getSourceDir — папка исходников проектов: MAKER_SRC_DIR, по умолчанию соседи репозитория.
// Относительный MAKER_SRC_DIR считается от корня репозитория.
func getSourceDir() (string, error) {
	if dir := os.Getenv("MAKER_SRC_DIR"); dir != "" {
		if filepath.IsAbs(dir) {
			return dir, nil
		}

		return filepath.Join("..", dir), nil
	}

	return "../../", nil
}

// defaultSelfDir — в режиме разработки maker-gui запускается из backend/, корень — на уровень выше.
func defaultSelfDir() (string, error) {
	return "..", nil
}

// templatesFS — шаблоны читаются с диска, без сборки.
func templatesFS() (fs.FS, error) {
	return os.DirFS("../templates"), nil
}

// frontendFS — frontend/dist читается с диска, без сборки.
func frontendFS() (fs.FS, error) {
	return os.DirFS("../frontend/dist"), nil
}
