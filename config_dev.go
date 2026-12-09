//go:build dev

package main

import "os"

// getSourceDir — папка исходников проектов: MAKER_SRC_DIR, по умолчанию «../».
func getSourceDir() (string, error) {
	if dir := os.Getenv("MAKER_SRC_DIR"); dir != "" {
		return dir, nil
	}

	return "../", nil
}

// defaultSelfDir — в режиме разработки maker-gui запускается из своей папки.
func defaultSelfDir() (string, error) {
	return ".", nil
}
