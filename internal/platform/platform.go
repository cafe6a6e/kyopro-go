// Package platform talks to the online judges.
//
// Submitting is deliberately left to the user: both judges guard their submit
// forms against automation, so this package only reads pages and results.
package platform

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"kyopro-go/internal/judge"
)

// Submission is the state of one submission.
type Submission struct {
	ID       int64
	Verdict  string // for example AC, WA, WJ or 3/20
	Detail   string // time and memory, if known
	Final    bool
	Accepted bool
	URL      string
}

// Platform is one online judge.
type Platform interface {
	// Toolchain is the Go version of the judge, or "" if unknown.
	Toolchain() string
	// Samples returns the sample cases of the task.
	Samples() ([]judge.Sample, error)
	// SubmitURL is the page where the user submits.
	SubmitURL() (string, error)
	// Language is the language to pick on the submit page.
	Language() string
	// Submissions lists the user's recent submissions of the task.
	Submissions() ([]Submission, error)
}

var client = &http.Client{Timeout: 30 * time.Second}

func get(url string, header http.Header) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	if header != nil {
		req.Header = header
	}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, res.Status)
	}
	return string(body), nil
}
