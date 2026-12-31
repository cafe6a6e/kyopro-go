package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEdited(t *testing.T) {
	// UserCacheDir is derived from these.
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)

	out := filepath.Join(dir, "main.go")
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

func TestPrepare(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LocalAppData", t.TempDir())
	// The bundler needs the module, so work inside this one.
	work, err := os.MkdirTemp(".", "testdata-prepare-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	if dir, err = filepath.Abs(work); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "main.go")
	bundled := filepath.Join(dir, "submit", "main.go")
	write := func(code string) string {
		t.Helper()
		if err := os.WriteFile(source, []byte(code), 0o644); err != nil {
			t.Fatal(err)
		}
		target, err := prepare(source)
		if err != nil {
			t.Fatal(err)
		}
		return target
	}

	target := write("package main\n\nimport \"kyopro-go/lib/dsu\"\n\nfunc main() { dsu.New(1) }\n")
	if target != bundled {
		t.Fatal("bundled to", target)
	}
	if _, err := os.Stat(bundled); err != nil {
		t.Fatal(err)
	}

	// Without the library, the outdated bundle and its directory go away.
	if target := write("package main\n\nfunc main() {}\n"); target != source {
		t.Fatal("submits", target)
	}
	if _, err := os.Stat(filepath.Dir(bundled)); !os.IsNotExist(err) {
		t.Fatal("the bundle directory is left", err)
	}
}
