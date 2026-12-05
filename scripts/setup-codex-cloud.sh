#!/usr/bin/env bash
set -euo pipefail

fail() { printf 'syseng Cloud setup: %s\n' "$*" >&2; exit 1; }

usage() {
    cat <<'EOF'
Usage: bash scripts/setup-codex-cloud.sh [--refresh | --cli [CODEX_ARGS...]]
Install in a Linux x86_64 Codex Cloud checkout. Run --refresh before hosted
source lookup. Use --cli to start Codex with the graph MCP server over stdio.
EOF
}

mode=${1:---install}
case "$mode" in
    -h|--help) usage; exit 0 ;;
    --install|--refresh) [[ $# -le 1 ]] || fail 'Unexpected arguments' ;;
    --cli) shift ;;
    *) usage >&2; fail "Unknown option: $mode" ;;
esac

[[ $(uname -s) == Linux && $(uname -m) == x86_64 ]] || fail 'Linux x86_64 is required'
for program in git python3; do
    command -v "$program" >/dev/null || fail "Install $program before running setup"
done
repo=$(git rev-parse --show-toplevel) || fail 'Run from the syseng checkout'
cd "$repo"
repo=$(pwd -P)
for file in go.mod model/system_model.sysml tests/model/report_sysml_mci.cjs \
    .ast-metrics.yaml .ast-metrics-baseline.yaml AGENTS.md scripts/codex-ast-metrics-stop.sh; do
    [[ -f "$file" ]] || fail "Checkout is incomplete: missing $file"
done
python3 -c 'import sys; sys.exit(sys.version_info < (3, 10))' || fail 'Python 3.10 or newer is required'

tool_home=$HOME/.local/share/syseng-cloud
toolchain=$tool_home/toolchain-v1
vsix_dir=$HOME/.vscode/extensions/jamied.sysml-v2-support-0.62.0
graph_config=$repo/.codebaseGraph/config.json
ponytail_commit=7801d061243d7b753bad0e0b3c057cd250b11755

download() {
    local url=$1 digest=$2 output=$3
    curl -fsSL --retry 2 --connect-timeout 15 --max-time 300 -o "$output" "$url" \
        || fail "Could not download $url"
    printf '%s  %s\n' "$digest" "$output" | sha256sum --check --status \
        || fail "Checksum mismatch for $url"
}

install_toolchain() (
    local program github=https://github.com
    for program in curl sha256sum tar xz; do
        command -v "$program" >/dev/null || fail "Install $program before running setup"
    done
    mkdir -p "$tool_home"
    stage=$(mktemp -d "$tool_home/install.XXXXXXXX")
    trap 'rm -rf -- "$stage"' EXIT
    mkdir -p "$stage/tools"/{bin,codex,extension,graph,node,opensysml} "$stage/tools/marketplace/.agents/plugins"

    download https://go.dev/dl/go1.27.4.linux-amd64.tar.gz \
        7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840 "$stage/go.tar.gz"
    tar -xzf "$stage/go.tar.gz" -C "$stage/tools"
    download https://nodejs.org/dist/v24.16.0/node-v24.16.0-linux-x64.tar.xz \
        d804845d34eddc21dc1092b519d643ef40b1f58ec5dec5c22b1f4bd8fabde6c9 "$stage/node.tar.xz"
    tar -xJf "$stage/node.tar.xz" --strip-components=1 -C "$stage/tools/node"
    download "$github/Open-MBEE/OpenSysML/releases/download/v0.13.0/opensysml-linux-amd64.tar.gz" \
        d7042ec89002c08e1b8103dcd0092f5d9040a882c1255091ed46f30fa7dfa45c "$stage/sysml.tar.gz"
    tar -xzf "$stage/sysml.tar.gz" -C "$stage/tools/opensysml"
    download "$github/rabii-chaarani/codebaseGraph/releases/download/v3.0.2/codebase-graph-3.0.2-linux-x86_64.tar.gz" \
        e0df4d889e35b58385240521c9ced8b8d76973248b9c69bb81448add56f91d7f "$stage/graph.tar.gz"
    tar -xzf "$stage/graph.tar.gz" -C "$stage/tools/graph"
    download "$github/ast-metrics/ast-metrics/releases/download/v0.44.0/ast-metrics_Linux_x86_64" \
        b1f412033425385fd4496910882d51de4192686840bda379b63be95180e2e401 "$stage/tools/bin/ast-metrics"
    chmod +x "$stage/tools/bin/ast-metrics"
    download "$github/openai/codex/releases/download/rust-v0.172.0/codex-package-x86_64-unknown-linux-musl.tar.gz" \
        63e3b00065ed7f62166d0522e17f663cb866a31d80d03e63365482ed34a1d991 "$stage/codex.tar.gz"
    tar -xzf "$stage/codex.tar.gz" -C "$stage/tools/codex"
    download 'https://open-vsx.org/api/JamieD/sysml-v2-support/0.62.0/file/JamieD.sysml-v2-support-0.62.0.vsix' \
        075f99496e7638e5645a4094e8b0f9871ba4ded067c7b8038d2c4be89ed8dea7 "$stage/sysml.vsix"
    python3 -m zipfile -e "$stage/sysml.vsix" "$stage/tools/extension"

    git -c advice.detachedHead=false clone --quiet --depth 1 --branch v5.3.3 \
        "$github/DietrichGebert/ponytail.git" "$stage/ponytail"
    [[ $(git -C "$stage/ponytail" rev-parse HEAD) == "$ponytail_commit" ]] || fail 'Ponytail tag commit mismatch'
    git -C "$stage/ponytail" archive --prefix=ponytail/ HEAD | tar -xf - -C "$stage/tools/marketplace"
    cat > "$stage/tools/marketplace/.agents/plugins/marketplace.json" <<'EOF'
{
  "name": "syseng-cloud",
  "interface": {"displayName": "syseng Cloud"},
  "plugins": [{"name": "ponytail", "source": {"source": "local", "path": "./ponytail"},
    "policy": {"installation": "AVAILABLE", "authentication": "ON_INSTALL"}, "category": "Productivity"}]
}
EOF
    mv -T --no-clobber "$stage/tools" "$toolchain"
)

enable_toolchain() {
    cat > "$tool_home/env.sh" <<'EOF'
syseng_cloud_tools=$HOME/.local/share/syseng-cloud/toolchain-v1
syseng_cloud_path="$syseng_cloud_tools/bin:$syseng_cloud_tools/go/bin:$syseng_cloud_tools/node/bin:$syseng_cloud_tools/opensysml:$syseng_cloud_tools/graph:$syseng_cloud_tools/codex/bin"
case "$PATH:" in
    "$syseng_cloud_path:"*) ;;
    *) export PATH="$syseng_cloud_path:$PATH" ;;
esac
unset syseng_cloud_tools syseng_cloud_path
EOF
    local shell_file line='[ ! -r "$HOME/.local/share/syseng-cloud/env.sh" ] || . "$HOME/.local/share/syseng-cloud/env.sh"'
    for shell_file in "$HOME/.bashrc" "$HOME/.profile" "$HOME/.bash_profile" "$HOME/.bash_login"; do
        case "$shell_file" in
            */.bash_profile|*/.bash_login) [[ -f "$shell_file" ]] || continue ;;
        esac
        touch "$shell_file"
        grep -Fxq "$line" "$shell_file" || printf '\n%s\n' "$line" >> "$shell_file"
    done
    mkdir -p "${vsix_dir%/*}"
    if [[ ! -e "$vsix_dir" && ! -L "$vsix_dir" ]]; then
        ln -s "$toolchain/extension/extension" "$vsix_dir"
    fi
}

check_toolchain() {
    local program
    for program in go node sysml codebase-graph ast-metrics codex; do
        [[ $(command -v "$program") == "$toolchain"/* ]] || fail "Expected Cloud toolchain executable: $program"
    done
    [[ $(GOTOOLCHAIN=local go version) == 'go version go1.27.4 linux/amd64' ]] || fail 'Expected Go 1.27.4'
    [[ $(node --version) == v24.16.0 ]] || fail 'Expected Node.js 24.16.0'
    [[ $(sysml -version) == 'sysml v0.13.0'* ]] || fail 'Expected OpenSysML 0.13.0'
    [[ $(ast-metrics version) == *'0.44.0'* ]] || fail 'Expected AST Metrics 0.44.0'
    [[ $(codex --version) == 'codex-cli 0.172.0' ]] || fail 'Expected Codex CLI 0.172.0'
    node - "$vsix_dir" <<'EOF'
const extension = process.argv[2];
const {publisher, name, version} = require(`${extension}/package.json`);
if (publisher.toLowerCase() !== 'jamied' || name !== 'sysml-v2-support' || version !== '0.62.0') {
    throw new Error(`Expected JamieD SysML v2 Support 0.62.0 at ${extension}`);
}
require.resolve(`${extension}/node_modules/sysml-v2-lsp/dist/server/server.js`);
EOF
}

refresh_graph() {
    python3 - "$graph_config" "$repo" <<'EOF'
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
root = Path(sys.argv[2])
state = root / ".codebaseGraph"
if state.is_symlink() or path.is_symlink():
    sys.exit("Graph state and config must be local to this checkout")
if not path.exists():
    # The generated Go verification fixtures exceed the default partition budget.
    config = {
        "schema_version": 3,
        "package_version": "3.0.2",
        "ontology_version": "code_ontology_v1",
        "repo_name": root.name,
        "repo_root": str(root),
        "state_dir": str(state),
        "storage_root": str(state / "storage"),
        "materialization": {"max_parallelism": 1, "rust_memory_mib": 3072, "worker_memory_mib": 4096},
    }
    state.mkdir(exist_ok=True)
    from tempfile import NamedTemporaryFile

    with NamedTemporaryFile(mode="w", dir=state, delete=False) as output:
        staged = Path(output.name)
        try:
            json.dump(config, output, indent=2)
            output.write("\n")
            output.flush()
            path.hardlink_to(staged)
        except FileExistsError:
            pass
        finally:
            staged.unlink()
config = json.loads(path.read_text())
if config.get("package_version") != "3.0.2" or not config.get("repo_root") or Path(config["repo_root"]).resolve() != root:
    sys.exit("Graph config must belong to this checkout and codebaseGraph 3.0.2")
for key in ("state_dir", "storage_root"):
    if not (root / config.get(key, "")).resolve().is_relative_to(state):
        sys.exit(f"Graph {key} must be inside this checkout's .codebaseGraph directory")
EOF
    codebase-graph build --repo-root "$repo" --mode changed --json >/dev/null \
        || fail 'Graph refresh failed; stop before source lookup'
    codebase-graph plan --repo-root "$repo" --mode changed --json | python3 -c '
import json, sys
plan = json.load(sys.stdin)
if not (plan["scanned"] > 0 and plan["rebuilt"] == plan["deleted"] == 0
        and plan["would_rebuild"] == plan["would_delete"] == []):
    sys.exit("Graph has unindexed content; stop before source lookup")'
    codebase-graph check-health --repo-root "$repo" --json | python3 -c '
import json, sys
from pathlib import Path
health = json.load(sys.stdin)
if not (all(health[key] is True for key in ("ok", "database_exists", "manifest_exists", "graph_readable"))
        and health["total_nodes"] > 0 and Path(health["repo_root"]).resolve() == Path(sys.argv[1])):
    sys.exit("Graph is unhealthy or belongs to another checkout; stop before source lookup")' "$repo"
    codebase-graph graph-query --repo-root "$repo" \
        "MATCH (f:File) WHERE f.path STARTS WITH 'src/' AND f.path ENDS WITH '.go' RETURN f.path AS path LIMIT 1" --json | python3 -c '
import json, sys
from pathlib import Path
if not any(path.endswith(".go") and Path(path).is_file() for (path,) in json.load(sys.stdin)["rows"]):
    sys.exit("Graph does not contain syseng Go source; stop before source lookup")'
}

configure_cli() {
    local marketplace=$toolchain/marketplace
    codex plugin list --json | python3 -c '
import json, sys
if any(item["name"] == "ponytail" and item["enabled"] and item["pluginId"] != "ponytail@syseng-cloud"
       for item in json.load(sys.stdin)["installed"]):
    sys.exit("Another Ponytail plugin is enabled; select a single Ponytail installation before setup")'
    codex plugin marketplace add "$marketplace" --json >/dev/null
    codex plugin marketplace list --json | python3 -c '
import json, sys
from pathlib import Path
if not any(item["name"] == "syseng-cloud" and Path(item["root"]).resolve() == Path(sys.argv[1])
           for item in json.load(sys.stdin)["marketplaces"]):
    sys.exit("Expected the pinned syseng Cloud Ponytail marketplace")' "$marketplace"
    codex plugin add ponytail@syseng-cloud --json >/dev/null
    codex plugin list --json | python3 -c '
import json, sys
enabled = [item for item in json.load(sys.stdin)["installed"]
           if item["name"] == "ponytail" and item["installed"] and item["enabled"]]
if len(enabled) != 1 or enabled[0]["pluginId"] != "ponytail@syseng-cloud" or enabled[0]["version"] != "5.3.3":
    sys.exit("Expected exactly one enabled Ponytail plugin, version 5.3.3 from syseng-cloud")'
}

register_ast_metrics_hooks() {
    python3 - "$repo" <<'EOF'
import json
import sys
from pathlib import Path
from tempfile import NamedTemporaryFile

root = Path(sys.argv[1])
path = root / ".codex/hooks.json"
if path.parent.is_symlink() or path.is_symlink():
    sys.exit(f"Project hook config must be local to the checkout: {path}")
config = json.loads(path.read_text()) if path.exists() else {"hooks": {}}
command = 'bash "$(git rev-parse --show-toplevel)/scripts/codex-ast-metrics-stop.sh"'
stop_status = "Checking for implementation changes"
old_stop_status = "Running AST Metrics lint"
handlers = {
    "UserPromptSubmit": {"type": "command", "command": command, "timeout": 30},
    "Stop": {"type": "command", "command": command, "timeout": 600, "statusMessage": stop_status},
}
changed = False
for event, handler in handlers.items():
    groups = config.setdefault("hooks", {}).setdefault(event, [])
    previous = {**handler, "statusMessage": old_stop_status}
    registered = [
        hook for group in groups for hook in group["hooks"]
        if hook.get("command") == command
        or (event == "Stop" and hook.get("statusMessage") in {stop_status, old_stop_status})
    ]
    if not registered:
        groups.append({"hooks": [handler]})
        changed = True
    elif event == "Stop" and registered == [previous]:
        registered[0].update(handler)
        changed = True
    elif registered != [handler]:
        sys.exit(f"Conflicting AST Metrics {event} hook in {path}. Review the existing definition.")

if changed:
    path.parent.mkdir(exist_ok=True)
    with NamedTemporaryFile(mode="w", dir=path.parent, delete=False) as output:
        output.write(json.dumps(config, indent=2) + "\n")
    Path(output.name).replace(path)
EOF
}

if [[ "$mode" == --install ]]; then
    [[ -d "$toolchain" ]] || install_toolchain
    enable_toolchain
fi
[[ -r "$tool_home/env.sh" ]] || fail 'Run the installer before refreshing the graph or opening Codex CLI'
. "$tool_home/env.sh"
check_toolchain
if [[ "$mode" == --install ]]; then
    (module_snapshot=$(mktemp -d "$tool_home/modules.XXXXXXXX")
     trap 'rm -rf -- "$module_snapshot"' EXIT
     cd "$module_snapshot"
     cp "$repo/go.mod" .
     if [[ -f "$repo/go.sum" ]]; then
         cp "$repo/go.sum" .
     fi
     GOTOOLCHAIN=local go mod download)
    configure_cli
fi
refresh_graph
if [[ "$mode" != --refresh ]]; then
    register_ast_metrics_hooks
fi
if [[ "$mode" == --cli ]]; then
    mcp=$(python3 - "$toolchain/graph/codebase-graph" "$graph_config" <<'EOF'
import json
import sys

print("mcp_servers.codebase_graph={command=" + json.dumps(sys.argv[1])
      + ",args=" + json.dumps(["mcp", "start", "--config", sys.argv[2]]) + ",startup_timeout_sec=60}")
EOF
)
    exec codex -c "$mcp" "$@"
fi
printf 'syseng Cloud graph is ready for %s\n' "$repo"
