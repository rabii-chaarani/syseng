"""Verify the UC02 save callback on the checked Go source."""

from hashlib import sha256
import json
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory

OWNER = Path("src/Syseng/broker/planning/owner_save.go")
TEST_PACKAGE = Path("tests/Syseng/broker")
TEST_SOURCE = TEST_PACKAGE / "planning_save_receipt_test.go"
MODULE = "github.com/rabii-chaarani/syseng/"
CASE = "TestGovernedPlanningSaveReturnsExactDurablePlan"
SITE = "SysengUC02Save::SaveAndReturn::saveCandidate"
BINDER = "site, provider := BindSysengUC02SaveSaveAndReturnSaveCandidateProvider("


def callback_position(source):
    lines = source.splitlines()
    registrations = [index for index, line in enumerate(lines) if line.strip() == BINDER]
    if len(registrations) != 1:
        raise ValueError("Could not identify the concrete UC02 save callback")
    index = registrations[0]
    if (index + 2 >= len(lines) or not lines[index + 1].lstrip().startswith("func(")
            or lines[index + 2].strip() != "providerCalls++"):
        raise ValueError("The checked UC02 save callback shape changed")
    line = lines[index + 2]
    return index + 3, len(line) - len(line.lstrip()) + 1


def verify_observation(stdout, coverage, source):
    passes = 0
    for line in stdout.splitlines():
        event = json.loads(line)
        if not isinstance(event, dict):
            raise ValueError("Go Planning witness emitted a non-object event")
        if (event.get("Package") == MODULE + TEST_PACKAGE.as_posix()
                and event.get("Test") == CASE and event.get("Action") == "pass"):
            passes += 1
    if passes != 1:
        raise ValueError("The retained UC02 SQLite acceptance test did not pass exactly once")

    lines = coverage.splitlines()
    if not lines or lines[0] != "mode: count":
        raise ValueError("The UC02 witness requires a count coverage profile")
    position = callback_position(source)
    hits = []
    for line in lines[1:]:
        region, _, count = line.rsplit(maxsplit=2)
        path, bounds = region.rsplit(":", maxsplit=1)
        if path == MODULE + OWNER.as_posix():
            start, end = (tuple(map(int, field.split("."))) for field in bounds.split(","))
            if start <= position < end:
                hits.append(int(count))
    if hits != [1]:
        raise ValueError("The UC02 owner callback did not execute exactly once")


def verify_uc02_provider_binding(root, go, action_bindings):
    if not (root / OWNER).is_file():
        return ()
    dispatches = [
        row for row in action_bindings
        if row["kind"] == "provider-dispatch" and row["site"]["scope"] == SITE
    ]
    if len(dispatches) != 1:
        raise ValueError("The UC02 owner requires one checked saveCandidate dispatch")

    inputs = tuple(root / path for path in (OWNER, TEST_SOURCE, Path(".opensysml-go.json")))

    def fingerprint():
        return tuple(sha256(path.read_bytes()).digest() for path in inputs)

    before = fingerprint()
    with TemporaryDirectory(prefix="syseng-uc02-save-witness-") as directory:
        profile = Path(directory) / "callback.cover"
        result = subprocess.run(
            [go, "test", "-mod=readonly", "-json", "-count=1", "-run", f"^{CASE}$",
             "-covermode=count", "-coverpkg=./" + OWNER.parent.as_posix(),
             "-coverprofile=" + str(profile), "./" + TEST_PACKAGE.as_posix()],
            cwd=root, capture_output=True, text=True, timeout=180,
        )
        if result.returncode != 0 or fingerprint() != before:
            raise ValueError("UC02 production owner witness failed or its checked inputs changed")
        verify_observation(result.stdout, profile.read_text(), inputs[0].read_text())
    return (SITE,)
