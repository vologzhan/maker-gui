//go:build dev

package main

import "testing"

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

func TestGetSourceDirDefault(t *testing.T) {
	t.Setenv("MAKER_SRC_DIR", "")

	got, err := getSourceDir()
	if err != nil {
		t.Fatal(err)
	}
	if got != "../" {
		t.Errorf("getSourceDir() = %q, want %q", got, "../")
	}
}
