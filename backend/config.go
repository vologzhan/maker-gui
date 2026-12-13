//go:build !dev

package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

// embed — backend/embed: make build копирует сюда templates и frontend/dist.
//
//go:embed all:embed
var embedFs embed.FS

// templatesFS — шаблоны go и maker из templates/ в корне репозитория.
func templatesFS() (fs.FS, error) {
	return fs.Sub(embedFs, "embed/templates")
}

// frontendFS — собранный фронтенд из frontend/dist.
func frontendFS() (fs.FS, error) {
	return fs.Sub(embedFs, "embed/dist")
}

func getSourceDir() (string, error) {
	filePath, err := os.Executable()
	if err != nil {
		return "", err
	}

	return filepath.Dir(filePath), nil
}

// defaultSelfDir — исходники maker-gui в папке maker-gui рядом с бинарником.
func defaultSelfDir() (string, error) {
	srcDir, err := getSourceDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(srcDir, "maker-gui"), nil
}
