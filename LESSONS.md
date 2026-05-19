# LESSONS

fnm-sync 開発で得た再発防止ルールと設計判断の記録。

## 初版実装: fnm-sync CLI (2026-05-19)

### `npm list -g --json` は exit 1 を返すが stdout は正規 JSON
- extraneous / peer dependency 警告があると `npm list` は exit code 1 で終了する。しかし stdout には正規の JSON が出力されている。exit code だけで失敗判定すると正常系を捨ててしまう。
- **ルール**: `npm list` を `exec.Command` で実行する際は exit code を盲信しない。`*exec.ExitError` をキャストし、`len(stdout) > 0` なら JSON パースを試行する。他のエラー型または stdout が空のときのみ失敗扱いする。

### Windows の `npm` は `npm.cmd` shim 経由でしか呼べない
- Linux/macOS の `npm` は実行可能ファイルだが、Windows では `npm.cmd` というバッチ shim が PATH に置かれる。Go の `exec.Command("npm")` は環境によって解決失敗する。
- **ルール**: cross-platform CLI で外部コマンドを呼ぶときは `exec.LookPath` で明示解決する。Windows は `npm.cmd` → `npm` の順に試行し、両方失敗したらエラーを wrap して早期失敗させる。実行時の "executable file not found" を防ぐ。

### `cmd.Output()` のエラー時は `ExitError.Stderr` を見る
- `exec.Cmd.Output()` は失敗時に `*exec.ExitError` を返すが、デフォルトでは stderr の内容は捨てられる。`Output()` を使う場合のみ `ExitError.Stderr` フィールドに stderr が保存されている（`Run()` では取れない）。
- **ルール**: `cmd.Output()` の戻り値エラーを `*exec.ExitError` にキャストし、`exitErr.Stderr` を wrapped error メッセージに含める。デバッグ情報を捨てない。

### Node アップグレード後のパッケージ再インストールは `latest` 固定
- ネイティブモジュール（node-gyp 系）は Node の ABI バージョンに紐付いてビルドされる。`name@<旧版で記録したバージョン>` で再インストールすると、古い ABI 向け binding を引きずって新版 Node で動かないリスクがある。
- **ルール**: Node version manager 周辺ツールで global パッケージを移植するときは、`name@version` ではなく `name` のみで `npm install -g` する（npm が latest を取りに行く）。Codex などの AI レビュアーから "version を保持しろ" と指摘されても、ABI 互換性の観点で却下する。

### Cross-platform Go CLI ではシェルパイプを使わない
- `sh -c "fnm exec ... | jq ..."` のようなパイプはシェル依存（cmd.exe / PowerShell / sh で挙動が違う）。クォーティングもプラットフォーム別に必要。
- **ルール**: `os/exec` の `Cmd` に引数スライスで直接渡し、パイプの代わりに `cmd.Output()` で stdout を `[]byte` として受け取り、Go 標準ライブラリ（`encoding/json` 等）でパースする。

### AI レビューの指摘は設計判断と照合してから採否を決める
- Codex の review で 5 件指摘を受け、4 件採用 / 1 件却下した。却下したのは "version を保持してインストールせよ" という指摘で、これは事前に PLAN で「ABI 問題回避のため latest 固定」と決めた設計判断と矛盾していた。
- **ルール**: AI/人間レビューの指摘を機械的に全採用しない。事前のプランや設計判断（特に意図的に却下している選択肢）と照合し、矛盾する指摘は理由を明示して却下する。レビュアーはコードしか見ておらず、設計の why を知らないことが多い。

### テスト網羅性のための DI 化は規模を見て判断
- レビューで "list/install を DI してモックテストせよ" と指摘されたが、4 ファイル / ~150 行のプロジェクトに interface + struct ベースの DI を入れるのは過剰設計。代わりにパース処理を `filterPackages([]byte) ([]string, error)` という純関数に切り出して unit test 可能にした。
- **ルール**: テスト容易性向上のための DI/interface 化は、追加で 3 ファイル超 or 50 行超のリファクタを伴う場合は見送る。代わりに副作用のあるロジックから pure 関数を切り出して unit test する。外部コマンドを叩く層は built binary で結合テストする。
