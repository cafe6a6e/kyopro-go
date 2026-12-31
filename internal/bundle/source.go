package bundle

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Source tells where an inlined library file is published.
type Source struct {
	File      string // local path
	URL       string // permalink on GitHub
	Committed string // commit timestamp
	Problem   string // why there is no permalink
}

// comment is placed above the snippet taken from the file.
func (s Source) comment() string {
	if s.Problem != "" {
		return "// Source: " + filepath.Base(s.File) + " (NOT PUBLISHED: " + s.Problem + ")\n"
	}
	return "// Source: " + s.URL + "\n// Committed: " + s.Committed + "\n"
}

var githubRemote = regexp.MustCompile(`^(?:git@github\.com:|(?:https|ssh)://(?:[^@/]+@)?github\.com/)([^/]+/[^/]+?)(?:\.git)?/?$`)

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// lookup finds the commit that last changed file. Whether that commit has been
// pushed is not checked here; the caller can request the URL to find out.
func lookup(file string) Source {
	s := Source{File: file}
	s.URL, s.Committed, s.Problem = func() (string, string, string) {
		dir, name := filepath.Split(file)
		log, err := git(dir, "log", "-1", "--format=%H %cI", "--", name)
		hash, date, ok := strings.Cut(log, " ")
		if err != nil || !ok {
			return "", "", "not committed"
		}
		// The permalink must show exactly the code that is inlined.
		if status, err := git(dir, "status", "--porcelain", "--", name); err != nil || status != "" {
			return "", "", "has uncommitted changes"
		}
		remote, err := git(dir, "remote", "get-url", "origin")
		m := githubRemote.FindStringSubmatch(remote)
		if err != nil || m == nil {
			return "", "", "origin is not a GitHub repository"
		}
		prefix, err := git(dir, "rev-parse", "--show-prefix")
		if err != nil {
			return "", "", err.Error()
		}
		return "https://github.com/" + m[1] + "/blob/" + hash + "/" + prefix + name, date, ""
	}()
	return s
}
