"""Execute the modeled portions of canonical verification cases."""

import argparse
from collections import defaultdict
from dataclasses import dataclass, replace
from hashlib import sha256
import json
from pathlib import Path
import re
import shutil
import subprocess
from tempfile import TemporaryDirectory

from check_model import export_graph
from check_uc01_workflow import run_sysml


TESTS = Path(__file__).resolve().parent
ROOT = TESTS.parents[1]
MODEL = ROOT / "model"
VERIFICATION = MODEL / "verification"
DOCUMENTED = {"VC-UC03-03"}
VERDICTS = {f"[VerdictKind::{value}]": value for value in ("pass", "fail", "inconclusive")}
MARKER = re.compile(r"^\[trace\] materialize: (beginScope|endScope) #\d+$")
ASSIGN_MARKER = re.compile(r"^\[trace\]\s+stmt assign (captureStarted|captureComplete)$")
TOKEN = re.compile(r"^\[trace\] step \d+: token \d+@(\w+)\b")


def model_sources():
    return sorted(MODEL.rglob("*.sysml"))


def file_digest(path):
    return sha256(path.read_bytes()).hexdigest()


def model_digest():
    combined = sha256()
    for path in model_sources():
        combined.update(path.relative_to(ROOT).as_posix().encode() + b"\0")
        combined.update(sha256(path.read_bytes()).digest())
    return combined.hexdigest()


def fixtures_for(scope):
    return [TESTS / scope["fixture"], *(TESTS / name for name in scope.get("fixtureDependencies", ()))]


def fixture_digest(scope):
    fixture = sha256()
    paths = [TESTS / "Stage9_scenarios.json", *fixtures_for(scope)]
    if "provider" in scope:
        paths.append(TESTS / scope["provider"]["bindings"])
    for path in paths:
        fixture.update(path.relative_to(ROOT).as_posix().encode() + b"\0")
        fixture.update(sha256(path.read_bytes()).digest())
    return fixture.hexdigest()


def bound_provider(scope):
    if "provider" not in scope:
        return [str(MODEL)], ""
    provider = scope["provider"]
    workflow = ROOT / provider["workflow"]
    source = workflow.read_text(encoding="utf-8")
    bindings = json.loads((TESTS / provider["bindings"]).read_text())
    for action, body in bindings.items():
        # Each supported boundary usage contains only parameter bindings in the approved model.
        pattern = r"(\baction " + re.escape(action) + r"\s*:[^{}]+\{[^{}]*)(\})"
        source, count = re.subn(pattern, lambda m: m[1] + "\n" + body + "\n        " + m[2], source)
        if count != 1:
            raise ValueError(f"Expected one provider boundary in {workflow}: {action}")
    return [str(path) for path in model_sources() if path != workflow], source


def resolved_name(element, graph):
    parts = []
    while element and element.get("declaredName"):
        parts.append(element["declaredName"])
        element = graph.get((element.get("owner") or {}).get("@id"))
    return "::".join(reversed(parts))


def modeled_bindings(graph, required, links=None):
    cases = {}
    for element in graph.values():
        case_id = element.get("declaredShortName")
        if element["@type"] == "VerificationCaseDefinition" and case_id and case_id.startswith("VC-"):
            if case_id in cases.values():
                raise ValueError(f"Duplicate canonical case {case_id}")
            cases[element["@id"]] = case_id

    bindings = {}
    for link in links if links is not None else execution_links(graph):
        clients, suppliers = link.get("client", ()), link.get("supplier", ())
        if len(clients) != 1 or len(suppliers) != 1:
            raise ValueError("Modeled verification needs exactly one case and one procedure")
        case_id = cases.get(clients[0]["@id"])
        supplier = graph.get(suppliers[0]["@id"], {})
        if case_id not in required or case_id in DOCUMENTED or case_id in bindings:
            raise ValueError(f"Unexpected or duplicate modeled verification case {case_id}")
        if supplier.get("@type") != "AnalysisCaseDefinition":
            raise ValueError(f"{case_id} must link to an analysis definition")
        owner = graph.get((supplier.get("owner") or {}).get("@id"), {})
        document = owner.get("sysx:sourceDocument") or supplier.get("sysx:sourceDocument")
        use_case = case_id.split("-")[1]
        if (not document or VERIFICATION / use_case not in (ROOT / document).resolve().parents
                or not (ROOT / document).name.startswith(use_case + "_execution")):
            raise ValueError(f"{case_id} must link to its verification execution unit, got {document}")
        bindings[case_id] = resolved_name(supplier, graph)

    if bindings.keys() != required:
        raise ValueError(f"Missing modeled verification cases {sorted(required - bindings.keys())}")
    return bindings, set(cases.values())


def execution_links(graph):
    return [
        link for link in graph.values() if link["@type"] == "Dependency"
        and (link.get("declaredName") or "").startswith("modeledVerification")
    ]


def check_mapping_controls(graph, required):
    links = execution_links(graph)
    case = next(link["client"][0] for link in links)
    for invalid in (links[1:], links + links[:1], [dict(links[0], supplier=[case]), *links[1:]]):
        try:
            modeled_bindings(graph, required, invalid)
        except ValueError:
            continue
        raise AssertionError("Accepted a missing, duplicate or wrong-type verification mapping")


@dataclass(frozen=True)
class Evidence:
    case_id: str
    scenario: str
    command: tuple
    model: str
    fixture: str
    tool: str
    report: str

    def identity(self):
        return (self.case_id, self.scenario, self.command, self.model, self.fixture, self.tool,
                sha256(self.report.encode()).hexdigest())

    def check(self):
        return json.loads(self.report)["checks"][0]

    def values(self):
        pins = self.check()["values"]
        values = {pin["name"]: pin["value"] for pin in pins}
        if len(pins) != len(values):
            raise ValueError(f"{self.case_id}: duplicate observation pin")
        return values

    def verdict(self):
        return VERDICTS[self.values()["verdict"]]

    def summary(self):
        case, scenario, command, model, fixture, tool, report = self.identity()
        return {"case": case, "scenario": scenario, "command": command, "model_sha256": model,
                "fixture_sha256": fixture, "tool_sha256": tool, "report_sha256": report,
                "verdict": self.verdict(), "observations": self.values()}


def execute(sysml, case_id, scope, scenario, procedure, revision, tool):
    fixture_hash = fixture_digest(scope)
    subject = scope["subject"]
    flags = ["-trace", "-schedule", "declared"] if scope.get("timed") else []
    model_paths, source = bound_provider(scope)
    call = f'{procedure}({scenario["args"]}) {subject}'
    command = (str(sysml), "-no-record-cache", "-warnings-as-errors", "-format", "json",
               "-instantiate", subject, *flags, "-analysis", call, *model_paths,
               *map(str, fixtures_for(scope)), *(["-"] if source else []))
    result = run_sysml(command, source)
    report = json.loads(result.stdout)
    if result.returncode or report.get("exit") != 0 or report.get("errors") or report.get("diagnostics"):
        raise RuntimeError(f"{case_id} {scenario['name']} failed to execute\n{result.stderr}\n"
                           f"{report.get('diagnostics') or report.get('errors') or report.get('checks')}")
    check, = report["checks"]
    if check["subject"].split("(")[0] != procedure or check["status"] != "holds":
        raise RuntimeError(f"{case_id} {scenario['name']}: unexpected solver report {check['subject']}")
    evidence = Evidence(case_id, scenario["name"], command, revision, fixture_hash, tool, result.stdout)
    evidence.verdict()
    if fixture_digest(scope) != fixture_hash:
        raise RuntimeError(f"{case_id}: fixture changed during execution")
    return evidence


def bounded_trace(evidence, names):
    lines = evidence.check()["lines"]
    values = evidence.values()
    declared = "captureStarted" in values
    pattern, expected = ((ASSIGN_MARKER, ["captureStarted", "captureComplete"]) if declared
                         else (MARKER, ["beginScope", "endScope"]))
    markers = [(index, marker[1]) for index, line in enumerate(lines) if (marker := pattern.match(line))]
    if (values.get("captureComplete") != "true" or (declared and values["captureStarted"] != "true")
            or [name for _, name in markers] != expected):
        return False, []
    start, end = (index for index, _ in markers)
    steps = [event[1] for line in lines[start + 1:end] if (event := TOKEN.match(line)) and event[1] in names]
    return True, steps


def score_trace(sysml, scope, evidence, receipt, expected_steps=None):
    if (evidence.identity() != receipt or evidence.model != model_digest()
            or evidence.fixture != fixture_digest(scope) or evidence.tool != file_digest(sysml)):
        raise ValueError("Trace evidence does not belong to this case, run or model snapshot")
    complete, steps = bounded_trace(evidence, scope["trace"]["events"])
    event_argument = lambda events: f'({", ".join(map(json.dumps, events))})'
    arguments = f'{str(complete).lower()}, {event_argument(steps)}'
    if expected_steps is not None:
        arguments += ", " + event_argument(expected_steps)
    scenario = {"name": evidence.scenario + " trace", "args": arguments}
    judged = execute(sysml, evidence.case_id, scope, scenario, scope["trace"]["evaluator"],
                     evidence.model, evidence.tool)
    return judged, steps


def changed_trace(evidence, transform):
    report = json.loads(evidence.report)
    check, = report["checks"]
    check["lines"] = transform(check["lines"])
    return replace(evidence, report=json.dumps(report))


def check_trace_controls(sysml, scope, evidence):
    names = scope["trace"]["events"]

    def altered(lines, reverse):
        indices = [i for i, line in enumerate(lines) if (match := TOKEN.match(line)) and match[1] in names]
        if reverse:
            for i, line in zip(indices, [lines[i] for i in reversed(indices)]):
                lines[i] = line
        else:
            lines.insert(indices[0], lines[indices[0]])
        return lines

    controls = (
        ("reordered", lambda lines: altered(lines, True), "fail"),
        ("duplicate", lambda lines: altered(lines, False), "fail"),
        ("truncated", lambda lines: [line for line in lines if "materialize: endScope" not in line], "inconclusive"),
    )
    for label, transform, expected in controls:
        changed = changed_trace(evidence, transform)
        judged, _ = score_trace(sysml, scope, changed, changed.identity())
        assert judged.verdict() == expected, (label, judged.verdict())
    try:
        score_trace(sysml, scope, replace(evidence, scenario="different run"), evidence.identity())
    except ValueError:
        return
    raise AssertionError("Accepted trace evidence under a different invocation identity")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report", type=Path)
    args = parser.parse_args()
    enrollment = json.loads((TESTS / "Stage9_scenarios.json").read_text())
    sysml = Path(shutil.which("sysml")).resolve()
    version = subprocess.check_output([str(sysml), "--version"], text=True).splitlines()[0]
    if version != "sysml v0.13.0":
        raise RuntimeError(f"Stage 9 requires OpenSysML 0.13.0, found {version}")
    tool, revision = file_digest(sysml), model_digest()
    with TemporaryDirectory(prefix="syseng-stage9-bindings-") as directory:
        graph = {e["@id"]: e for e in export_graph(str(sysml), ROOT, Path(directory), model_sources())}
    required = set(enrollment)
    bindings, canonical_cases = modeled_bindings(graph, required)
    if len(canonical_cases) != 63 or required != canonical_cases - DOCUMENTED:
        raise ValueError("Expected one modeled or documented disposition for each of the 63 canonical cases")
    check_mapping_controls(graph, required)
    del graph

    results = defaultdict(list)
    for case_id, scope in enrollment.items():
        for scenario in scope["scenarios"]:
            evidence = execute(sysml, case_id, scope, scenario, bindings[case_id], revision, tool)
            expected = scenario.get("verdict", "pass")
            assert evidence.verdict() == expected, (case_id, scenario["name"], evidence.values())
            record = evidence.summary()
            if "trace" in scope:
                judged, steps = score_trace(sysml, scope, evidence, evidence.identity(), scenario.get("expectedTrace"))
                assert judged.verdict() == expected, (case_id, scenario["name"], judged.values())
                record["trace"] = {"steps": steps, "judgment": judged.summary()}
                if case_id == "VC-UC02-10":
                    check_trace_controls(sysml, scope, evidence)
            results[case_id].append(record)
        print(f"{case_id}: {len(results[case_id])} modeled scenarios checked", flush=True)

    if model_digest() != revision or file_digest(sysml) != tool:
        raise RuntimeError("The reviewed model or tool changed during the run")
    if args.report:
        report = {"model_sha256": revision, "tool_sha256": tool, "tool_version": version,
                  "canonical_cases": sorted(canonical_cases), "bindings": bindings, "results": results}
        args.report.write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
