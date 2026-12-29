# Develop syseng in Codex Cloud

Use a Linux x86_64 Cloud environment and a repository ref containing the model, Go sources and tests, `.ast-metrics.yaml`, `.ast-metrics-baseline.yaml`, and portable project skills. The install script requires Bash, Git, Python 3.10 or newer, curl, GNU tar, xz, and sha256sum. Dependency downloads use HTTPS from Go, Node.js, GitHub, Open VSX, and the Go module proxy and checksum service. Keep any redirects to the publishers’ artifact hosts available during setup.

## Install and start hosted tasks

Set the **Install script** to run this command from the syseng checkout. [Codex Cloud environments](https://learn.chatgpt.com/docs/environments/cloud-environments)

```sh
bash scripts/setup-codex-cloud.sh
```

Set the **Start skill** to run `bash scripts/setup-codex-cloud.sh --refresh` before source lookup and stop on a failed check. In legacy Codex Cloud, use the same install command as the **Setup script** and the offline refresh command as the **Maintenance script**. Follow the first-lookup instructions in `AGENTS.md` on every task. Cloud can update a checkout without rerunning startup commands.

The script installs under `~/.local/share/syseng-cloud/` and adds its environment file to Bash login and interactive startup. In a shell that skips startup files, use `. "$HOME/.local/share/syseng-cloud/env.sh"` before calling tools directly. The installer and refresh command already load it.

Hosted tasks use the pinned Ponytail instructions and invoke `ast-metrics lint` explicitly before handoff. The refresh command verifies that the codebaseGraph index represents the current checkout. It builds the graph with one worker and a 4 GiB worker budget because the generated Go verification fixtures exceed the default limit. When no watcher is active, rerun refresh after edits or branch changes before querying the graph again. Treat a failed refresh as a blocker and use OpenSysML for model queries.

Allow disk space for the installed tools, Go caches, and the staged graph. The full-checkout pilot used more than 8 GiB of graph workspace during indexing.

## Run Codex CLI on the Cloud machine

Start the CLI from the checkout with the graph MCP server configured over stdio.

```sh
bash scripts/setup-codex-cloud.sh --cli
```

Sign in to Codex CLI if prompted. In `/hooks`, review and trust the AST Metrics `UserPromptSubmit` and `Stop` hooks and the Ponytail hooks, then open a fresh session. Confirm Ponytail activates and the MCP server exposes graph tools. The prompt hook records a fingerprint at the start of the turn. The Stop hook runs lint when the turn changes source, planning or tooling files, or Go module files. A passing run stays quiet. A failing run posts an advisory summary. Run `ast-metrics lint` for the full output. [Codex hook review](https://learn.chatgpt.com/docs/hooks#review-and-trust-hooks)

## Verify the environment

Run these from a fresh Cloud shell. Use the [document queries](../README.md#document-queries) for requirement coverage and positive satisfaction.

```sh
bash scripts/setup-codex-cloud.sh --refresh
go test -count=1 ./...
python3 tests/model/check_model.py
audit_dir=$(mktemp -d)
GOENV=off GOWORK=off GOFLAGS= GOTOOLCHAIN=local go build -mod=readonly -o "$audit_dir/traceability" ./tests/model/traceability
"$audit_dir/traceability"
ast-metrics lint
```

Record the selected ref, exit statuses, and any existing model or lint findings. CodebaseGraph 3.0.2 is the Linux build pinned for this development environment. The standalone OpenSysML CLI runs the model checks on Linux. Any broker tests that enforce an approved native OpenSysML executable digest must run with the approved build. For implementation work, use the approved shared task ledger from its owning checkout. Use the approved native targets and toolchains for [Stage 8 qualification](stage-8-qualification.md).
