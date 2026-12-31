package platform

import "testing"

func TestParseAtCoder(t *testing.T) {
	tasks := parseTasks(`<td><a href="/contests/abc100/tasks/abc100_b">B</a></td><td><a href="/contests/abc100/tasks/abc100_b">Ringo's Favorite Numbers</a></td>`)
	if len(tasks) != 1 || tasks["b"] != "abc100_b" {
		t.Fatal(tasks)
	}

	// Numbered tasks can be named by number or by the end of the screen name. A
	// letter in the list wins over such an ending.
	tasks = parseTasks(`<a href="/contests/typical90/tasks/typical90_e">005</a><a href="/contests/typical90/tasks/typical90_e">Sum</a>` +
		`<a href="/contests/arc/tasks/arc_a">C</a><a href="/contests/arc/tasks/abc_c">A</a>`)
	if tasks["005"] != "typical90_e" || tasks["e"] != "typical90_e" || tasks["c"] != "arc_a" || tasks["a"] != "abc_c" {
		t.Fatal(tasks)
	}

	samples, err := parseAtCoderSamples("<h3>入力例 1</h3><pre>1 &lt; 2\r\n</pre><h3>出力例 1</h3><pre>Yes\r\n</pre>")
	if err != nil || len(samples) != 1 || samples[0].In != "1 < 2\n" || samples[0].Out != "Yes\n" {
		t.Fatal(samples, err)
	}

	row := func(id, verdict string) string {
		return `<tr><td><a href="/contests/c/tasks/c_a">A</a></td><td data-id="` + id + `">0</td>` +
			`<td><span class='label label-default' title="x">` + verdict + `</span></td><td class='text-right'>47 ms</td></tr>`
	}
	subs := parseAtCoderSubmissions(row("2", "3/20 WA")+row("1", "AC"), "c", "c_a")
	if len(subs) != 2 || subs[0].Final || !subs[1].Accepted || subs[1].Detail != "47 ms" {
		t.Fatalf("%+v", subs)
	}
}

func TestCodeforces(t *testing.T) {
	c := &Codeforces{Contest: "4", Task: "a"}
	subs, err := c.parseStatus([]byte(`{"status":"OK","result":[
		{"id":2,"contestId":4,"problem":{"index":"A"},"verdict":"TESTING"},
		{"id":1,"contestId":4,"problem":{"index":"A"},"verdict":"OK"},
		{"id":3,"contestId":5,"problem":{"index":"A"},"verdict":"OK"}]}`))
	if err != nil || len(subs) != 2 || subs[0].Final || !subs[1].Accepted {
		t.Fatal(subs, err)
	}
	if !c.matches("https://codeforces.com/problemset/problem/4/A") || c.matches("https://codeforces.com/contest/4/problem/B") {
		t.Fatal("matches")
	}
}
