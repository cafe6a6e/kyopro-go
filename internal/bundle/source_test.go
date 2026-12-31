package bundle

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLookup(t *testing.T) {
	repo := t.TempDir()
	file := filepath.Join(repo, "lib", "x", "x.go")
	write := func(body string) {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run := func(args ...string) {
		base := []string{"-C", repo, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}
		if out, err := exec.Command("git", append(base, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}

	run("init", "-q")
	run("remote", "add", "origin", "git@github.com:owner/repo.git")
	write("package x\n")
	if s := lookup(file); s.Problem != "not committed" {
		t.Fatalf("%+v", s)
	}

	run("add", ".")
	run("commit", "-qm", "add x")
	hash, err := git(repo, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	s := lookup(file)
	if s.URL != "https://github.com/owner/repo/blob/"+hash+"/lib/x/x.go" || s.Committed == "" || s.Problem != "" {
		t.Fatalf("%+v", s)
	}
	// Later commits that leave the file alone do not move the permalink.
	run("commit", "-qm", "other", "--allow-empty")
	if got := lookup(file); got.URL != s.URL {
		t.Fatalf("%+v", got)
	}

	write("package x // changed\n")
	if s := lookup(file); !strings.Contains(s.Problem, "uncommitted") || strings.Contains(s.comment(), "https://") {
		t.Fatalf("%+v", s)
	}
}
