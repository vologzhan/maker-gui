//go:build !dev

package main

import (
	"os"
	"path/filepath"
)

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
