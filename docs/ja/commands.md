# コマンド

[English](../commands.md) | 日本語 · [README](../../README_ja.md)

| command | 説明 |
|---|---|
| `scan --root DIR [--reset] [--fail-on warn]` | フルスキャン → ルール評価 → 検出結果を出力（`--fail-on` を付けると Findings があれば exit 1。[CI](#ci) を参照） |
| `watch --root DIR [--no-lsp] [--no-ui]` | scan 後、fsnotify で監視して差分更新（tree-sitter → LSP で CALLS/REFERENCES を追加） |
| `check --root DIR [--fail-on warn]` | 投入済みグラフに対してルール評価だけ実行 |
| `impact [file[:lines]...] [--base BRANCH] [--depth 2] [--json]` | 変更が及ぶ範囲を出す。変更行が触れる宣言、別ファイルからの呼び出し元、変更ファイルに依存するファイル、実行すべきテスト（[変更の影響範囲](#変更の影響範囲) を参照） |
| `serve --root DIR [--addr 127.0.0.1:7777]` | 投入済みグラフをブラウザ UI で表示（監視なし、CLAUDE.md は更新しない） |
| `mcp --root DIR` | ブラウザ UI を [MCP App](ui.md#mcp-app) として表示し、エージェントがグラフを問い合わせられる stdio の MCP サーバー（`change_impact`・`list_findings`。投入済みグラフを読む、CLAUDE.md は更新しない） |
| `init --root DIR [--dry-run]` | Python のファイルがあり、バージョンを固定するファイルを持つディレクトリごとに、`.depgraph.yml` へ `languages` 設定を追加する（ファイル同士が食い違う場合は端末なら尋ねる。[フレームワーク](configuration.md#フレームワークレイヤーに外部パッケージ)参照） |
| `parse --root DIR [files...]` | Neo4j なしで tree-sitter の解析結果を JSON（1 行 1 ファイル）で出力（デバッグ用） |
| `hook <session-start\|prompt>` | Claude Code / Codex の hook。Findings を追加文脈として出力（読むだけ、常に exit 0） |
| `codex install-hooks [--repo\|--to FILE] [--print] [--remove]` | プラグインの Codex 用 hook を Codex の `hooks.json` に写す（[Codex プラグイン](agents.md#codex-プラグイン) を参照） |
| `gate [files...] [--fail-on warn]` | 品質ゲートのチェック（[claude-hook-gate](agents.md#品質ゲートclaude-hook-gate)）。変更ファイルを反映し、セッションで増えた Findings があれば exit 1 |
| `projects list` / `projects rm <key>` / `projects prune [--dry-run]` | DB 内のプロジェクトの一覧・削除 |
| `store ls` / `store down` / `store rm [<key>...] [--all]` | depgraph が管理する Neo4j コンテナとデータボリュームの一覧・停止・削除（container プロバイダー） |
| `schema` | `.depgraph.yml` の JSON Schema を出力（[設定](configuration.md) 参照） |
| `version` / `--version` | バージョンを表示（`version` はコミット・ビルド日時・Go ツールチェーンも表示） |

フラグ（`depgraph <command> --help` で一覧）:

| flag | 対象 | 既定値 |
|---|---|---|
| `--root` | 全コマンド | `.` |
| `--project` | 全コマンド | `<root>/.depgraph.yml` の `project`、無ければ `--root` のディレクトリ名（linked worktree では `@<worktree 名>` を付加） |
| `--exclude` | 全コマンド | なし（カンマ区切りの除外パターン） |
| `--ignore-file` | 全コマンド | `.depgraphignore`（`--root` 基準、空で無効） |
| `--neo4j` / `--user` / `--pass` / `--db` | scan / check / impact / watch / serve / mcp / hook / gate / projects | 外部 Neo4j: `$NEO4J_URI` / `$NEO4J_USER` / `$NEO4J_PASSWORD` / `$NEO4J_DATABASE`（URI 未設定時は depgraph が Neo4j を用意。ユーザー / パスワード / DB の未設定時 `neo4j` / `depgraph123` / `neo4j`） |
| `--neo4j-provider` | scan / check / impact / watch / serve / mcp / hook / gate / projects | `$DEPGRAPH_NEO4J_PROVIDER`、なければ `store.provider`、なければ URI があれば external、なければ container |
| `--container-cli` | scan / check / impact / watch / serve / mcp / hook / gate / projects / store | `$DEPGRAPH_CONTAINER_CLI`、なければ `store.containerCli`、なければ docker / podman / nerdctl で最初に応答したもの |
| `--persist` | scan / check / impact / watch / serve / mcp | `store.persist`、なければ false（エフェメラル） |
| `--claude-md` | scan / check / watch | `$DEPGRAPH_CLAUDE_MD`、なければ無し。`<!-- depgraph:start -->` 区間を検出結果で最新に保つファイル（`--root` 基準。例: `CLAUDE.md`）。既定では無効です。検出結果はフックがエージェントに渡しており、`CLAUDE.md` に書くと毎回のプロンプトのコンテキストに入り続けるためです |
| `--reset` | scan / watch | false（スキャン前にこのプロジェクトのデータを消去。他のプロジェクトは残る） |
| `--workers` | parse / scan / watch | `0`（フルスキャンで並列に解析するファイル数。0 は GOMAXPROCS。出力順はこの値に依存しない） |
| `--addr` | watch / serve | `$DEPGRAPH_ADDR` または `127.0.0.1:7777` |
| `--debounce` | watch | `400ms` |
| `--no-ui` / `--no-lsp` | watch | false |
| `--timeout` / `--debug` / `--format` | hook | `3s` / false / `json`（`text`: 文脈そのものを出力。claude-hook-gate の `session_start` 用） |
| `--fail-on` | scan / check | なし（`error` / `warn` / `info` 以上の Findings があれば exit 1） |
| `--fail-on` / `--timeout` | gate | `warn` / `60s` |
| `--base` / `--depth` / `--limit` / `--json` | impact | なし（ワークツリーと HEAD の差分） / `2` / `50` / false |
| `--plugin-root` / `--to` / `--repo` / `--print` / `--remove` | codex install-hooks | `$PLUGIN_ROOT`、`$CLAUDE_PLUGIN_ROOT` か `.` / `$CODEX_HOME/hooks.json` / false / false / false |

## パスの除外: `.depgraphignore`

1 行 1 パターン、`#` でコメント。`/` を含まないパターンはあらゆる深さのファイル名・ディレクトリ名に一致します
（`*.gen.go`、`tmp*`）。`/` を含むとルートからのパスです（`internal/ent`、`internal/**/testdata`）。先頭の `/` はルート
に固定します。除外されたパスはスキャンされません。

次のディレクトリ名は、どの深さでも常にスキップされます: `.git`、`node_modules`、`vendor`、`dist`、`build`、`.venv`、
`venv`、`__pycache__`、`target`、`.next`、`.idea`、`.vscode`、`coverage`、`.cache`、`.worktrees`、`.claude`。
ソースがこれらの中にある場合（`src/build/startup/` など）は、`.gitignore` と同じ `!` パターンで解除します。

```
!src/build     # このディレクトリだけ（src/build/node_modules はスキップのまま）
!build         # build という名前のすべてのディレクトリ
!/build        # ルートの build だけ
*.gen.go
!keep.gen.go   # 先のパターンで除外したファイルを戻す
```

パターンは順に適用され、最後に一致したものが勝ちます。組み込みの名前は先頭にあるものとして扱います。`!` パターンは
そのパス自身に一致し、その配下には一致しません。`.gitignore` と同様に、除外されたディレクトリの中は戻せません。
`\!name` は先頭が `!` の名前そのものに一致します。

## 変更の影響範囲

`depgraph impact` は、ルールが問い合わせるのと同じリンク済みグラフから、変更が及ぶ範囲を答えます。エージェントが
関数を変える前に見るべき影響範囲（blast radius）と、変えた後に実行すべきテストです。

```bash
depgraph impact                          # ワークツリーと HEAD の差分
depgraph impact --base main              # HEAD が main から分岐して以降の変更と未コミットの変更（プルリクエスト）
depgraph impact src/cart.ts:40-52 b.go   # 指定したファイル（と行）
```

```text
changed: 1 file

changed declarations (1):
  pkg/infrastructure/workspace/git.go:68 function Head

callers of the changed declarations (4):
  pkg/infrastructure/workspace/git.go#Head <- pkg/interfaces/cmd/gate_worktree.go:119 worktreeGate.plan
  ...

files that depend on the changed files, up to 2 hops (8):
  1  pkg/interfaces/cmd/gate.go  (via pkg/infrastructure/workspace/git.go)
  ...

tests that reach the changed files, up to 2 hops (19):
  1  pkg/infrastructure/workspace/git_test.go
  2  pkg/interfaces/cmd/gate_test.go
  ...
```

| 項目 | 内容 |
|---|---|
| changed declarations | 変更行が触れるトップレベルの宣言（新規・削除されたファイルや、行を指定しなかったファイルはすべての宣言） |
| callers | コールグラフが変更された宣言への呼び出しと解決した、別ファイルの関数（変更されたクラスのメソッドも含む）。テストコードはコールグラフに入りません |
| dependent files | 変更ファイルを使う（import する、宣言した名前を使う）ファイルと、それを使うファイル。`--depth` ホップまで、近い順。Go ではパッケージが単位です。型は名前を書かずに届く（呼び出しの結果など）ため、ファイルは import したパッケージと自分のパッケージのすべてのファイルに依存します |
| tests | `--depth` ホップ以内で変更ファイルに届くテストファイル。実行すべきテストです。探索はその深さで止めます。import 時にモジュールが互いを読み込む言語では、ほぼすべてのテストが何らかの経路で中核のモジュールに届き、「全部」では何も分からないためです。広く取るなら `--depth` を上げます |

- 変更ファイルは先にグラフへ反映します（gate と同じ）。`watch` が動いていなくても、ディスク上のファイルと一致する結果になります。プロジェクトはスキャン済みである必要があります。
- 設計上、広めに出します。依存するファイルが実際には変わらず動くこともあります。推測はしません。グラフが解決できない呼び出し（実装が複数あるインターフェース経由、コールバック、型名を書かない値のメソッド）は呼び出し元に出ず、グラフにない変更ファイル（他の言語、除外したもの）は「not in the graph」として出します。
- 各一覧は最大 `--limit` 件です。件数の合計は常に出します。`--json` でレポート全体を JSON で出力します。
- 同じ答えを [`depgraph mcp`](ui.md#mcp-app) の `change_impact` ツールでも得られます。

## CI

`scan` と `check` は、何が見つかっても exit 0 です。`--fail-on <error|warn|info>` を付けると、その重大度以上の
Findings があれば exit 1 になります（増えた分だけでなくすべて。セッションで増えた分を見るのは gate です）。
Docker のあるランナーなら、container プロバイダーで CI のジョブにできます:

```bash
depgraph scan --root . --fail-on warn
```

`--fail-on error` にすると、循環 import とレイヤー違反でだけ失敗します。
