package main

import (
	"path/filepath"
	"testing"
)

func TestEdited(t *testing.T) {
	// UserCacheDir is derived from these.
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)

	out := filepath.Join(dir, "main.submit.go")
	if !edited(out, []byte("a")) {
		t.Error("a file without a record must be kept")
	}
	if err := record(out, []byte("a")); err != nil {
		t.Fatal(err)
	}
	if edited(out, []byte("a")) || !edited(out, []byte("b")) {
		t.Error("changes are not detected")
	}
}
