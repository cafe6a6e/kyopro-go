package bundle

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const prefix = "kyopro-go/internal/bundle/testdata/lib/"

// run compiles and runs a single file the way a judge would: as the package of
// a directory, where build constraints apply.
func run(t *testing.T, src []byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string][]byte{"go.mod": []byte("module main\n\ngo 1.25\n"), "Main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s\n%s", err, out, src)
	}
	return string(out)
}

func TestBundle(t *testing.T) {
	src, sources, ok, err := Bundle("testdata/use/main.go", prefix)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if len(sources) != 2 || strings.Count(string(src), "// Source: ") != 2 {
		t.Errorf("want one source comment per library file, got %v:\n%s", sources, src)
	}
	if strings.Contains(string(src), `"kyopro-go/`) {
		t.Errorf("library import remains:\n%s", src)
	}
	if strings.Contains(string(src), "Unused") {
		t.Errorf("unused declaration was inlined:\n%s", src)
	}
	want, err := exec.Command("go", "run", "testdata/use/main.go").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := run(t, src); got != string(want) {
		t.Errorf("output = %q, want %q\n%s", got, want, src)
	}
}

func TestNoLibrary(t *testing.T) {
	_, _, ok, err := Bundle("testdata/nolib/main.go", prefix)
	if err != nil || ok {
		t.Fatal(ok, err)
	}
}
