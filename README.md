<div align="center">

# ponchimap

クラウド構成図のカードや線から、根拠になった設定・コード・実環境の照会結果をたどれます。<br>
調査は Claude Code や Codex、検査と描画はオフラインで動く Go の CLI が担当します。

[インストール](#1-cli-を入れる) · [見本で試す](#見本で試す) · [自分のアプリで使う](#2-エージェントに頼む) · [開発に参加する](CONTRIBUTING.md) · [English quickstart](docs/quickstart.en.md)

<a href="docs/images/evidence-report.png"><img src="docs/images/evidence-report.png" alt="架空の注文サービスの HTML レポート。Cloudflare Workers と D1 の接続を選ぶと、DB_PRIMARY の不一致と設定ファイル wrangler.toml の該当行が図の横に表示される" width="940"></a>

*設定と実環境で接続先が違う例。線を選ぶと根拠が開き、「詳細」で両方の接続先を比較できます。* [この例を再現する](docs/reference.md#不一致の例を再現する)

</div>

## 見本で試す

CLI があれば、Git のクローンも、エージェントも、クラウドのアカウントも要りません。

```sh
ponchimap demo
```

新しい `ponchimap-demo/` に[架空のメモアプリの調査入力](examples/first-run/findings/)を展開し、図とレポートを作ります。**`ponchimap-demo/report.html` をブラウザで開き、Cloudflare Workers のカードを選んでください。** `wrangler.toml` の宣言と実環境を想定した照会結果を見比べられます。検索欄でファイル名や ID からも探せます。

`ponchimap-demo/` がすでにある場合は上書きしません。`ponchimap demo --root another-demo` で新しい保存先を指定できます。手元の CLI に `demo` がない場合は、このリポジトリのルートで `go run ./cmd/ponchimap demo` を実行して試せます（Go 1.27.4 以降）。

[見本の図](examples/first-run/overview.png)を縦向きに描き直すには、`--html` に対応した CLI で次を実行します。

```sh
cd ponchimap-demo
ponchimap render --engine elk --direction down --html report.html
```

## はじめる

### 1. CLI を入れる

- **ビルド済みバイナリ（Go 不要）**: [GitHub Releases](https://github.com/ochamu/ponchimap/releases) に公開されている環境用のアーカイブ（macOS・Linux は `amd64` / `arm64` の `.tar.gz`、Windows は `amd64` の `.zip`、検証用ハッシュは `SHA256SUMS.txt`）を展開し、`ponchimap`（Windows は `ponchimap.exe`）を PATH の通ったフォルダに置きます。
- **Go でビルド（Go 1.27.4 以降）**: 公開版をインストールするには次を実行し、Go の bin フォルダ（通常 `~/go/bin`）を PATH に通します。

```bash
go install github.com/ochamu/ponchimap/cmd/ponchimap@latest
```

リリース前の機能を使うには、このリポジトリのルートで `go install ./cmd/ponchimap` を実行します。

### 2. エージェントに頼む

対象のアプリのフォルダ（Git リポジトリ）で `ponchimap init` を実行し、Claude Code や Codex に「このリポジトリの構成図を作って」と頼みます（Skill を明示する場合は Claude Code で `/ponchimap`、Codex で `$ponchimap` を先頭に付けます）。

```bash
ponchimap init
```

複数環境の選択やサインイン先アカウントの不一致があるときは照会前に確認し、完了後に図とレポートの場所・主な役割・未確認の点と理由を答えます。更新するときも同じように頼めば、表示名やグループを保ったまま描き直せます。

図の横で根拠を読みたいときは「HTML レポートも作って」と添えるか、調査後に次を実行します。

```sh
ponchimap render --html .ponchimap/report.html
```

### プラグインとして入れる

プラグインを入れておくと事前の `ponchimap init` が不要になり、エージェントが対象フォルダで初期化から調査・描画まで進めます（CLI の導入は必要です）。依頼の先頭には Claude Code で `/ponchimap:ponchimap`、Codex で `$ponchimap:ponchimap` を付けます。

```bash
# Claude Code
claude plugin install ponchimap --marketplace ochamu/ponchimap

# Codex
codex plugin marketplace add ochamu/ponchimap
codex plugin add ponchimap@ponchimap
```

### エージェントで試す

このリポジトリのルートから見本アプリ `examples/memo-app` を別の場所にコピーし、そこでエージェントに構成図を頼みます。見本の識別子は架空なので、「クラウドへの照会はしないで」と添えます。環境は `dev` と `production` の2つがあり、どちらを描いてもかまいません。

```bash
cp -r examples/memo-app ~/memo-app-demo && cd ~/memo-app-demo
git init && ponchimap init
```

## できるもの

| ファイル | 中身 |
|---|---|
| `docs/architecture/overview.svg`<br>`docs/architecture/overview.png` | 構成図 |
| `.ponchimap/report.md` | 要素ごとの役割、根拠、確かめられなかった点のレポート |
| `.ponchimap/report.html` | 図から根拠を開ける単一の HTML ファイル（上記の `--html` を指定した場合） |
| `architecture.view.yaml` | 表示設定（題、表示名、グループ、配置などの見せ方） |
| `.ponchimap/` | 作業領域（調査入力 `findings/`、モデル、取り込みの記録） |

図の凡例と印、レポートの定型文は日本語で、CLI の診断は英語です。エージェントは利用者の言語で答えます。

## 図を整える

エージェントに「この2つを『バックエンド』という枠でまとめて」のように頼むか、`architecture.view.yaml` を編集して `ponchimap render` を実行します。HTML も更新するときは、毎回 `--html .ponchimap/report.html` を付けます。

配置が読みにくいときは、配置エンジン、向き、seed を変えて描き直せます。気に入った配置を使い続けるには、`architecture.view.yaml` の `layout` に書きます。

```bash
ponchimap render --engine elk --direction down   # 配置エンジンを ELK に替え、上から下へ並べる
ponchimap render --reroll                        # 既定の TALA のまま、seed を引き直す
```

## CI で不一致を検出する

`import` 済みのモデルに対して、どの警告でチェックを止めるかを選べます。

```sh
ponchimap lint --fail-on mismatch
```

設定と実環境で接続先が違うなど、比べられる根拠に不一致があれば終了コード `1` を返します。未照合だけなら `0` です。すべての警告を対象にするには `--fail-on warning` を使います。通常の `lint` は警告だけなら成功します。[終了コードと JSON](docs/reference.md#終了コードと-json) も参照してください。

## 特徴

ponchimap は調査をエージェントに任せ、調査入力の取り込み、検査、描画は Go の CLI が受け持ちます。同じ状態のモデルに同じ調査入力と同じ設定を与えれば、同じ図とレポートが出ます。

- **すべての要素に根拠が残る**: 図のカードと線ごとに、設定ファイルの宣言、実装、資料の記述、実環境の照会結果のどれを根拠にしたかを記録し、レポートで確認できます。
- **確かさの度合いが図で分かる**: 設定にあるだけで実環境と照合していない要素には「未照合」、根拠どうしで値が食い違う要素には「不一致」の印が付き、資料や手がかりにしか出てこない要素は破線になります。
- **特定のクラウドに依存しない**: Skill と CLI は、サービスごとの設定の読み方や照会コマンドを持ちません。エージェントが各サービスの CLI ヘルプと公式資料で確かめます。

### 不一致を図とレポートで見る

見本 [testdata/samples/long-labels-and-mismatches](testdata/samples/long-labels-and-mismatches/) では、Cloudflare Workers の設定項目 `DB_PRIMARY` の接続先が、`wrangler.toml` の宣言と実環境の照会結果で違います。図ではそのカードに「不一致」の印が付き、2本の線のラベルの末尾に「（不一致）」が付きます。実環境と照合していない Cloudflare R2 には「未照合」の印が付き、`package.json` の記述だけが手がかりの OpenAI API は破線で描かれます。

<details>
<summary>静止画で見る（不一致の見本と、25 要素の注文サービスの見本）</summary>

<a href="docs/images/long-labels-and-mismatches.png"><img src="docs/images/long-labels-and-mismatches.png" alt="不一致と未照合を含む構成図の例。Cloudflare Workers と Cloud Functions for Firebase のカードに「不一致」の印、Cloudflare R2 のカードに「未照合」の印が付き、OpenAI API が破線で描かれている" width="860"></a>

<a href="docs/images/order-service.png"><img src="docs/images/order-service.png" alt="25 個の構成要素のうち、3 個を 1 枚のカードに集約し、運用担当者用の 1 個を非表示にした注文受付サービス" width="860"></a>

</details>

<details>
<summary>不一致の見本から生成したレポートの「食い違い」の抜粋（リンクとエスケープの記号は省略）</summary>

```markdown
- 不一致: n301 Cloudflare Workers、e301 接続設定（n301 → n302）、e302 接続設定（n301 → n303）。設定項目（slot）「DB_PRIMARY」の接続先が根拠によって違う
  - ev315: e301 接続設定（n301 → n302）の設定上の宣言（declared）。`connection.configured = true`、`connection.target = "n302"`。出典 file `wrangler.toml` 10〜16行。確認時刻 2026-11-13T09:05:00Z。対象時点 2026-11-13T09:00:00Z
  - ev316: e302 接続設定（n301 → n303）の実環境で確認（deployed）。`connection.configured = true`、`connection.target = "n303"`。出典 query `findings/long-labels-and-mismatches/primary-binding.json`。確認時刻 2026-11-13T09:05:00Z。対象時点 2026-11-13T09:00:00Z
  - この項目に当たる調査範囲: cv303 完了（complete）。DB_PRIMARYの単一接続先だけを対象時点で取得完了。実環境の接続先はn303
```

</details>

## しくみ

```mermaid
flowchart LR
  subgraph agent["調べる側: コーディングエージェント（Skill に従う）"]
    sources["リポジトリ、資料、各サービスの CLI"]
  end
  subgraph tool["描く側: ponchimap CLI（ネットワークなし）"]
    imp["import"] --> model[".ponchimap/model.json（事実と根拠）"]
    model --> lint["lint"]
    model --> render["render"]
  end
  sources -- "調査入力 JSON（schema/ で検査）" --> imp
  viewcfg["architecture.view.yaml（見せ方だけ）"] --> lint
  viewcfg --> render
  render --> out["図とレポート"]
```

- **スキーマを境に調査と描画を分ける**: 変わりやすいサービスの設定や照会コマンドは、エージェントが公式資料とヘルプで調べます。CLI に書けば古くなるので、CLI は [schema/](schema/) で検査した調査入力を取り込むだけです。
- **事実と見せ方を分け、未照合を隠さない**: `.ponchimap/model.json` が事実と根拠を持ち、`architecture.view.yaml` は見せ方だけを変えます。[根拠の評価](internal/view/assess.go)は表示設定を受け取らず、まとめたカードは印を引き継ぎ、隠した要素の未照合と不一致は件数が図の注記に残ります。
- **検査は1か所、ID は変わらない**: 検査は `lint` に集め、`import` も `render` もエラーのあるモデルを通しません。ID は主キーのハッシュから作り、再調査では[4段階の主キー](internal/importer/doc.go)で同じ要素を見つけて ID を引き継ぐので、表示設定が外れません。
- **描画エンジンを隔離し、同じ図を再現する**: D2 を import するのは `internal/render/d2render` だけで、境界のテストがそれを強制します。禁則を守る折り返し、同梱フォントでの幅の計測、PNG の描画までプロセス内で行い、同じ入力からバイト単位で同じ図を作ります。
- **診断に入力の値を出さない**: JSON、YAML、スキーマのライブラリのエラー文は入力を引用するので使いません。場所（ファイル、行、JSON Pointer）、固定のコード、自前の文だけを返し、識別子や秘密の値が診断文に載らないようにしています。

## 安全のために

- **調査は読み取り専用**: Skill は読み取りコマンドだけを実行し、実行前に読み取り専用であることと秘密値が出力されないことをヘルプか公式資料で確かめるよう指示します。デプロイ、作成、削除、サインイン、CLI のインストールはしない指示です。
- **CLI は通信しない**: フォント、アイコン、スキーマを同梱し、PNG もプロセス内で描きます。CI ではネットワークを遮断した環境で `init` から `render` まで検証しています。
- **作業領域は Git 管理から除外**: `init` が `.gitignore` に除外行を加え、`.ponchimap/` を追跡対象から外します（すでに追跡中のファイルや `.gitignore` を更新できない場合は警告します）。図、表示設定、Skill は作業領域の外にあり、コミットするかどうかを選べます。

> [!WARNING]
> **共有する前に確認してください。** Markdown と HTML のレポートは非表示にした要素やアカウント ID などの識別子を含むため、手元で読む記録として扱ってください。構成図にも役割や関係の説明がそのまま出るため、共有前に識別子や秘密値が含まれていないか図で確かめてください。

## 開発に参加する

図が読みづらい例や、調査時に迷った点も歓迎します。[開発ガイド](CONTRIBUTING.md) に、不具合の報告方法、テストの実行手順、変更箇所別の見本をまとめています。

## 詳しい資料

- [docs/reference.md](docs/reference.md) — 表示設定、HTML の操作、PNG の出力条件、終了コード、診断の読み方
- [SECURITY.md](SECURITY.md) — 脆弱性の報告先
- [skills/ponchimap/SKILL.md](skills/ponchimap/SKILL.md) — エージェントが従う手順（英語）
- [skills/ponchimap/references/findings.md](skills/ponchimap/references/findings.md) — 調査入力の書き方（英語、スキーマは [schema/](schema/)）

## ライセンス

ponchimap 本体は [Apache License 2.0](LICENSE)、同梱フォント（BIZ UDPGothic）は SIL Open Font License 1.1 です。依存モジュールのライセンスは [docs/reference.md](docs/reference.md#ライセンス) を参照してください。
