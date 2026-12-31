package platform

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"kyopro-go/internal/judge"
)

const atcoderBase = "https://atcoder.jp"

// AtCoder accesses one task of an AtCoder contest.
type AtCoder struct {
	Contest, Task string
	Session       string // REVEL_SESSION cookie

	screenName  string
	screenNames map[string]string // task letter to screen name, once listed
}

func (a *AtCoder) Toolchain() string { return "go1.25.1" }
func (a *AtCoder) Language() string  { return "Go (go 1.25.1)" }

func (a *AtCoder) get(path string) (string, error) {
	h := http.Header{}
	if a.Session != "" {
		h.Set("Cookie", "REVEL_SESSION="+a.Session)
	}
	return get(atcoderBase+path, h)
}

// taskScreenName resolves a task letter such as "b". The ID in the URL cannot
// be derived from the contest name, so it is read from the task list.
func (a *AtCoder) taskScreenName() (string, error) {
	if a.screenName != "" {
		return a.screenName, nil
	}
	page, err := a.get("/contests/" + a.Contest + "/tasks")
	if err != nil {
		return "", err
	}
	name, ok := parseTasks(page)[strings.ToLower(a.Task)]
	if !ok {
		return "", fmt.Errorf("task %q not found in %s", a.Task, a.Contest)
	}
	a.screenName = name
	return name, nil
}

var taskLink = regexp.MustCompile(`<a href="/contests/[^/"]+/tasks/([^"/?]+)">([^<]*)</a>`)

// Tasks lists the task letters of the contest in order.
func (a *AtCoder) Tasks() ([]string, error) {
	page, err := a.get("/contests/" + a.Contest + "/tasks")
	if err != nil {
		return nil, err
	}
	a.screenNames = parseTasks(page)
	letters := parseLetters(page)
	if len(letters) == 0 {
		return nil, errors.New("no tasks found")
	}
	return letters, nil
}

// SamplesOf returns the sample cases of another task of the contest. Tasks must
// have been called.
func (a *AtCoder) SamplesOf(task string) ([]judge.Sample, error) {
	name, ok := a.screenNames[strings.ToLower(task)]
	if !ok {
		return nil, fmt.Errorf("task %q not found in %s", task, a.Contest)
	}
	one := &AtCoder{Contest: a.Contest, Task: task, Session: a.Session, screenName: name}
	return one.Samples()
}

// parseLetters returns the letter of each task in the order of the list.
func parseLetters(page string) []string {
	var letters []string
	seen := map[string]bool{}
	for _, m := range taskLink.FindAllStringSubmatch(page, -1) {
		if name := m[1]; !seen[name] {
			seen[name] = true
			letters = append(letters, strings.ToLower(m[2]))
		}
	}
	return letters
}

// PlannedTasks reads the task letters from the point table of the contest top
// page, which is public before the contest starts. The table can be
// provisional, and some contests have none.
func (a *AtCoder) PlannedTasks() ([]string, error) {
	page, err := a.get("/contests/" + a.Contest)
	if err != nil {
		return nil, err
	}
	letters := parsePointTable(page)
	if len(letters) == 0 {
		return nil, errors.New("the contest page has no point table")
	}
	return letters, nil
}

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlTable   = regexp.MustCompile(`(?s)<table.*?</table>`)
	tableCell   = regexp.MustCompile(`(?s)<t[hd][^>]*>(.*?)</t[hd]>`)
	htmlTag     = regexp.MustCompile(`<[^>]*>`)
	taskLetter  = regexp.MustCompile(`^(?:[A-Z]|Ex)$`)
)

// parsePointTable returns the task letters of the tables headed "問題" or
// "Task". The letters are in a column or in a row, and appear once for each
// language.
func parsePointTable(page string) []string {
	var letters []string
	seen := map[string]bool{}
	for _, table := range htmlTable.FindAllString(htmlComment.ReplaceAllString(page, ""), -1) {
		for i, m := range tableCell.FindAllStringSubmatch(table, -1) {
			text := strings.TrimSpace(htmlTag.ReplaceAllString(m[1], ""))
			if i == 0 && text != "問題" && text != "Task" {
				break
			}
			if letter := strings.ToLower(text); taskLetter.MatchString(text) && !seen[letter] {
				seen[letter] = true
				letters = append(letters, letter)
			}
		}
	}
	return letters
}

// parseTasks maps task letters to screen names. The first link of a task in the
// list is its letter, which is a number such as "005" in some contests. The end
// of the screen name, such as "e" of "typical90_e", works too.
func parseTasks(page string) map[string]string {
	tasks, suffixes, seen := map[string]string{}, map[string]string{}, map[string]bool{}
	for _, m := range taskLink.FindAllStringSubmatch(page, -1) {
		name, label := m[1], m[2]
		if seen[name] {
			continue
		}
		seen[name] = true
		tasks[strings.ToLower(label)] = name
		if i := strings.LastIndex(name, "_"); i >= 0 {
			suffixes[strings.ToLower(name[i+1:])] = name
		}
	}
	// A letter in the list wins over the same ending of another screen name.
	for suffix, name := range suffixes {
		if _, ok := tasks[suffix]; !ok {
			tasks[suffix] = name
		}
	}
	return tasks
}

func (a *AtCoder) Samples() ([]judge.Sample, error) {
	name, err := a.taskScreenName()
	if err != nil {
		return nil, err
	}
	page, err := a.get("/contests/" + a.Contest + "/tasks/" + name + "?lang=ja")
	if err != nil {
		return nil, err
	}
	return parseAtCoderSamples(page)
}

var (
	sampleIn  = regexp.MustCompile(`(?s)<h3>入力例\s*(\d*)\s*</h3>\s*<pre[^>]*>(.*?)</pre>`)
	sampleOut = regexp.MustCompile(`(?s)<h3>出力例\s*(\d*)\s*</h3>\s*<pre[^>]*>(.*?)</pre>`)
)

func parseAtCoderSamples(page string) ([]judge.Sample, error) {
	ins, outs := sampleIn.FindAllStringSubmatch(page, -1), sampleOut.FindAllStringSubmatch(page, -1)
	if len(ins) == 0 || len(ins) != len(outs) {
		return nil, errors.New("samples not found on the task page")
	}
	text := func(s string) string {
		return strings.ReplaceAll(html.UnescapeString(s), "\r\n", "\n")
	}
	samples := make([]judge.Sample, len(ins))
	for i := range ins {
		samples[i] = judge.Sample{Name: strconv.Itoa(i + 1), In: text(ins[i][2]), Out: text(outs[i][2])}
	}
	return samples, nil
}

func (a *AtCoder) SubmitURL() (string, error) {
	name, err := a.taskScreenName()
	if err != nil {
		return "", err
	}
	return atcoderBase + "/contests/" + a.Contest + "/submit?taskScreenName=" + name, nil
}

func (a *AtCoder) Submissions() ([]Submission, error) {
	if a.Session == "" {
		return nil, errors.New("REVEL_SESSION is not set in .env")
	}
	name, err := a.taskScreenName()
	if err != nil {
		return nil, err
	}
	page, err := a.get("/contests/" + a.Contest + "/submissions/me?f.Task=" + name)
	if err != nil {
		return nil, err
	}
	// An anonymous request is redirected to the login page.
	if !strings.Contains(page, `action="/logout`) {
		return nil, errors.New("not logged in: update REVEL_SESSION in .env")
	}
	return parseAtCoderSubmissions(page, a.Contest, name), nil
}

var (
	row    = regexp.MustCompile(`(?s)<tr>.*?</tr>`)
	dataID = regexp.MustCompile(`data-id="(\d+)"`)
	label  = regexp.MustCompile(`(?s)<span class=['"]label [^>]*>([^<]*)</span>`)
	usage  = regexp.MustCompile(`>\s*(\d+ (?:ms|KiB|KB))\s*<`)
	final  = map[string]bool{"AC": true, "WA": true, "TLE": true, "MLE": true, "RE": true,
		"CE": true, "OLE": true, "IE": true, "QLE": true}
)

func parseAtCoderSubmissions(page, contest, task string) []Submission {
	var subs []Submission
	for _, r := range row.FindAllString(page, -1) {
		id, verdict := dataID.FindStringSubmatch(r), label.FindStringSubmatch(r)
		if id == nil || verdict == nil || !strings.Contains(r, `/tasks/`+task+`"`) {
			continue
		}
		n, err := strconv.ParseInt(id[1], 10, 64)
		if err != nil {
			continue
		}
		var detail []string
		for _, u := range usage.FindAllStringSubmatch(r, -1) {
			detail = append(detail, u[1])
		}
		v := strings.TrimSpace(verdict[1])
		subs = append(subs, Submission{
			ID: n, Verdict: v, Detail: strings.Join(detail, ", "),
			// While judging, the label reads "WJ", "3/20" or "3/20 WA".
			Final: final[v], Accepted: v == "AC",
			URL: fmt.Sprintf("%s/contests/%s/submissions/%d", atcoderBase, contest, n),
		})
	}
	return subs
}
