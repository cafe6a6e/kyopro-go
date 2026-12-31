# kyopro-go

Go の競技プログラミング用ツール (`kp`) とライブラリです。macOS と Go 1.25 以上を前提にしています。

## 使い方

リポジトリ内で実行します。

```sh
go run ./cmd/kp --platform atcoder -c practice2 -t a            # サンプルのテストのみ
go run ./cmd/kp --platform atcoder -c practice2 -t a --submit   # テスト後に提出
```

| オプション | 内容 |
|---|---|
| `--platform` | `atcoder` または `codeforces` |
| `-c`, `--contest` | コンテスト ID (例: `abc100`) |
| `-t`, `--task` | 問題の記号 (例: `b`、typical90 は `e` または `005`) |
| `-f`, `--force` | テストが失敗しても提出する |
| `--submit` | 提出する |
| `--timeout` | サンプル 1 件の制限時間 (既定 `5s`) |

出力は単語単位の完全一致で比較します。正しい答えが複数ある問題 (スペシャルジャッジ) ではサンプルが WA になることがあるので、出力を確認して `--force` を付けてください。

解答は `solutions/{platform}/{contest}/{task}/main.go` に置きます。引数でファイルを指定することもできます。
`solutions/` は `sample.go` 以外 git 管理外です。

```sh
mkdir -p solutions/atcoder/practice2/a
cp solutions/sample.go solutions/atcoder/practice2/a/main.go
```

`kyopro-go/lib/...` を import している場合は、使っている宣言を展開した `main.submit.go` を作り、それをテスト・提出します。

`main.go` と `main.submit.go` は同じディレクトリで `main` が重複するため、エディタや `go vet ./...` はエラーを出します (`kp` の動作には影響しません)。
ライブラリとツールの確認は `go test ./cmd/... ./internal/... ./lib/...` を使ってください。
ジャッジでコンパイルできなくなるので、`main.submit.go` に `//go:build ignore` は付けないでください。

展開した各ファイルの先頭には、公開場所がコメントで入ります。

```go
// Source: https://github.com/OWNER/REPO/blob/<commit>/lib/dsu/dsu.go
// Committed: <commit timestamp>
```

生成 AI で書いたコードは事前に公開されている必要があるため、ライブラリはコンテストの前にコミットして push してください。
未コミット・未 push の場合、テストはできますが `--submit` は止まります (`--force` でも同じ)。

`main.submit.go` は提出前に手で直せます。直したファイルは上書きも削除もしません。それを使うには引数で指定します。

```sh
go run ./cmd/kp --platform atcoder -c practice2 -t a --submit solutions/atcoder/practice2/a/main.submit.go
```

作り直すときは `main.submit.go` を削除してください。

## 入力 (`lib/input`)

`var ( ... )` ブロックで、アルゴリズムの前に入力をまとめて宣言します。上から順に読み込みます。

```go
in := input.New(os.Stdin)
var (
	n     = in.Int()
	a     = in.Indexes(n) // 1-indexed の値を 0-indexed にする (Usize1)
	s     = in.String()
	grid  = in.Strings(n)
	edges = in.IndexMatrix(n-1, 2) // 辺のような 1-indexed の組
	qs    = in.Matrix(q, 3)        // 1 行に 3 個の整数が q 行
)
```

ほかに `Index`, `Float`, `Ints` があります。型が混ざる行は `input.Slice(n, 読み方の関数)` で読みます。

## ライブラリ

| パッケージ | 内容 |
|---|---|
| `lib/input` | 入力の読み込み |
| `lib/dsu` | Union Find |
| `lib/fenwick` | Fenwick Tree (1 点加算、区間和) |
| `lib/mathx` | 数学 (Floor Sum) |
| `lib/maxflow` | 最大流 (Dinic)、最小カット |
| `lib/mincostflow` | 最小費用流 |
| `lib/convolution` | 畳み込み (mod 998244353) |
| `lib/scc` | 強連結成分分解 |
| `lib/twosat` | 2-SAT |
| `lib/suffixarray` | 接尾辞配列 (SA-IS)、LCP 配列 |
| `lib/segtree` | セグメント木 (任意のモノイド) |
| `lib/lazysegtree` | 遅延セグメント木 |
| `lib/modint` | 剰余環の演算 (固定の法、実行時に決める法) |
| `lib/orderedset` | 順序付き集合、多重集合 (C++ の `set` / `multiset`) |

標準ライブラリでできることは自作しません。たとえば優先度付きキューは `container/heap` を使います。

## 提出

提出フォームは自動送信を防ぐ仕組み (Cloudflare Turnstile) で保護されているため、送信は手で行います。
`--submit` はコードをクリップボードにコピーして提出ページを開きます。貼り付けて Submit を押すと、結果を取得して表示します。

## 設定 (`.env`)

```
REVEL_SESSION=AtCoder にログインしたブラウザの REVEL_SESSION Cookie
CF_HANDLE=Codeforces のハンドル (結果の取得に使用)
```

## サンプルの取得

- 一度取得したサンプルは `solutions/{platform}/{contest}/{task}/samples/` の `N.in` / `N.out` を使います。手で追加しても構いません。
- AtCoder は問題ページから取得します。
- Codeforces は [Competitive Companion](https://github.com/jmerle/competitive-companion) で送ります。`kp` が待っている間に問題ページで拡張のボタンを押してください。
