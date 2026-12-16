# ponchimap の詳しい資料

[README](../README.md) に載せていない仕様をまとめます。コマンド一覧は `ponchimap help`、各コマンドの引数は `ponchimap help render` や `ponchimap render -h` で確認できます。

## オフラインデモ

`ponchimap demo` は新しいフォルダ `ponchimap-demo/` で初期化を行い、[同梱の調査入力](../examples/first-run/findings/)を取り込んで図とレポートを生成します。Git やクラウドの CLI は不要です。起動した場所のモデルや利用者補足は読み込みません。

`--root <directory>` で保存先を変えられます。親フォルダは事前に用意してください。既存のファイル、リンク、空フォルダを含む既存のフォルダは指定できません。途中で停止した場合は作成済みのファイルが残ります。

デモでは架空のデータを使い、開きやすいように HTML をデモ直下の `report.html` に置きます。表示設定を編集したらデモのフォルダで `ponchimap render --html report.html` を実行します。入力を作り直す手順は [scripts/first-run.sh](../scripts/first-run.sh) にあります。

## 初期化

`init` は `.ponchimap/findings/`、表示設定 `architecture.view.yaml`、Claude Code と Codex の Skill・参照ファイルを作成します。CLI は Git 管理外でも使えますが、エージェントに調査を頼むフォルダでは先に `git init` を実行します。

`.gitignore` に作業領域全体の指定がなければ `/.ponchimap/*` を追加します。既存の `.gitignore` が読み取り専用などで使えないと `init.gitignore_unusable`（`partial`）、除外対象が追跡済みなら `init.tracked` で警告します。

再実行では不足分だけを追加し、同梱版と異なる Skill・参照ファイルは保持して `init.skill_differs` で知らせます。同梱版に替えるには `.claude/skills/ponchimap` と `.agents/skills/ponchimap` を退避して `init` を再実行します。

## 調査入力

1回の調査を1つの JSON ファイルに記録します。`nodes` は構成要素、`edges` は関係、`evidence` は各要素の根拠、`coverage` は調査範囲と結果です。書き方は [skills/ponchimap/references/findings.md](../skills/ponchimap/references/findings.md)（英語）、スキーマは [schema/findings.schema.json](../schema/findings.schema.json) にあります。

`import` は `.ponchimap/findings/` 直下の `*.json` を読みます（別の場所は `--input` で指定）。モデルを最初から作り直すには `.ponchimap/model.json` と `.ponchimap/acquisitions.json` を消して再度 `import` します。

## 利用者補足

`.ponchimap/supplements.yaml` を置くと、`import` が既存要素への利用者の説明（`stated`）として取り込みます。新しい要素は調査入力に書きます。記入例は [examples/first-run/supplements.yaml](../examples/first-run/supplements.yaml)、スキーマは [schema/supplements.schema.json](../schema/supplements.schema.json) にあります。

`target_id` はモデルのノードか関係の ID、`supports` の `connection.target` はモデルのノード ID です。対象がない項目や接続先がノードでない項目は `import.unknown_target` で警告し、取り込みません。

ノードごとに、`valid_time` のない補足の `role` が1種類なら `attributes.role` に優先して採用し、図とレポートに使います。補足ファイルがある回は前回分を置き換え、ない回は対象と参照先が残る補足を引き継ぎます。

## 表示設定

`architecture.view.yaml` で題、表示名、境界の表示名、グループ、集約、非表示、配置を指定します（記入例は `init` が作る [ひな形](../internal/workspace/templates/architecture.view.yaml)、スキーマは [schema/view.schema.json](../schema/view.schema.json)）。要素の ID はレポートの見出しか `import --json` で分かります。

`boundaries` の `member` にはその境界内のモデルのノード ID（例 `n-1p6t4dhx`、手書きの `n101`）を書き、`level` には `owner`（既定。アカウントやプロジェクト）、`region`、`network` のどれかを指定します。レポートの境界 ID（`bd_o_…` など）は使えません。ほかのノードが増減しても表示名は残り、名指ししたノードが別の境界に移ると表示名も一緒に移ります。

## 図から根拠を読む

`ponchimap render --html .ponchimap/report.html` は通常の SVG・PNG・Markdown に加え、図とレポートを一つの HTML に保存します。ローカルのブラウザで直接開けます。サーバーや追加のアセットは不要です。PNG を生成できないときも埋め込みの SVG を使えます。

- カード、線やそのラベル、枠を選ぶと、根拠と出典を表示します。集約したカードや複数の関係が重なる線からは、元の要素を選べます。カード内に畳まれた関係も対象です。
- 「一覧」では名前、役割、ファイル名、ID などを検索できます。空白で区切ると、すべての語を含む項目に絞ります。非表示の項目も一覧と検索に残ります。
- 「不一致」では食い違った値の出典を、「未確認」では未照合の項目、手がかりや説明だけの要素、完了していない調査を確認できます。件数は各欄の項目数です。一つの食い違いが複数の線に関わることもあります。
- `Esc` で一覧に戻ります。ブラウザの戻る・進むも使えます。JavaScript を無効にすると全文を続けて表示し、図から本文へのリンクで移動できます。

**HTML は Markdown と同様、識別子と非表示にした要素を含みます。** 実際のアプリでは Git 管理外の `.ponchimap/` に保存してください。表示設定で隠しても匿名化されません。`--html` にはファイル名を指定し、再描画のたびに同じオプションを付けます。省略した回は以前の HTML が更新されません。ponchimap の HTML レポート以外の既存ファイルは `output.not_ours` で保護します。

`demo --root` と `render` の `--html`、`--report`、`--output` で、名前が `-` から始まる保存先は `./-demo` のように指定します。出力同士や入力と重なるパス、シンボリックリンクと `..` の組み合わせで保存先が変わるパスは、書き込み前に拒否します。

### 不一致の例を再現する

このリポジトリのルートで、[見本のモデル](../testdata/samples/long-labels-and-mismatches/)を使って次を実行します。通常の作業領域に影響しないよう、出力先を分けています。

```sh
sample=testdata/samples/long-labels-and-mismatches
out=$(mktemp -d)
ponchimap render --model "$sample/model.json" --view "$sample/view.yaml" \
  --output "$out" --report "$out/report.md" --html "$out/report.html"
```

表示されたパスの `report.html` を開き、`DB_PRIMARY` を検索します。Cloudflare Workers のカードで「詳細」を選ぶと、宣言の接続先 `n302` と照会結果の接続先 `n303` を比較できます。

## 警告で lint を失敗させる

`lint` は読み取り専用です。CI では同じジョブ内で `import` を実行するか、検査したいモデルを `--model` で指定します。保存された根拠を検査し、実環境には接続しません。

| 指定 | 入力が有効なときに終了コード `1` を返す条件 |
|---|---|
| `--fail-on error`（既定） | なし |
| `--fail-on mismatch` | `mismatch.*` の警告がある |
| `--fail-on warning` | 種類を問わず警告がある |

表示設定で隠した要素の不一致も判定に含みます。警告の重大度・コード・件数は変わりません。入力や引数に誤りがあれば終了コード `2` が優先されます。この指定が影響するのは `lint` のみです。

## PNG の出力

`render` は SVG の縦横2倍で PNG を描き、失敗したら等倍を試します。

- 等倍で描ければ PNG を保存します（警告 `render.png_reduced`、JSON の `status` は `ok`）。
- 等倍でも描けなければ SVG とレポートだけを保存し、同じ出力先の古い PNG を削除します（警告 `render.png_missing`、`status` は `partial`、終了コード `0`）。

図に BIZ UDPGothic で描けない文字があると、`render.missing_glyph` が Unicode コードポイントを示し、保存前に終了コード `2` で止まります。

## 終了コードと JSON

| 終了コード | JSON の `status` | 意味 |
|---|---|---|
| `0` | `ok` | 完了。警告が出る場合もある |
| `0` | `partial` | 一部だけ完了 |
| `1` | `error` | `lint --fail-on` の条件に該当する警告あり |
| `2` | `error` | 引数または入力の誤り |
| `4` | `error` | 保存や配置の失敗、実行の取り消し、本体の欠陥 |

`init`、`demo`、`import`、`lint`、`render` は診断と結果を標準エラーに書きます。`--json` 指定時の標準出力は JSON だけです。ヘルプ本文（`help`、`-h`）は標準出力、`--json` 指定時は標準エラーです。`version` は標準出力に書き、`version --json` は終了コード `2` です。

- `diagnostics` の各項目は `severity`、`code`、`message`、`location` を持ち、`hint`、`target_id` は任意です。`location` の `pointer`（JSON Pointer）は必須で、`path`、`line`、`column` は判明時に付きます。
- `artifacts` は作成・保存したファイルやディレクトリの配列です。`kind` が `model` なら `ids` に候補 ID とモデル ID の対応、`png` なら `scale` に倍率が入ります。
- HTML は `kind: "html"`、デモのルートは `"demo"`、展開した調査入力は `"finding"` です。`demo --json` は初期化から描画までを一つの結果にまとめます。

## 診断

診断には重大度、固定のコード、英語の説明が並びます。先頭の `ファイル:行:桁`、末尾の JSON Pointer や対象 ID は判明したものだけ表示します。`hint:` は修正方法です。

| コード | 意味 |
|---|---|
| `usage.*` | 引数の誤り |
| `input.*`、`schema.*` | 読み込み・構文・入力上限の問題、スキーマ違反 |
| `import.*` | 取り込みのエラーや警告 |
| `model.*` | モデルのエラーや警告。根拠のない要素があると描画を中止 |
| `view.*`、`lint.*` | 表示設定や配置、境界のエラーや警告 |
| `unverified.*`、`mismatch.*` | 実環境と未照合、または比較できる根拠の不一致 |
| `coverage.*` | 完了しなかった調査。権限不足、失敗、未実施など |
| `render.*`、`output.*`、`run.*` | 描画、保存、取り消し。`output.not_ours` は既存の図や HTML を保護 |
| `init.*` | 初期化の警告 |
| `tool.defect` | 本体の欠陥。再現用の入力を添えて報告 |

## ライセンス

本体と同梱アイコンは [Apache License 2.0](../LICENSE)、SVG に埋め込む BIZ UDPGothic は [SIL Open Font License 1.1](../internal/assets/fonts/OFL.txt) です。

| CLI の依存モジュール・同梱物 | ライセンス |
|---|---|
| D2（`github.com/d2lang/d2`、TALA を含む） | Mozilla Public License 2.0 |
| ELK の Go 版（`github.com/d2lang/elk-go`） | Eclipse Public License 2.0 |
| D2 と Chroma のフォント（Source Sans Pro、Source Code Pro、Fuzzy Bubbles、Noto Color Emoji、Liberation Mono） | SIL Open Font License 1.1 |
| その他の依存モジュール | MIT、BSD、Apache License 2.0、ISC |
