//go:build dev

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestGetSourceDirFromEnv(t *testing.T) {
	t.Setenv("MAKER_SRC_DIR", "/tmp/maker-test-src")

	got, err := getSourceDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != "/tmp/maker-test-src" {
		t.Errorf("getSourceDir() = %q, want %q", got, "/tmp/maker-test-src")
	}
}

func TestGetSourceDirRelativeToRepoRoot(t *testing.T) {
	t.Setenv("MAKER_SRC_DIR", "some/dir")

	got, err := getSourceDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join("..", "some", "dir"); got != want {
		t.Errorf("getSourceDir() = %q, want %q", got, want)
	}
}

func TestGetSourceDirDefault(t *testing.T) {
	t.Setenv("MAKER_SRC_DIR", "")

	got, err := getSourceDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != "../../" {
		t.Errorf("getSourceDir() = %q, want %q", got, "../../")
	}
}

func TestDefaultSelfDirIsRepoRoot(t *testing.T) {
	got, err := defaultSelfDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != ".." {
		t.Errorf("defaultSelfDir() = %q, want %q", got, "..")
	}
}

// Шаблоны dev читаются с диска из папки templates в корне репозитория.
func TestDevTemplatesReadFromRepoRoot(t *testing.T) {
	tpl, err := templatesFS()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(tpl, "go/{!service-name}/go.mod.t"); err != nil {
		t.Errorf("templatesFS(): %v", err)
	}
}

// В maker папка backend/api — симлинк на api шаблона go: файл за ним виден.
func TestDevTemplatesFollowSymlink(t *testing.T) {
	const dir = "maker/{!service-name}/backend/api"
	if info, err := os.Lstat(filepath.Join("../templates", dir)); err != nil || info.Mode()&fs.ModeSymlink == 0 {
		t.Fatalf("%s: ожидался симлинк: %v, %v", dir, info, err)
	}
	tpl, err := templatesFS()
	if err != nil {
		t.Fatal(err)
	}
	got, err := fs.ReadFile(tpl, dir+"/controller/di.go.t")
	if err != nil {
		t.Fatal(err)
	}
	want, err := fs.ReadFile(tpl, "go/{!service-name}/api/controller/di.go.t")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("файл за симлинком не равен файлу шаблона go")
	}
}
