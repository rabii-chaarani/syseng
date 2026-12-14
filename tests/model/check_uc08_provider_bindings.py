"""Verify concrete UC08 callback execution against checked generated bindings."""

from collections import Counter
from hashlib import sha256
import json
from pathlib import Path
import subprocess

OWNER = Path("src/Syseng/broker/modelReviewAndExecution/scenario.go")
TEST_PACKAGE = Path("tests/Syseng/broker/modelReviewAndExecution/UC08")
TEST_SOURCE = TEST_PACKAGE / "admitted_scenario_test.go"
PACKAGE = "github.com/rabii-chaarani/syseng/" + TEST_PACKAGE.as_posix()
CASE = "TestAdmittedScenarioOwner/completed_repeated_observations"
MARKER = "UC08_PROVIDER_WITNESS "
SITES = tuple(
    "SysengUC08Workflow::ExerciseScenarioWorkflow::" + name
    for name in ("readModel", "resolveSelection", "checkInputs", "checkStartBehaviour", "runScenario")
)


def verify_witness(stdout, action_bindings):
    witnesses = []
    passes = 0
    for line in stdout.splitlines():
        event = json.loads(line)
        if not isinstance(event, dict):
            raise ValueError("Go owner witness emitted a non-object event")
        if event.get("Package") != PACKAGE or event.get("Test") != CASE:
            continue
        if event.get("Action") == "pass":
            passes += 1
        if event.get("Action") == "output":
            _, marker, body = event.get("Output", "").partition(MARKER)
            if marker:
                witnesses.append(json.loads(body))
    if passes != 1 or witnesses != [list(SITES)]:
        raise ValueError("UC08 owner callback evidence is missing, duplicated or out of order")
    verified_rows = Counter(
        row["site"]["scope"] for row in action_bindings if row["kind"] == "provider-dispatch"
    )
    if any(verified_rows[site] != 1 for site in SITES):
        raise ValueError("UC08 owner witness does not match one checked dispatch binding per site")
    return SITES


def verify_uc08_provider_bindings(root, go, action_bindings):
    if not (root / OWNER).is_file():
        return ()
    inputs = [root / relative for relative in (OWNER, TEST_SOURCE, Path(".opensysml-go.json"))]

    def fingerprint():
        return tuple(sha256(path.read_bytes()).digest() for path in inputs)

    before = fingerprint()
    result = subprocess.run(
        [go, "test", "-json", "-count=1", "-run", "^TestAdmittedScenarioOwner$/^completed_repeated_observations$",
         "./" + TEST_PACKAGE.as_posix()],
        cwd=root, capture_output=True, text=True, timeout=180,
    )
    if result.returncode != 0 or fingerprint() != before:
        raise ValueError("UC08 production owner witness failed or its checked inputs changed")
    return verify_witness(result.stdout, action_bindings)
