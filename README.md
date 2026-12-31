# kyopro-go

Solve AtCoder and Codeforces problems in Go. The `kp` command and a set of libraries let you:

- test your solution against the sample cases,
- generate a single file to submit, with the libraries you use copied into it,
- open the submit page and see the verdict in your terminal.

**Pasting the code and pressing Submit is up to you.** The judges protect their submit forms against automation.

It runs on macOS, Linux and Windows.

## Setup

You need:

- Go 1.25 or later ([installation](https://go.dev/doc/install))
- Git
- on Linux, `wl-copy`, `xclip` or `xsel` to copy code to the clipboard

1. Clone the repository.

   ```sh
   git clone https://github.com/cafe6a6e/kyopro-go.git
   cd kyopro-go
   ```

2. Create a file named `.env` in the repository root. Git ignores it.

   ```
   REVEL_SESSION=your AtCoder session cookie
   CF_HANDLE=your Codeforces handle
   ```

   To get the AtCoder cookie, log in to <https://atcoder.jp> in Chrome, open the developer tools, go to **Application → Cookies → https://atcoder.jp** and copy the value of `REVEL_SESSION`.

   The cookie gives access to your account. Do not share it.

Run all commands below in the repository.

## Solve and submit

The example is [practice2 A](https://atcoder.jp/contests/practice2/tasks/practice2_a).

**1. Create the files** of the contest, then write your solution in the `main.go` of the task.

```sh
go run ./cmd/kp new --platform atcoder -c practice2
```

```
created solutions/atcoder/practice2/a/main.go (1 samples)
created solutions/atcoder/practice2/b/main.go (1 samples)
...
```

**2. Test it** against the samples.

```sh
go run ./cmd/kp --platform atcoder -c practice2 -t a
```

```
bundled: .../solutions/atcoder/practice2/a/main.submit.go
1: AC (279 ms)
1/1 passed
```

**3. Submit it.**

```sh
go run ./cmd/kp --platform atcoder -c practice2 -t a --submit
```

The code is copied to your clipboard and the submit page opens. Within 10 minutes:

1. paste the code,
2. choose **Go (go 1.25.1)** on AtCoder,
3. press **Submit**.

The verdict appears in the terminal.

```
WJ
AC
AC  60 ms, 14512 KiB
https://atcoder.jp/contests/practice2/submissions/...
```

Your solutions are not tracked by Git. Only the template, `solutions/sample.go`, is.

## Start a contest

`kp new` creates `solutions/{platform}/{contest}/{task}/main.go` from the template `solutions/sample.go`. Existing files are never overwritten.

```sh
go run ./cmd/kp new --platform atcoder -c abc100          # all tasks
go run ./cmd/kp new --platform atcoder -c abc100 -t a,b   # some tasks
```

Before a contest starts, AtCoder tasks are guessed from the point table, so run it again after the start. On Codeforces, give the tasks with `-t`.

## Libraries

Import `kyopro-go/lib/<name>`. `kp` copies what you use into `main.submit.go`.

| You want to | Package | Main calls |
|---|---|---|
| read input | `input` | `in := input.New(os.Stdin)`, `in.Int()` |
| merge groups, check connectivity | `dsu` | `d := dsu.New(n)`, `d.Merge(a, b)`, `d.Same(a, b)` |
| add to elements, sum ranges | `fenwick` | `t := fenwick.New[int](n)`, `t.Add(p, x)`, `t.Sum(l, r)`. For `modint` values, `fenwick.NewGroup[mint](n)` |
| query ranges (min, max, ...), update elements | `segtree` | `t := segtree.From(a, op, e)`, `t.Set(p, x)`, `t.Prod(l, r)` |
| query and update ranges | `lazysegtree` | `t := lazysegtree.From(a, monoid)`, `t.ApplyRange(l, r, f)` |
| keep values sorted (`set`, `multiset`) | `orderedset` | `s := orderedset.New[int]()`, `s.Add(x)`, `s.Ceil(x)` |
| compute modulo a number | `modint` | `x := modint.New[modint.M998244353](v)`, `x.Mul(y)` |
| multiply polynomials (mod 998244353) | `convolution` | `convolution.Convolve(a, b)` |
| sum `floor((a*i+b)/m)`, power or inverse modulo any number | `mathx` | `mathx.FloorSum(n, m, a, b)`, `mathx.PowMod(x, n, m)`, `mathx.InvMod(x, m)` |
| find a maximum flow or minimum cut | `maxflow` | `g := maxflow.New(n)`, `g.AddEdge(u, v, cap)`, `g.Flow(s, t)` |
| find a minimum cost flow | `mincostflow` | `g := mincostflow.New(n)`, `g.AddEdge(u, v, cap, cost)`, `g.Flow(s, t)` |
| find strongly connected components | `scc` | `g := scc.New(n)`, `g.AddEdge(u, v)`, `g.SCC()` |
| solve 2-SAT | `twosat` | `s := twosat.New(n)`, `s.AddClause(i, f, j, g)`, `s.Solve()` |
| sort suffixes, compare substrings | `suffixarray` | `sa := suffixarray.New(s)`, `suffixarray.LCP(s, sa)` |

Ranges are half-open: `[l, r)`. To read about a package, run `go doc ./lib/segtree`.

For a priority queue, use `container/heap` from the standard library.

## Reading input

Declare the input before your algorithm. The variables are read from top to bottom.

```go
in := input.New(os.Stdin)
var (
	n     = in.Int()
	m     = in.Int()
	a     = in.Ints(n)
	edges = in.IndexMatrix(m, 2) // 1-indexed pairs, converted to 0-indexed
)
```

| Rust `input!` | Go |
|---|---|
| `x: i64` | `in.Int()` |
| `x: Usize1` | `in.Index()` |
| `x: f64` | `in.Float()` |
| `s: Chars` | `in.String()` |
| `a: [i64; n]` | `in.Ints(n)` |
| `a: [Usize1; n]` | `in.Indexes(n)` |
| `grid: [Chars; h]` | `in.Strings(h)` |
| `q: [[i64; w]; h]` | `in.Matrix(h, w)` |
| `e: [[Usize1; w]; h]` | `in.IndexMatrix(h, w)` |

For rows of mixed types, use `input.Slice(n, read)`, where `read` is a function that reads one row.

## Troubleshooting

| Problem | What to do |
|---|---|
| A sample is WA but your answer is also valid | The problem accepts several answers. Check the output, then add `--force`. |
| `--submit` says a file is not published | Commit and push that library. Submitted code links to its public source. |
| `cannot use the clipboard` | Copy the file shown in the message yourself. On Linux, install `wl-copy`, `xclip` or `xsel`. |
| No verdict appears, or `not logged in` | Update `REVEL_SESSION` in `.env`. |
| `timed out waiting for the result` | Run the command again and press Submit within 10 minutes. |
| Your editor reports `main redeclared` | This is expected: `main.go` and `main.submit.go` share a directory. `kp` is not affected. |
| `main.submit.go was edited by hand` | To use your edit, give the file as an argument (below). To regenerate it, delete it. |
| `cannot get samples` | Add them by hand as `samples/1.in` and `samples/1.out` next to `main.go`. |

To submit an edited file:

```sh
go run ./cmd/kp --platform atcoder -c practice2 -t a --submit solutions/atcoder/practice2/a/main.submit.go
```

## Codeforces

Codeforces does not let `kp` download samples. Install [Competitive Companion](https://github.com/jmerle/competitive-companion) in your browser. When `kp` is waiting, open the problem page and click the extension.

```sh
go run ./cmd/kp --platform codeforces -c 4 -t a
```

## Options

```
go run ./cmd/kp --platform PLATFORM -c CONTEST -t TASK [options] [file]
```

| Option | Meaning |
|---|---|
| `--platform` | `atcoder` or `codeforces` |
| `-c`, `--contest` | contest ID, such as `abc100` |
| `-t`, `--task` | task letter, such as `b`. For typical90, `e` or `005`. |
| `--submit` | submit after testing |
| `-f`, `--force` | submit even if a test fails |
| `--timeout` | time limit for each sample (default `5s`) |
| `file` | source file to use instead of `main.go` |

---

To change the tool or the libraries, see [DEVELOPMENT.md](DEVELOPMENT.md).
