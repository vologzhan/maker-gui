//go:build dev

package main

func getSourceDir() (string, error) {
	return "../", nil
}

// defaultSelfDir — в режиме разработки maker-gui запускается из своей папки.
func defaultSelfDir() (string, error) {
	return ".", nil
}
