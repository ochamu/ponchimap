# ponchimap

[日本語](../README.md) · [CLI releases](https://github.com/ochamu/ponchimap/releases) · [Contributing](../CONTRIBUTING.md)

Trace a cloud architecture diagram back to the configuration, code and live settings that support it. A coding agent gathers the evidence. The Go CLI validates it, flags disagreements and renders the diagram offline.

[![Selecting a connection between Cloudflare Workers and D1 reveals the source file, lines and conflicting binding in a fictional order service](images/evidence-report.png)](images/evidence-report.png)

## Try it offline

Extract the executable for your platform from [GitHub Releases](https://github.com/ochamu/ponchimap/releases) and place it on your PATH. With Go 1.27.4 or later you can also install the latest release with `go install github.com/ochamu/ponchimap/cmd/ponchimap@latest`. For features that haven't shipped yet, run `go install ./cmd/ponchimap` from this checkout.

```sh
ponchimap demo
```

Open **`ponchimap-demo/report.html`** in your browser. Select Cloudflare Workers to see both the declaration in `wrangler.toml` and a simulated deployment check. Try searching for `firebase.json`. All data in the [example](../examples/first-run/findings/) is fictional. You don't need a coding agent, credentials or a local server.

The command requires a new directory. Use `ponchimap demo --root another-demo` to keep an earlier demo. To experiment with a different layout, run the following commands from the directory where you started the demo.

```sh
cd ponchimap-demo
ponchimap render --engine elk --direction down --html report.html
```

## Map your own app

1. In the app's Git repository, run `ponchimap init`. It sets up the private workspace, the view configuration and the [Skill](../skills/ponchimap/SKILL.md) for Claude Code and Codex.
2. Ask your agent to **“Draw this repository's architecture for the dev environment. Use only the repository and its docs. Skip live queries. Include an interactive HTML report.”** Substitute your environment name. If you want live verification, ask for read-only checks using your signed-in provider CLIs.
3. Open `docs/architecture/overview.svg` or the PNG alongside it. Read `.ponchimap/report.md` or `.ponchimap/report.html` for evidence, coverage and gaps.

The CLI gives diagnostics in English. The agent writes descriptions in your language where the bundled fonts allow it. The legend and report interface are in Japanese.

| Label | Meaning |
|---|---|
| 一覧 | Search the list of components, connections and groups |
| 不一致 | Comparable sources disagree. Choose 詳細 to compare them |
| 未照合 | A declaration still needs a live check |
| 未確認 | Open questions, including clues without direct evidence and unfinished checks |
| 調査範囲 | What each investigation covered |

**Keep both reports private.** They include account identifiers and elements hidden from the diagram. Review the diagram before sharing. Check the ignore rule for `.ponchimap/` if `init` warns that files are already tracked or that it could not update `.gitignore`.

## Check and redraw

Edit `architecture.view.yaml` to rename, hide or group elements. A view change preserves the evidence and cannot silence a mismatch. After a new investigation, run `ponchimap import` to update the model from the findings.

```sh
ponchimap render --html .ponchimap/report.html
ponchimap lint --fail-on mismatch
```

Use `--html` each time you want to refresh the interactive report. A plain `render` updates the diagram and Markdown only. For CI, `lint --fail-on mismatch` exits with code 1 if the saved evidence conflicts, while `--fail-on warning` fails on any warning. Invalid arguments or inputs exit with code 2. Use `ponchimap help render` and `ponchimap help lint` for the available flags.
