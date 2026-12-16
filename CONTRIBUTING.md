# ponchimap の開発に参加する

図が読みにくい例、調査手順で迷った点、ドキュメントの修正も歓迎します。見本とテストはクラウドのアカウントやコーディングエージェントなしで試せます。

## 不具合を報告する

Issue には `ponchimap version` の出力、OS、再現コマンド、期待した結果と実際の結果を添えてください。診断が出たときは `mismatch.values` のようなコードが手がかりになります。

入力が必要なら、[小さなモデル](testdata/small-models/)などを基に架空の値だけで再現する最小の例を作ってください。実際の `.ponchimap/`、レポートや図には識別子が含まれることがあります。脆弱性の報告には [SECURITY.md](SECURITY.md) の非公開窓口を使ってください。

## 手元で確かめる

[go.mod](go.mod) に合わせて Go 1.27.4 以降を使います。リポジトリのルートで次を実行します。初回は依存モジュールの取得にネットワークが必要です。

```sh
gofmt -l .
go vet ./...
go test -count=1 ./...
```

`gofmt -l .` で名前が出たファイルは `gofmt -w ファイル名` で整形できます。macOS・Linux では、次のスクリプトで [CI](.github/workflows/ci.yml) と同じ見本を検証できます。どちらも CLI をビルドし、一時フォルダに出力します。

```sh
scripts/first-run.sh
scripts/check-samples.sh
```

- [first-run.sh](scripts/first-run.sh) は `demo` の出力を、同じ調査入力を手動で取り込んだ結果と比較します。見本の PNG と一致すること、再実行しても結果が変わらないことも確かめます。
- [check-samples.sh](scripts/check-samples.sh) は [全見本](testdata/samples/) の SVG・PNG・Markdown・HTML を生成し、README に載せた図 2 点と PNG をバイト単位で比較します。未照合や不一致を示す見本では警告が出ます。

ビルド済みの CLI を試すには、`scripts/check-samples.sh ./ponchimap` のように、どちらのスクリプトにも実行ファイルのパスを渡せます。

HTML の表示を変更したら、[不一致の例を再現](docs/reference.md#不一致の例を再現する)し、ブラウザで `DB_PRIMARY` を検索してみてください。「詳細」を開くと、2 本の線と接続元が強調されます。テンプレート、CSS、JavaScript は [internal/report/](internal/report/) にあり、Go のビルド時に同梱されます。

## 変更とテストを組み合わせる

| 変更する内容 | 実装・手順 | 見本・テスト |
|---|---|---|
| エージェントの調査手順、調査入力の書き方 | [Skill](skills/ponchimap/SKILL.md)、[入力ガイド](skills/ponchimap/references/findings.md)、[スキーマ](schema/) | [調査入力の例](examples/first-run/findings/)、[記入例のテスト](skills/examples_test.go) |
| 再調査時の取り込みと ID の引き継ぎ | [取り込み規則](internal/importer/doc.go) | [取り込みのケース](testdata/import/) |
| 未照合・不一致の判定、診断 | [根拠の評価](internal/view/assess.go)、[検査](internal/lint/) | [判定のケース](testdata/marks/)、[診断のケース](testdata/lint/) |
| 図やレポートの見せ方 | [表示設定](internal/view/)、[描画](internal/render/)、[レポート](internal/report/) | [表示設定のケース](testdata/view/)、[構成図の見本](testdata/samples/) |

不具合の修正には、その現象を再現するテストを添えてください。`*.want` や `expected.json` などの期待値は各ケースの README に従い、入力と規則から手で求めます。プルリクエストには変更が必要な理由と確認したことを書いてください。
