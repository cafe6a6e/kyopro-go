package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"kyopro-go/internal/judge"
	"kyopro-go/internal/platform"
)

// Samples are downloaded in advance only up to this many tasks, so that a
// contest such as typical90 does not cause a flood of requests.
const maxSampleTasks = 20

// The pause between two requests of "new".
const requestInterval = time.Second

// taskSource lists the tasks of a contest.
type taskSource interface {
	// Tasks lists the task letters in order.
	Tasks() ([]string, error)
}

// sampleSource is a taskSource that can also read the samples.
type sampleSource interface {
	taskSource
	// SamplesOf returns the sample cases of a task.
	SamplesOf(task string) ([]judge.Sample, error)
}

// plannedSource is a taskSource that also knows the tasks of a contest that
// has not started.
type plannedSource interface {
	taskSource
	// PlannedTasks lists the announced task letters, which can change.
	PlannedTasks() ([]string, error)
}

type newOptions struct {
	platform, contest string
	tasks             []string // empty means every task
}

func parseNew(args []string) (o newOptions, err error) {
	var tasks string
	fs := flag.NewFlagSet("kp new", flag.ContinueOnError)
	fs.StringVar(&o.platform, "platform", "", "atcoder or codeforces")
	fs.StringVar(&o.contest, "contest", "", "contest ID, such as abc100")
	fs.StringVar(&o.contest, "c", "", "short for --contest")
	fs.StringVar(&tasks, "task", "", "task letters separated by commas, such as a,b")
	fs.StringVar(&tasks, "t", "", "short for --task")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() > 0 {
		return o, fmt.Errorf("unexpected argument %q (separate tasks by commas)", fs.Arg(0))
	}
	if o.platform != "atcoder" && o.platform != "codeforces" {
		return o, errors.New("--platform must be atcoder or codeforces")
	}
	// These become directory names and URL parts.
	if !safeName.MatchString(o.contest) {
		return o, errors.New("--contest is required")
	}
	o.contest = strings.ToLower(o.contest)
	if tasks != "" {
		for _, t := range strings.Split(tasks, ",") {
			if !safeName.MatchString(t) {
				return o, fmt.Errorf("invalid task %q", t)
			}
			o.tasks = append(o.tasks, strings.ToLower(t))
		}
	}
	return o, nil
}

// runNew runs "kp new", which creates
// solutions/{platform}/{contest}/{task}/main.go and samples/.
//
// The tasks are those of -t, or else every task of the contest. Their names are
// the task letters in lower case, such as "a" or "005".
//
// Once a contest has started:
//   - The task list is read from AtCoder or the Codeforces API, and a task of
//     -t that is not in it is an error before anything is created.
//   - The samples are downloaded from AtCoder only, one task per
//     requestInterval, and only for up to maxSampleTasks tasks. "kp" downloads
//     the missing ones when a task is first tested.
//   - A task without samples, such as an interactive one, still gets main.go.
//
// Before the start, no list is available, so there are no samples:
//   - The tasks of -t are created as given.
//   - Without -t, AtCoder tasks come from the point table of the contest page.
//     It can be provisional, and folders of tasks that turn out not to exist
//     are left behind. Some contests have no table.
//   - Codeforces publishes nothing about the tasks, so -t is required.
//
// Running it again creates only what is missing.
func runNew(args []string) error {
	o, err := parseNew(args)
	if err != nil {
		return err
	}
	root, err := moduleRoot()
	if err != nil {
		return err
	}
	env, err := loadEnv(filepath.Join(root, ".env"))
	if err != nil {
		return err
	}
	var source taskSource = &platform.Codeforces{Contest: o.contest}
	if o.platform == "atcoder" {
		source = &platform.AtCoder{Contest: o.contest, Session: env("REVEL_SESSION")}
	}
	return create(root, o, source, requestInterval)
}

// create makes the directory of every task with a copy of the template and, if
// source can read them, the samples. Existing files are kept.
func create(root string, o newOptions, source taskSource, interval time.Duration) error {
	template, err := os.ReadFile(filepath.Join(root, "solutions", "sample.go"))
	if err != nil {
		return fmt.Errorf("read the template: %w", err)
	}

	tasks := o.tasks
	listed, err := source.Tasks()
	switch {
	case err != nil && len(tasks) == 0:
		planned, ok := source.(plannedSource)
		if !ok {
			return fmt.Errorf("cannot list the tasks (before the contest starts, give them with -t): %w", err)
		}
		announced, plannedErr := planned.PlannedTasks()
		if plannedErr != nil {
			return fmt.Errorf("cannot list the tasks (give them with -t): %w", errors.Join(err, plannedErr))
		}
		fmt.Println("cannot list the tasks:", err)
		fmt.Println("using the point table of the contest page, which can differ from the real tasks. Run again after the start to add missing ones.")
		tasks, source = announced, nil
	case err != nil:
		fmt.Println("cannot list the tasks, so no samples are downloaded:", err)
		source = nil
	case len(tasks) == 0:
		tasks = listed
	default:
		// Catch a typo before anything is created.
		for _, t := range tasks {
			if !slices.Contains(listed, t) {
				return fmt.Errorf("task %q not found in %s", t, o.contest)
			}
		}
	}
	for _, t := range tasks {
		if !safeName.MatchString(t) {
			return fmt.Errorf("unexpected task %q", t)
		}
	}
	samplesFrom, _ := source.(sampleSource)
	if len(tasks) > maxSampleTasks {
		samplesFrom = nil
	}

	requested := false
	for _, task := range tasks {
		dir := filepath.Join(root, "solutions", o.platform, o.contest, task)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		main := filepath.Join(dir, "main.go")
		status := "created"
		switch err := writeNew(main, template); {
		case errors.Is(err, os.ErrExist):
			status = "kept"
		case err != nil:
			return err
		}
		note := ""
		if samplesFrom != nil {
			sampleDir := filepath.Join(dir, "samples")
			existing, err := judge.Load(sampleDir)
			if err != nil {
				return err
			}
			if len(existing) == 0 {
				if requested {
					time.Sleep(interval)
				}
				requested = true
				samples, err := samplesFrom.SamplesOf(task)
				if err != nil {
					// An interactive task has no samples, for example.
					note = fmt.Sprintf(" (no samples: %v)", err)
				} else if err := judge.Save(sampleDir, samples); err != nil {
					return err
				} else {
					note = fmt.Sprintf(" (%d samples)", len(samples))
				}
			}
		}
		rel, err := filepath.Rel(root, main)
		if err != nil {
			return err
		}
		fmt.Printf("%s %s%s\n", status, rel, note)
	}
	return nil
}

// writeNew writes a file that does not exist yet.
func writeNew(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(content)
	return errors.Join(err, f.Close())
}
