# kyopro-go

Solve AtCoder and Codeforces problems in Go. The `kp` command and a set of libraries let you:

- test your solution against the sample cases,
- generate a single file to submit, with the libraries you use copied into it,
- open the submit page and see the verdict in your terminal.

**Pasting the code and pressing Submit is up to you.**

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

**1. Create the files** of the contest, then write your solution in the `main.go` of the task. Each `main.go` starts as a copy of the template `solutions/sample.go`.

```sh
go run ./cmd/kp new --platform atcoder -c practice2
```

```
created solutions/atcoder/practice2/a/main.go (1 samples)
created solutions/atcoder/practice2/b/main.go (1 samples)
...
```

Existing files are never overwritten. Before an AtCoder contest starts, the tasks are guessed from the point table, so run the command again after the start.

**2. Test it** against the samples.

```sh
go run ./cmd/kp --platform atcoder -c practice2 -t a
```

```
bundled: .../solutions/atcoder/practice2/a/submit/main.go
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

Git tracks the template but not your solutions.

## Libraries

Import `kyopro-go/lib/<name>`. `kp` copies what you use into `submit/main.go`.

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

Declare the input before your algorithm. The variables are read from top to bottom. Line breaks and spaces are treated the same.

```go
in := input.New(os.Stdin)
var (
	n = in.Int()
	a = in.Ints(n)
)
```

| Call | Reads | Type |
|---|---|---|
| `in.Int()` | an integer (64 bits) | `int` |
| `in.Index()` | a 1-indexed number as 0-indexed | `int` |
| `in.Float()` | a decimal number | `float64` |
| `in.String()` | a word | `string` |
| `in.Ints(n)` | `n` integers | `[]int` |
| `in.Indexes(n)` | `n` 1-indexed numbers | `[]int` |
| `in.Strings(n)` | `n` words | `[]string` |
| `in.Matrix(h, w)` | `h` rows of `w` integers | `[][]int` |
| `in.IndexMatrix(h, w)` | `h` rows of `w` 1-indexed numbers | `[][]int` |
| `input.Slice(n, read)` | `n` values, each read by `read` | a slice |

### Weighted edges

`N M`, then `M` lines of `u v cost`, where `u` and `v` are 1-indexed.

```go
type edge struct{ u, v, cost int } // int is 64 bits

in := input.New(os.Stdin)
var (
	n     = in.Int()
	m     = in.Int()
	edges = input.Slice(m, func() edge {
		return edge{in.Index(), in.Index(), in.Int()}
	})
)
```

Without costs, `in.IndexMatrix(m, 2)` is enough.

### Maze

`H W`, the start, the goal, then `H` rows such as `.#..`.

```go
in := input.New(os.Stdin)
var (
	h, w   = in.Int(), in.Int()
	sy, sx = in.Index(), in.Index()
	gy, gx = in.Index(), in.Index()
	maze   = in.Strings(h) // maze[y][x] == '#' is a wall
)
```

To change cells, copy a row with `[]byte(maze[y])`.

### Rows of different lengths

`N`, then `N` lines of `k a_1 ... a_k`.

```go
in := input.New(os.Stdin)
var (
	n    = in.Int()
	rows = input.Slice(n, func() []int { return in.Ints(in.Int()) })
)
```

### Queries of different types

Read them in the loop: `0 p x` or `1 l r`.

```go
for range q {
	switch in.Int() {
	case 0:
		p, x := in.Int(), in.Int()
		// ...
	case 1:
		l, r := in.Int(), in.Int()
		// ...
	}
}
```

## Troubleshooting

| Problem | What to do |
|---|---|
| A sample is WA but your answer is also valid | The problem accepts several answers. Check the output, then add `--force`. |
| `--submit` says a file is not published | Commit and push that library. Submitted code links to its public source. |
| `cannot use the clipboard` | Copy the file shown in the message yourself. On Linux, install `wl-copy`, `xclip` or `xsel`. |
| No verdict appears, or `not logged in` | Update `REVEL_SESSION` in `.env`. |
| `timed out waiting for the result` | Run the command again and press Submit within 10 minutes. |
| `submit/main.go was edited by hand` | To use your edit, give it as the `file` argument ([Options](#options)). To regenerate it, delete it. |
| `cannot get samples` | Add them by hand as `samples/1.in` and `samples/1.out` next to `main.go`. |

## Codeforces

Codeforces does not let `kp` download samples. Install [Competitive Companion](https://github.com/jmerle/competitive-companion) in your browser. When `kp` is waiting, open the problem page and click the extension.

```sh
go run ./cmd/kp --platform codeforces -c 4 -t a
```

## Options

In the usage lines, options in `[ ]` can be left out.

### Test and submit

```
go run ./cmd/kp --platform PLATFORM -c CONTEST -t TASK [--submit] [-f] [--timeout TIME] [file]
```

| Option | Required | Meaning |
|---|---|---|
| `--platform` | o | `atcoder` or `codeforces` |
| `-c`, `--contest` | o | contest ID, such as `abc100` |
| `-t`, `--task` | o | task letter, such as `b`. For typical90, `e` or `005`. |
| `--submit` | | submit after testing |
| `-f`, `--force` | | submit even if a test fails |
| `--timeout` | | time limit for each sample (default `5s`) |
| `file` | | source file to use instead of `main.go` |

### Start a contest

```
go run ./cmd/kp new --platform PLATFORM -c CONTEST [-t TASKS]
```

| Option | Required | Meaning |
|---|---|---|
| `--platform` | o | `atcoder` or `codeforces` |
| `-c`, `--contest` | o | contest ID, such as `abc100` |
| `-t`, `--task` | | tasks separated by commas, such as `a,b` (default: all tasks). Needed when the tasks cannot be found, as on Codeforces before the start. |

---

To change the tool or the libraries, see [DEVELOPMENT.md](DEVELOPMENT.md).
