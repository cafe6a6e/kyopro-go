package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kyopro-go/internal/judge"
)

const codeforcesBase = "https://codeforces.com"

// Competitive Companion sends parsed problems to this address.
const companionAddr = "127.0.0.1:10043"

// Codeforces accesses one problem of a Codeforces contest.
type Codeforces struct {
	Contest, Task string
	Handle        string
}

func (c *Codeforces) Toolchain() string { return "" }
func (c *Codeforces) Language() string  { return "Go" }

// Samples waits for Competitive Companion, because Codeforces rejects
// plain HTTP requests for its problem pages.
func (c *Codeforces) Samples() ([]judge.Sample, error) {
	listener, err := net.Listen("tcp", companionAddr)
	if err != nil {
		return nil, err
	}
	fmt.Printf("Open %s/contest/%s/problem/%s and click Competitive Companion (waiting 2 min)...\n",
		codeforcesBase, c.Contest, strings.ToUpper(c.Task))

	received := make(chan []judge.Sample, 1)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p companionProblem
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<22)).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !c.matches(p.URL) {
			fmt.Println("ignored another problem:", p.URL)
			return
		}
		var samples []judge.Sample
		for i, t := range p.Tests {
			samples = append(samples, judge.Sample{Name: strconv.Itoa(i + 1), In: t.Input, Out: t.Output})
		}
		select {
		case received <- samples:
		default:
		}
	})}
	go server.Serve(listener)
	defer server.Shutdown(context.Background())

	select {
	case s := <-received:
		return s, nil
	case <-time.After(2 * time.Minute):
		return nil, errors.New("no samples received")
	}
}

// Tasks lists the problem letters of the contest in order. The API accepts
// anonymous requests only without further parameters.
func (c *Codeforces) Tasks() ([]string, error) {
	body, err := get(codeforcesBase+"/api/contest.standings?contestId="+url.QueryEscape(c.Contest), nil)
	if err != nil {
		return nil, err
	}
	return parseProblems([]byte(body))
}

func parseProblems(body []byte) ([]string, error) {
	var res struct {
		Status, Comment string
		Result          struct{ Problems []struct{ Index string } }
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	if res.Status != "OK" {
		return nil, fmt.Errorf("codeforces API: %s", res.Comment)
	}
	var letters []string
	for _, p := range res.Result.Problems {
		letters = append(letters, strings.ToLower(p.Index))
	}
	if len(letters) == 0 {
		return nil, errors.New("no problems found")
	}
	return letters, nil
}

type companionProblem struct {
	URL   string `json:"url"`
	Tests []struct {
		Input  string `json:"input"`
		Output string `json:"output"`
	} `json:"tests"`
}

var problemPath = regexp.MustCompile(`^/(?:contest|gym)/(\d+)/problem/(\w+)$|^/problemset/problem/(\d+)/(\w+)$`)

func (c *Codeforces) matches(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	m := problemPath.FindStringSubmatch(u.Path)
	return m != nil && m[1]+m[3] == c.Contest && strings.EqualFold(m[2]+m[4], c.Task)
}

func (c *Codeforces) SubmitURL() (string, error) {
	return fmt.Sprintf("%s/contest/%s/submit/%s", codeforcesBase, c.Contest, strings.ToUpper(c.Task)), nil
}

func (c *Codeforces) Submissions() ([]Submission, error) {
	if c.Handle == "" {
		return nil, errors.New("CF_HANDLE is not set in .env")
	}
	body, err := get(codeforcesBase+"/api/user.status?from=1&count=20&handle="+url.QueryEscape(c.Handle), nil)
	if err != nil {
		return nil, err
	}
	return c.parseStatus([]byte(body))
}

func (c *Codeforces) parseStatus(body []byte) ([]Submission, error) {
	var res struct {
		Status, Comment string
		Result          []struct {
			ID        int64
			ContestID int
			Problem   struct{ Index string }
			Verdict   string
			Passed    int `json:"passedTestCount"`
			Millis    int `json:"timeConsumedMillis"`
			Bytes     int `json:"memoryConsumedBytes"`
		}
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	if res.Status != "OK" {
		return nil, fmt.Errorf("codeforces API: %s", res.Comment)
	}
	var subs []Submission
	for _, r := range res.Result {
		if strconv.Itoa(r.ContestID) != c.Contest || !strings.EqualFold(r.Problem.Index, c.Task) {
			continue
		}
		s := Submission{
			ID: r.ID, Verdict: r.Verdict,
			Detail:   fmt.Sprintf("%d tests passed, %d ms, %d KiB", r.Passed, r.Millis, r.Bytes/1024),
			Final:    r.Verdict != "" && r.Verdict != "TESTING",
			Accepted: r.Verdict == "OK",
			URL:      fmt.Sprintf("%s/contest/%s/submission/%d", codeforcesBase, c.Contest, r.ID),
		}
		if s.Verdict == "" {
			s.Verdict = "IN QUEUE"
		}
		subs = append(subs, s)
	}
	return subs, nil
}
