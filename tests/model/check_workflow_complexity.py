"""Check model-wide Model Complexity Index, with an opt-in workflow cyclomatic check."""

import argparse
from collections import defaultdict
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory


MCI_CUTOFF = 50
MCI_REPORT = Path("tests/model/report_sysml_mci.cjs")
LIMIT = 10
UC01_ROOT = "SysengUC01Workflow::DesignNewSystemWorkflow"
EDGE_KINDS = {"SuccessionAsUsage", "TransitionUsage"}
ROUTING_NODES = {"ActionUsage", "DecisionNode", "MergeNode"}


def check_mci(root, snapshot):
    failures = 0
    for path in sorted((snapshot / "model").rglob("*.sysml")):
        relative = path.relative_to(snapshot)
        try:
            run = subprocess.run(
                ["node", str(root / MCI_REPORT), str(path)],
                cwd=root, capture_output=True, text=True, timeout=35,
            )
            if run.returncode:
                raise RuntimeError(run.stderr.strip() or f"report exited {run.returncode}")
            report = json.loads(run.stdout)
            score = report["complexityIndex"]
            if type(score) is not int or not 0 <= score <= 100:
                raise ValueError(f"invalid MCI score {score!r}")
            print(f"Model Complexity Index for {relative}: {score}/100 "
                  f"({report['rating']}, extension {report['extensionVersion']}, "
                  f"language server {report['serverVersion']}).", flush=True)
        except (OSError, RuntimeError, subprocess.TimeoutExpired, ValueError, KeyError, TypeError) as error:
            raise RuntimeError(f"Model Complexity Index unavailable for {relative}: {error}") from error
        if score >= MCI_CUTOFF:
            print(f"{relative}: error[model-complexity-index]: MCI {score} must be below {MCI_CUTOFF}.",
                  file=sys.stderr)
            failures += 1
    return failures


def endpoint(edge, field):
    refs = edge[field]
    if isinstance(refs, list):
        if len(refs) != 1:
            raise ValueError(f"Expected one {field} on {edge['@id']}")
        refs = refs[0]
    return refs["@id"]


def reached_from(start, edges):
    successors = defaultdict(set)
    for source, target in edges:
        successors[source].add(target)
    reached = {start}
    pending = [start]
    while pending:
        for target in successors[pending.pop()] - reached:
            reached.add(target)
            pending.append(target)
    return reached


def score_action(action, owned):
    name = action.get("qualifiedName") or action["@id"]
    members = owned[action["@id"]]
    member_ids = {member["@id"] for member in members}
    transition_successions = {member["succession"]["@id"] for member in members
                              if member["@type"] == "TransitionUsage" and member.get("succession")}
    pending = list(members)
    inline_ifs = 0
    calls = []
    while pending:
        member = pending.pop()
        kind = member["@type"]
        if kind == "ActionDefinition":
            continue
        # shortcut: expect explicit, sequential routing at definition scope until scoring supports parallel or nested graphs.
        if (kind in {"ForkNode", "JoinNode", "PerformActionUsage", "TerminateActionUsage"}
                or kind.endswith("LoopActionUsage")
                or (kind == "TransitionUsage" and member["@id"] not in member_ids)
                or (kind == "SuccessionAsUsage" and member["@id"] not in member_ids
                    and member["@id"] not in transition_successions)):
            raise ValueError(f"{name}: unsupported control flow ({kind})")
        if kind == "IfActionUsage":
            inline_ifs += 1
        if kind == "ActionUsage":
            calls.extend(ref["@id"] for ref in member.get("actionDefinition", []))
        pending.extend(owned[member["@id"]])

    edges = [(endpoint(edge, "source"), endpoint(edge, "target"))
             for edge in members if edge["@type"] in EDGE_KINDS]
    sources = {source for source, _ in edges}
    targets = {target for _, target in edges}
    nodes = sources | targets
    routing_members = {member["@id"] for member in members if member["@type"] in ROUTING_NODES}
    if edges:
        entries, exits = sources - targets, targets - sources
        if (len(entries) != 1 or len(exits) != 1
                or reached_from(next(iter(entries)), edges) != nodes
                or reached_from(next(iter(exits)), [(v, u) for u, v in edges]) != nodes):
            raise ValueError(f"{name}: expected one connected routing graph with one entry and one exit")
        if routing_members - nodes:
            raise ValueError(f"{name}: action or control node outside the routing graph")
    elif len(routing_members) > 1:
        raise ValueError(f"{name}: unsupported control flow (unordered routing nodes)")
    routing = len(edges) - len(nodes) + 2 if edges else 1
    return routing + inline_ifs, len(nodes), len(edges), inline_ifs, calls


def report_complexity(graph):
    owned = defaultdict(list)
    for element in graph:
        owned[(element.get("owner") or {}).get("@id")].append(element)
    actions = [element for element in graph
               if element["@type"] == "ActionDefinition" and not element.get("isLibraryElement")]
    scores = {action["@id"]: score_action(action, owned) for action in actions}

    def expanded(action_id, ancestors):
        if action_id in ancestors:
            raise ValueError(f"Recursive action call at {action_id}")
        if action_id not in scores:
            raise ValueError(f"Missing model action definition for {action_id}")
        score, _, _, _, calls = scores[action_id]
        return score + sum(expanded(call, ancestors | {action_id}) - 1 for call in calls)

    failures = 0
    for action in actions:
        action_id = action["@id"]
        name = action.get("qualifiedName") or action_id
        score, nodes, edges, inline_ifs, _ = scores[action_id]
        print(f"{name}: {score} ({nodes} routing nodes, {edges} routing edges, {inline_ifs} inline ifs)",
              flush=True)
        if name == UC01_ROOT:
            print(f"UC01 expanded workflow complexity: {expanded(action_id, set())}", flush=True)
        if score > LIMIT:
            print(f"error[workflow-complexity]: {name} (line {action.get('sysx:sourceLine', '?')}) "
                  f"scores {score}, maximum {LIMIT}.", file=sys.stderr)
            failures += 1
    print(f"Workflow complexity check: {len(actions)} action definitions, {failures} over {LIMIT}.", flush=True)
    return failures


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cyclomatic", action="store_true",
                        help="Use the per-action cyclomatic gate")
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable for --cyclomatic")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    try:
        if not args.cyclomatic:
            return int(bool(check_mci(root, root)))

        from check_model import export_graph

        sources = sorted((root / "model").rglob("*.sysml"))
        if not sources:
            raise ValueError("No SysML model files found.")
        with TemporaryDirectory(prefix="syseng-workflow-complexity-") as directory:
            graph = export_graph(args.sysml, root, Path(directory), sources)
        return int(bool(report_complexity(graph)))
    except (OSError, RuntimeError, subprocess.TimeoutExpired, ValueError, KeyError, TypeError) as error:
        print(f"error[workflow-complexity]: {error}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
