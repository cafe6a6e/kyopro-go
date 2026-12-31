package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"kyopro-go/internal/judge"
)

type fakeSource struct {
	tasks     []string
	err       error
	requested []string
}

func (f *fakeSource) Tasks() ([]string, error) { return f.tasks, f.err }

func (f *fakeSource) SamplesOf(task string) ([]judge.Sample, error) {
	f.requested = append(f.requested, task)
	if task == "c" {
		return nil, errors.New("interactive")
	}
	return []judge.Sample{{Name: "1", In: task + "\n", Out: "ok\n"}}, nil
}

func project(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "solutions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "solutions", "sample.go"), []byte("template"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func read(t *testing.T, root, path string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "solutions", "atcoder", "abc", path))
	if err != nil {
		return ""
	}
	return string(b)
}

func TestCreate(t *testing.T) {
	root := project(t)
	o := newOptions{platform: "atcoder", contest: "abc"}
	source := &fakeSource{tasks: []string{"a", "b", "c"}}
	if err := create(root, o, source, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "a/main.go") != "template" || read(t, root, "b/samples/1.in") != "b\n" || read(t, root, "c/main.go") != "template" {
		t.Fatal("files are missing")
	}

	// A second run keeps edited files and requests only what is missing.
	edited := filepath.Join(root, "solutions", "atcoder", "abc", "a", "main.go")
	if err := os.WriteFile(edited, []byte("my solution"), 0o644); err != nil {
		t.Fatal(err)
	}
	source.requested = nil
	if err := create(root, o, source, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "a/main.go") != "my solution" || !slices.Equal(source.requested, []string{"c"}) {
		t.Fatal(read(t, root, "a/main.go"), source.requested)
	}
}

func TestCreateWithoutList(t *testing.T) {
	// Before a contest starts, the chosen tasks are still created.
	root := project(t)
	source := &fakeSource{err: errors.New("404")}
	o := newOptions{platform: "atcoder", contest: "abc"}
	if err := create(root, o, source, 0); err == nil {
		t.Fatal("tasks are required without a list")
	}
	o.tasks = []string{"a"}
	if err := create(root, o, source, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "a/main.go") != "template" || len(source.requested) != 0 {
		t.Fatal(source.requested)
	}
}

// announced has a point table but no task list yet, as a future contest.
type announced struct {
	fakeSource
	planned []string
}

func (a *announced) PlannedTasks() ([]string, error) {
	if len(a.planned) == 0 {
		return nil, errors.New("no point table")
	}
	return a.planned, nil
}

func TestCreateAnnounced(t *testing.T) {
	root := project(t)
	o := newOptions{platform: "atcoder", contest: "abc"}
	source := &announced{fakeSource: fakeSource{err: errors.New("404")}}
	if err := create(root, o, source, 0); err == nil {
		t.Fatal("neither a list nor a table must be an error")
	}
	source.planned = []string{"a", "b"}
	if err := create(root, o, source, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "b/main.go") != "template" || len(source.requested) != 0 {
		t.Fatal(source.requested)
	}

	// -t wins over the table, which can be provisional.
	o.tasks = []string{"z"}
	if err := create(root, o, source, 0); err != nil || read(t, root, "z/main.go") != "template" {
		t.Fatal(err)
	}
}

func TestCreateChosen(t *testing.T) {
	root := project(t)
	o := newOptions{platform: "atcoder", contest: "abc", tasks: []string{"a", "z"}}
	if err := create(root, o, &fakeSource{tasks: []string{"a", "b"}}, 0); err == nil || read(t, root, "a/main.go") != "" {
		t.Fatal("an unknown task must be refused before anything is created", err)
	}

	// The limit counts the chosen tasks, so their samples are downloaded even
	// in a large contest.
	many := []string{"b"}
	for i := range maxSampleTasks {
		many = append(many, fmt.Sprintf("t%d", i))
	}
	o.tasks = []string{"b"}
	source := &fakeSource{tasks: many}
	if err := create(root, o, source, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "b/samples/1.in") != "b\n" || !slices.Equal(source.requested, []string{"b"}) {
		t.Fatal(source.requested)
	}
}

// listOnly cannot read samples, as Codeforces.
type listOnly []string

func (l listOnly) Tasks() ([]string, error) { return l, nil }

func TestCreateWithoutSamples(t *testing.T) {
	root := project(t)
	o := newOptions{platform: "atcoder", contest: "abc"}
	if err := create(root, o, listOnly{"a"}, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "a/main.go") != "template" || read(t, root, "a/samples/1.in") != "" {
		t.Fatal("only main.go is expected")
	}

	// A large contest gets every main.go but no samples.
	var many []string
	for i := range maxSampleTasks + 1 {
		many = append(many, fmt.Sprintf("t%d", i))
	}
	source := &fakeSource{tasks: many}
	if err := create(root, o, source, 0); err != nil {
		t.Fatal(err)
	}
	if read(t, root, "t20/main.go") != "template" || len(source.requested) != 0 {
		t.Fatal(source.requested)
	}

	if err := create(root, o, listOnly{"../x"}, 0); err == nil {
		t.Fatal("a task name must not leave the directory")
	}
}

func TestParseNew(t *testing.T) {
	o, err := parseNew([]string{"--platform", "codeforces", "-c", "4", "-t", "A,b"})
	if err != nil || o.contest != "4" || !slices.Equal(o.tasks, []string{"a", "b"}) {
		t.Fatal(o, err)
	}
	for _, args := range [][]string{
		{"-c", "abc"}, {"--platform", "atcoder"}, {"--platform", "atcoder", "-c", "../b"},
		{"--platform", "atcoder", "-c", "abc", "-t", "a,../b"},
		{"--platform", "atcoder", "-c", "abc", "-t", "a", "b"},
	} {
		if _, err := parseNew(args); err == nil {
			t.Errorf("%v must be rejected", args)
		}
	}
}
