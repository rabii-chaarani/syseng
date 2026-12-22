"""Run isolated owner tests and check concrete Go coverage blocks."""

from hashlib import sha256
import json
import os
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory

MODULE = "github.com/rabii-chaarani/syseng/"
BROKER = "src/Syseng/broker"
DESIGN = BROKER + "/designControl"
EARLY = tuple("SysengUC01EarlySimulation::RunRequestedEarlySimulation::" + site for site in
              ("observeIntent", "selectScenario", "admitExecution", "launchScenario", "observeTerminal"))
FIRST = (
    "SysengUC01InitialScheduleSelection::FirstNeedsScheduleSelection::resolvingSelection::resolve::readPreflight",
    "SysengUC01InitialScheduleOrder::OrderFirstNeedsSchedule::compareAndInitialize",
    "SysengUC01InitialScheduleCurrent::ReadCurrentFirstNeedsSchedule::read",
    "SysengUC01InitialScheduleRecovery::FirstNeedsScheduleRecovery::verifyingRecovery::lookup::observe",
)


DRAFT = tuple("SysengUC01Governed" + scope + "::" + step for scope, steps in (
    ("DraftPreparation::RunGovernedDraftContinuation", ("readPreparation", "evaluateRules", "prepareEffect")),
    ("DraftWrite::CommitGovernedDraft", ("commit", "readCommitted")),
    ("ValidationRegistration::SettlePreparedDraftRegistration", ("identify", "register", "selectRead", "readRegistration")),
    ("ValidationRun::RegisterAndObserveDraftValidation", ("identifyValidation", "observe")),
) for step in steps)


def require_pass(stdout, package, test):
    events = [json.loads(line) for line in stdout.splitlines()]
    actions = [e["Action"] for e in events if e["Package"] == package and e.get("Test") == test]
    if actions.count("pass") != 1 or "fail" in actions or "skip" in actions:
        raise ValueError(f"Expected exactly one pass for {package}/{test}")


def hits(profile, path, position):
    lines = profile.splitlines()
    if not lines or lines[0] != "mode: count":
        raise ValueError("Expected a Go count profile")
    counts = []
    for line in lines[1:]:
        region, _, count = line.rsplit(maxsplit=2)
        file, bounds = region.rsplit(":", 1)
        if file == path:
            start, end = (tuple(map(int, pair.split("."))) for pair in bounds.split(","))
            if start <= position < end:
                counts.append(int(count))
    if len(counts) != 1 or counts[0] < 1:
        raise ValueError(f"No unique executed block at {path}:{position}")
    return counts[0]


def pinned(root, name, expected):
    path = root / name
    if path.resolve(strict=True) != path or sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError(f"Changed owner evidence input: {name}")
    return path


def managed_overlay(root):
    replacements = {}
    for name, digest in (("initializer", "89e3d1e804badc7028f252a5fc5b69266a2303737ceffeceb0876de6fd0e9510"),
                         ("controls", "a878f09b7803a1be759bbb2a2c18018f031614eb5090aa6fc963057f0f4c0b3b")):
        fixture = pinned(root, f"tests/Syseng/broker/managed/{name}.go.txt", digest)
        replacements[str(root / BROKER / f"{name}_test.go")] = str(fixture)
    return {"Replace": replacements}


def run_case(root, go, package, test, owners, overlay=None, *, sysml=None):
    with TemporaryDirectory(prefix="syseng-owner-") as directory:
        profile = Path(directory) / "run.cover"
        pattern = "/".join(f"^{part}$" for part in test.split("/"))
        cmd = [go, "test", "-mod=readonly", "-count=1", "-json", "-covermode=count",
               "-coverprofile=" + str(profile), "-coverpkg=" + ",".join("./" + p for p in owners),
               "-run", pattern]
        if overlay:
            file = Path(directory) / "managed.json"
            file.write_text(json.dumps(overlay))
            cmd.extend(["-overlay", str(file)])
        env = dict(os.environ, TMPDIR="/private/tmp")
        if sysml is not None:
            # The Go owner fixture locates the pinned CLI by name.
            (Path(directory) / "sysml").symlink_to(sysml)
            env["PATH"] = directory + os.pathsep + env.get("PATH", os.defpath)
        result = subprocess.run([*cmd, "./" + package], cwd=root, capture_output=True, text=True,
                                env=env, timeout=360)
        if result.returncode:
            raise ValueError(f"Owner test failed: {test}\n{result.stderr or result.stdout[-1200:]}")
        require_pass(result.stdout, MODULE + package, test)
        return profile.read_text()


# Positions refer to the reviewed binder, callback operation and map insertion.
EARLY_POINTS = (("early_providers", 60, 65, 69), ("early_providers", 73, 79, 83),
                ("early_effects", 12, 21, 30), ("early_effects", 34, 42, 61),
                ("early_effects", 65, 71, 81))
FIRST_POINTS = (("first_needs_providers", 12, 15, 18), ("first_needs_providers", 22, 26, 29),
                ("first_needs_providers", 33, 36, 39), ("first_needs_providers", 40, 43, 46))
DRAFT_POINTS = (
    ("governed_providers", 15, 21, 27), ("governed_providers", 28, 35, 43),
    ("governed_providers", 44, 53, 56), ("governed_providers", 80, 99, 106),
    ("governed_providers", 107, 126, 129), ("governed_validation", 12, 19, 23),
    ("governed_validation", 24, 32, 35), ("governed_validation", 36, 43, 46),
    ("governed_validation", 47, 58, 61), ("governed_validation", 64, 72, 75),
    ("governed_validation", 76, 89, 92),
)
PIN = {
    "governed_providers": "ffdbf08cb53bdf914962c9b7b3e1c6d7265d7d95ab7159080256eabe8c9b8d92",
    "governed_validation": "94bf0aa5cd1c4bbbdd151fd16d09cd28c1e40c98ca001e7db12d833080482af3",
    "governed_invocation": "865c724275852722e9bf5f43dfe0ab182feeeaac7e6512b870e516d713bb63ee",
    "governed_effect": "46e0a3561eaff089b56ca9e62c4f77e8b2d53cedfa110ef141b84ab678e3f28e",
    "draft_flow_test": "4bc73d041cecc1343644fbf5df5e53266ef78ab62296d35ba3a7c786d0cf4a7a",
    "registered_draft": "9d2c9919fe0a129114a39fa08bd691334ee5c903019e1a38e06c4a021484708e",
    "early_effects": "45d382b37ce46a3070d31e23400b3f66a31e8ab5877f7feea46e3ce658e6043f",
    "early_providers": "8007dc36f70baf8ec16af9b4e51793dee8e719f8a069a508043fa25671b331ce",
    "first_needs_providers": "7cfdd08b074bbfe2cb64e344dd85b1e5541feab3573d6dd8fca343ca1c3d1915",
}


def verify_callbacks(root, go, evidence, sites, rows, *, sysml=None):
    if sites == EARLY:
        package, test, points, overlay = DESIGN, "TestAuthenticatedEarlySimulationUsesTypedPortAndRetainsStartOnTerminalLoss", EARLY_POINTS, None
        pinned(root, DESIGN + "/early_providers_test.go", "9f9e383edc5c9542a274cf2467bccc3cab38418545adb4a98aa16c3e698233cb")
    elif sites == FIRST:
        package, test, points, overlay = BROKER, "TestManagedFirstUse/commit_and_recheck", FIRST_POINTS, managed_overlay(root)
    elif sites == DRAFT:
        package, test, points, overlay = BROKER + "/projectRecords", "TestDesignFlow/provider_ack_loss", DRAFT_POINTS, None
        for folder, stem in ((DESIGN, "governed_invocation"), (DESIGN, "registered_draft"),
                             (package, "governed_effect"), (package, "draft_flow_test")):
            pinned(root, f"{folder}/{stem}.go", PIN[stem])
    else:
        raise ValueError("Unknown UC01 provider family")
    if len(points) != len(sites) or any(
            sum(row["kind"] == "provider-dispatch" and row["site"]["scope"] == site
                for row in rows) != 1 for site in sites):
        raise ValueError("Missing or ambiguous UC01 provider")
    profile = run_case(root, go, package, test, [DESIGN], overlay, sysml=sysml)
    for site, (stem, binder, body, install) in zip(sites, points):
        path = f"{DESIGN}/{stem}.go"
        lines = pinned(root, path, PIN[stem]).read_text().splitlines()
        symbol = "Bind" + "".join(part[0].upper() + part[1:] for part in site.split("::")) + "Provider("
        if not lines[binder - 1].endswith(symbol):
            raise ValueError(f"Wrong provider registration for {site}")
        observed = {}
        for line in (binder, body, install):
            text = lines[line - 1]
            observed[line] = hits(profile, MODULE + path, (line, len(text) - len(text.lstrip()) + 1))
        evidence[site] = {"test": package + "/" + test, "file": path, "source": PIN[stem],
                          "blocks": observed, "binder": symbol[:-1],
                          "profile": sha256(profile.encode()).hexdigest()}
    return sites


def operation(root, profile, file, statement):
    path = BROKER + "/" + file
    data = (root / path).read_bytes()
    # A preceding line can disambiguate a repeated return. Check the return itself.
    lines = data.decode().splitlines()
    expected = statement.splitlines()
    matches = [(n, len(line) - len(line.lstrip()) + 1)
               for n, line in enumerate(lines, 1)
               if n >= len(expected) and [s.strip() for s in lines[n-len(expected):n]] == expected]
    if len(matches) != 1:
        raise ValueError(f"Expected one reviewed operation in {path}: {statement}")
    count = hits(profile, MODULE + path, matches[0])
    return {"file": path, "source": sha256(data).hexdigest(), "line": matches[0][0],
            "statement": statement, "blockHits": count}
