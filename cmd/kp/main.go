// Command kp tests a Go solution against the samples and helps submit it.
// "kp new" creates the files of a contest.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"kyopro-go/internal/bundle"
	"kyopro-go/internal/judge"
	"kyopro-go/internal/platform"
)

const libPrefix = "kyopro-go/lib/"

type options struct {
	platform, contest, task, file string
	force, submit                 bool
	timeout                       time.Duration
}

var safeName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func parse(args []string) (o options, err error) {
	fs := flag.NewFlagSet("kp", flag.ContinueOnError)
	fs.StringVar(&o.platform, "platform", "", "atcoder or codeforces")
	fs.StringVar(&o.contest, "contest", "", "contest ID, such as abc100")
	fs.StringVar(&o.contest, "c", "", "short for --contest")
	fs.StringVar(&o.task, "task", "", "task letter, such as b")
	fs.StringVar(&o.task, "t", "", "short for --task")
	fs.BoolVar(&o.force, "force", false, "submit even if the tests fail")
	fs.BoolVar(&o.force, "f", false, "short for --force")
	fs.BoolVar(&o.submit, "submit", false, "submit after testing")
	fs.DurationVar(&o.timeout, "timeout", 5*time.Second, "time limit per sample")
	// Allow flags after the file name.
	for {
		if err := fs.Parse(args); err != nil {
			return o, err
		}
		if fs.NArg() == 0 {
			break
		}
		if o.file != "" {
			return o, errors.New("only one source file can be given")
		}
		o.file, args = fs.Arg(0), fs.Args()[1:]
	}
	if o.platform != "atcoder" && o.platform != "codeforces" {
		return o, errors.New("--platform must be atcoder or codeforces")
	}
	// These become directory names and URL parts.
	if !safeName.MatchString(o.contest) || !safeName.MatchString(o.task) {
		return o, errors.New("--contest and --task are required")
	}
	o.contest, o.task = strings.ToLower(o.contest), strings.ToLower(o.task)
	return o, nil
}

// moduleRoot is the closest directory above the current one that has go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("run kp inside the repository")
		}
		dir = parent
	}
}

// loadEnv reads KEY=VALUE lines. Real environment variables take precedence.
func loadEnv(path string) (func(string) string, error) {
	values := map[string]string{}
	f, err := os.Open(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		defer f.Close()
		s := bufio.NewScanner(f)
		for s.Scan() {
			k, v, ok := strings.Cut(strings.TrimSpace(s.Text()), "=")
			if ok && !strings.HasPrefix(k, "#") {
				values[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"'`)
			}
		}
		if err := s.Err(); err != nil {
			return nil, err
		}
	}
	return func(key string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return values[key]
	}, nil
}

// recordPath is where the checksum of the bundle generated at out is kept. It
// lives outside the repository so that the bundle needs no marker of its own.
func recordPath(out string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "kp", fmt.Sprintf("%x", sha256.Sum256([]byte(out)))), nil
}

// record remembers what was generated at out.
func record(out string, code []byte) error {
	path, err := recordPath(out)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	sum := sha256.Sum256(code)
	return os.WriteFile(path, sum[:], 0o644)
}

// edited reports whether the file at out differs from what was generated there.
// Without a record it counts as edited, so that nothing is lost.
func edited(out string, current []byte) bool {
	path, err := recordPath(out)
	if err != nil {
		return true
	}
	saved, err := os.ReadFile(path)
	sum := sha256.Sum256(current)
	return err != nil || !bytes.Equal(saved, sum[:])
}

// prepare returns the file to test and submit, bundling the library if needed.
// A bundle that was edited by hand is never overwritten or removed.
//
// The bundle goes to submit/ beside the source. In the same directory, both
// files would be one package that declares main twice.
func prepare(source string) (string, error) {
	out := filepath.Join(filepath.Dir(source), "submit", filepath.Base(source))
	code, sources, ok, err := bundle.Bundle(source, libPrefix)
	if err != nil {
		return "", err
	}
	old, err := os.ReadFile(out)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	exists := err == nil
	if !ok {
		// Remove an outdated bundle so that it is not submitted by mistake.
		if exists && !edited(out, old) {
			if err := os.Remove(out); err != nil {
				return "", err
			}
			// Fails, as it should, if anything else is in the directory.
			os.Remove(filepath.Dir(out))
		}
		return source, nil
	}
	if exists && !bytes.Equal(old, code) && edited(out, old) {
		return "", fmt.Errorf("%s was edited by hand: pass it as the file argument to use it, or delete it to regenerate", out)
	}
	fmt.Println("bundled:", out)
	for _, s := range sources {
		if s.Problem != "" {
			fmt.Printf("warning: %s: %s\n", s.File, s.Problem)
		}
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(out, code, 0o644); err != nil {
		return "", err
	}
	return out, record(out, code)
}

var sourceLine = regexp.MustCompile(`(?m)^// Source: (.*)$`)

// checkPublished fails unless everyone can see the library code inlined in the
// file, as required for code that was written with generative AI.
func checkPublished(path string) error {
	code, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	for _, m := range sourceLine.FindAllStringSubmatch(string(code), -1) {
		url := strings.TrimSpace(m[1])
		if !strings.HasPrefix(url, "https://github.com/") {
			return fmt.Errorf("%s: commit and push the library, then regenerate", url)
		}
		// No credentials are sent, so success means the URL is public.
		res, err := client.Head(url)
		if err != nil {
			return err
		}
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s (is the commit pushed and the repository public?)", url, res.Status)
		}
	}
	return nil
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "new" {
		return runNew(args[1:])
	}
	o, err := parse(args)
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

	dir := filepath.Join(root, "solutions", o.platform, o.contest, o.task)
	source := o.file
	if source == "" {
		source = filepath.Join(dir, "main.go")
	}
	if source, err = filepath.Abs(source); err != nil {
		return err
	}
	if _, err := os.Stat(source); err != nil {
		return err
	}

	var p platform.Platform
	if o.platform == "atcoder" {
		p = &platform.AtCoder{Contest: o.contest, Task: o.task, Session: env("REVEL_SESSION")}
	} else {
		p = &platform.Codeforces{Contest: o.contest, Task: o.task, Handle: env("CF_HANDLE")}
	}

	target, err := prepare(source)
	if err != nil {
		return err
	}

	sampleDir := filepath.Join(dir, "samples")
	samples, err := judge.Load(sampleDir)
	if err != nil {
		return err
	}
	if len(samples) == 0 {
		if samples, err = p.Samples(); err == nil {
			err = judge.Save(sampleDir, samples)
		}
		if err != nil {
			fmt.Println("cannot get samples:", err)
		}
	}

	passed := false
	if len(samples) > 0 {
		if passed, err = judge.Test(target, p.Toolchain(), samples, o.timeout); err != nil {
			return err
		}
	}
	if !passed && !o.force {
		return errors.New("tests did not pass (use --force to submit anyway)")
	}
	if !o.submit {
		return nil
	}
	if err := checkPublished(target); err != nil {
		return err
	}
	return submit(p, target)
}

// submit hands the code to the user's browser and follows the result.
func submit(p platform.Platform, path string) error {
	url, err := p.SubmitURL()
	if err != nil {
		return err
	}
	// Remember existing submissions so that only a new one is reported.
	var last int64
	before, statusErr := p.Submissions()
	for _, s := range before {
		last = max(last, s.ID)
	}

	code, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := copyToClipboard(string(code)); err != nil {
		// Submitting still works by copying the file by hand.
		fmt.Printf("cannot use the clipboard: %v\nCopy the contents of %s yourself.\n", err, path)
	} else {
		fmt.Printf("Copied %s to the clipboard.\n", path)
	}
	fmt.Printf("Paste it at %s\nchoose %q, and press Submit.\n", url, p.Language())
	if err := openBrowser(url); err != nil {
		fmt.Println("open the URL yourself:", err)
	}
	if statusErr != nil {
		return fmt.Errorf("cannot follow the result: %w", statusErr)
	}
	return watch(p, last, 3*time.Second, 10*time.Minute)
}

func watch(p platform.Platform, last int64, interval, limit time.Duration) error {
	fmt.Println("waiting for your submission...")
	var id int64
	verdict := ""
	for deadline := time.Now().Add(limit); time.Now().Before(deadline); time.Sleep(interval) {
		subs, err := p.Submissions()
		if err != nil {
			fmt.Println("retrying:", err)
			continue
		}
		for _, s := range subs {
			// Follow the first new submission.
			if s.ID > last && (id == 0 || s.ID < id) {
				id = s.ID
			}
		}
		for _, s := range subs {
			if s.ID != id {
				continue
			}
			if s.Verdict != verdict {
				verdict = s.Verdict
				fmt.Println(verdict)
			}
			if !s.Final {
				continue
			}
			fmt.Printf("%s  %s\n%s\n", s.Verdict, s.Detail, s.URL)
			if !s.Accepted {
				return errors.New("not accepted")
			}
			return nil
		}
	}
	return errors.New("timed out waiting for the result")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "kp:", err)
		}
		os.Exit(1)
	}
}
