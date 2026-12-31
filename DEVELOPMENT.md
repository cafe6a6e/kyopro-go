# Development

This document is for changing `kp` or the libraries. To use them, see [README.md](README.md).

## Layout

| Path | Contents |
|---|---|
| `cmd/kp` | command line, `.env`, the submit flow; `new.go` creates the files of a contest, `system.go` has the OS specific commands |
| `internal/bundle` | copies library code into a solution |
| `internal/judge` | builds a solution and runs the samples |
| `internal/platform` | AtCoder and Codeforces: samples, submit URL, results |
| `lib/` | libraries for solutions |
| `solutions/` | your solutions (only `sample.go`, the template of `kp new`, is tracked) |

## Testing

```sh
go test ./cmd/... ./internal/... ./lib/...
go vet ./cmd/... ./internal/... ./lib/...
```

These leave out `solutions/`, where an unfinished solution may not compile.

Test a library against a brute force solution on random inputs, as the existing tests do.

## Adding a library

1. Check the standard library first. **Do not write what it already provides**, such as a priority queue (`container/heap`) or binary search (`slices`, `sort`).
2. Use [AtCoder Library](https://github.com/atcoder/ac-library/tree/master/atcoder) as the reference where it has the algorithm, and link to the source in the package comment.
3. Write `lib/<name>/<name>.go` with tests. Import only the standard library and other `lib/` packages.
4. Add it to the table in `README.md`.
5. Try it on a real problem.
6. Commit and push **before the contest**. See below.

## Publishing rule

Code written with generative AI must be public before it is used in a contest. The bundler puts the location of each library file above its code:

```go
// Source: https://github.com/OWNER/REPO/blob/<commit>/lib/dsu/dsu.go
// Committed: <commit timestamp>
```

- `<commit>` is the last commit that changed the file.
- `kp --submit` stops if a file is uncommitted, modified, or its URL cannot be opened without logging in. `--force` does not skip this check.
- The timestamp is that of the commit, not of the push.

## How bundling works

- If a solution imports `kyopro-go/lib/...`, `kp` writes `submit/<name>.go`, in a directory of its own so that editors do not see `main` twice. Otherwise it submits the source as it is.
- Only the declarations in use are copied. All methods of a used type are included.
- Names get the package as a prefix (`dsu.New` becomes `dsu_New`), and the needed standard imports are added.
- A checksum of each generated file is kept in the user cache directory. A file that does not match it counts as edited by hand, and is not overwritten or removed.
- Generated files must not have `//go:build ignore`. A judge builds the directory, so the tag would exclude the only file and cause a compile error.
- Samples are tested the same way as a judge builds: the file alone in a new module. Third-party packages are therefore not available. For AtCoder, Go 1.25.1 is used and downloaded if needed.

## Why submitting is manual

The submit forms are protected against automation (Cloudflare Turnstile on AtCoder). `kp` does not try to get around this. It only reads pages and results: AtCoder with your session cookie, Codeforces through its public API.
