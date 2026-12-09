package models

import "testing"

func TestFollowPath(t *testing.T) {
	cases := []struct {
		name                      string
		oldName, oldPath, newName string
		newPath                   string
		want                      string
	}{
		{"выведенный путь следует за именем", "old-name", "/old-name", "new-name", "/old-name", "/new-name"},
		{"заданный вручную путь сохраняется", "old-name", "/:id", "new-name", "/:id", "/:id"},
		{"путь, отредактированный в форме, сохраняется", "old-name", "/old-name", "new-name", "/items", "/items"},
		{"вручную заданный путь, отредактированный в форме", "old-name", "/:id", "new-name", "/:x", "/:x"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := followPath(c.oldName, c.oldPath, c.newName, c.newPath, defaultEndpointPath)
			if got != c.want {
				t.Fatalf("followPath(%q, %q, %q, %q) = %q, want %q", c.oldName, c.oldPath, c.newName, c.newPath, got, c.want)
			}
		})
	}
}
