package models

import "github.com/vologzhan/maker-common/strcase"

// defaultEndpointPath — путь endpoint, выведенный из имени.
func defaultEndpointPath(name string) string {
	return "/" + strcase.ToKebab(name)
}

// followPath — путь, выведенный из старого имени, следует за новым именем (FAQ 15).
// Заданный вручную путь, а также путь, отредактированный в форме, сохраняется.
func followPath(oldName, oldPath, newName, newPath string, derive func(string) string) string {
	if oldPath == derive(oldName) && newPath == oldPath {
		return derive(newName)
	}

	return newPath
}

// FollowEndpointPath — followPath для endpoint: нужен черновикам, у которых ещё нет узла.
func FollowEndpointPath(oldName, oldPath, newName, newPath string) string {
	return followPath(oldName, oldPath, newName, newPath, defaultEndpointPath)
}
