// Package judge runs a solution against sample cases.
package judge

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Sample is one pair of input and expected output.
type Sample struct{ Name, In, Out string }

// Load reads dir/*.in and the matching dir/*.out.
func Load(dir string) ([]Sample, error) {
	ins, err := filepath.Glob(filepath.Join(dir, "*.in"))
	if err != nil {
		return nil, err
	}
	var samples []Sample
	for _, in := range ins {
		base := strings.TrimSuffix(in, ".in")
		input, err := os.ReadFile(in)
		if err != nil {
			return nil, err
		}
		output, err := os.ReadFile(base + ".out")
		if err != nil {
			return nil, err
		}
		samples = append(samples, Sample{filepath.Base(base), string(input), string(output)})
	}
	return samples, nil
}

// Save writes samples in the layout Load reads.
func Save(dir string, samples []Sample) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range samples {
		for ext, body := range map[string]string{".in": s.In, ".out": s.Out} {
			if err := os.WriteFile(filepath.Join(dir, s.Name+ext), []byte(body), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// Match compares outputs token by token, ignoring differences in whitespace.
func Match(got, want string) bool {
	return slices.Equal(strings.Fields(got), strings.Fields(want))
}

// Test compiles source and runs every sample, printing a report.
// toolchain, if not empty, selects the Go version used by the judge.
func Test(source, toolchain string, samples []Sample, timeout time.Duration) (bool, error) {
	tmp, err := os.MkdirTemp("", "kp-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)

	// Build as the only file of a new module, as a judge does. Naming the file on
	// the command line instead would ignore its build constraints.
	code, err := os.ReadFile(source)
	if err != nil {
		return false, err
	}
	for name, body := range map[string][]byte{"go.mod": []byte("module main\n\ngo 1.25\n"), "Main.go": code} {
		if err := os.WriteFile(filepath.Join(tmp, name), body, 0o644); err != nil {
			return false, err
		}
	}
	bin := filepath.Join(tmp, "solution")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = tmp
	if toolchain != "" {
		build.Env = append(os.Environ(), "GOTOOLCHAIN="+toolchain)
	}
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Printf("CE\n%s", out)
		return false, nil
	}

	passed := 0
	for _, s := range samples {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		cmd := exec.CommandContext(ctx, bin)
		var stdout, stderr bytes.Buffer
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(s.In), &stdout, &stderr
		begin := time.Now()
		err := cmd.Run()
		elapsed := time.Since(begin).Milliseconds()
		timedOut := ctx.Err() != nil
		cancel()

		switch {
		case timedOut:
			fmt.Printf("%s: TLE (> %v)\n", s.Name, timeout)
		case err != nil:
			fmt.Printf("%s: RE (%v)\n%s", s.Name, err, stderr.String())
		case !Match(stdout.String(), s.Out):
			fmt.Printf("%s: WA (%d ms)\n--- input\n%s--- expected\n%s--- got\n%s", s.Name, elapsed, s.In, s.Out, stdout.String())
		default:
			fmt.Printf("%s: AC (%d ms)\n", s.Name, elapsed)
			passed++
		}
	}
	fmt.Printf("%d/%d passed\n", passed, len(samples))
	return passed == len(samples), nil
}
