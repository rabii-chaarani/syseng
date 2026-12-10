#!/usr/bin/env python3
"""Native provisioning with independent installer and engineer keys."""
import argparse
import base64
import hashlib
import json
import os
import sqlite3
import subprocess
import tempfile
from pathlib import Path

from verify_native_design_route import DESIGN, PROBLEM, QUESTION, NativeClient
from verify_native_go import ENTRY, TOOL, make_snapshots, native_config

PROJECT = "native-source"
ENGINEER = "native-engineer"
NAMESPACE = "uc01-draft-rule-authority"


def canonical(value):
    return json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode()


def digest(data):
    return hashlib.sha256(data).hexdigest()


def b64(data):
    return base64.b64encode(data).decode()


class Signer:
    def __init__(self, openssl, path):
        self.openssl, self.path = openssl, path
        subprocess.run([openssl, "genpkey", "-algorithm", "ED25519", "-out", path], check=True)
        der = subprocess.check_output([openssl, "pkey", "-in", path, "-pubout", "-outform", "DER"])
        assert der[:12].hex() == "302a300506032b6570032100"
        self.public = b64(der[12:])

    def sign(self, domain, payload):
        body = canonical(payload)
        source = self.path.with_suffix(".message")
        source.write_bytes(("syseng/uc01/" + domain + "/v1\0").encode() + body)
        signature = subprocess.check_output([
            self.openssl, "pkeyutl", "-sign", "-rawin", "-inkey", self.path, "-in", source,
        ])
        source.unlink()
        return {"body": b64(body), "signature": b64(signature)}


def active_package(admin, engineer, scope, records, generation, rules=None, signing_key=None,
                   policy_scope=None, splice=None):
    enrollment = admin.sign("enrollment", {"project": PROJECT, "engineer": ENGINEER,
        "enrollment": "install-enrollment", "engineerKey": engineer.public})
    activation = f"activation-{generation}"
    default_rules = [{"id": "allow-one", "kind": "allow", "selectorKind": "element",
                      "selector": "Airflow::Draft"}]
    policy = (signing_key or engineer).sign("policy", {
        "project": PROJECT, "engineer": ENGINEER, "enrollment": "install-enrollment",
        "activation": activation, "policyID": "draft-policy", "revision": f"rules-{generation}",
        "snapshot": (policy_scope or scope)[0], "entry": (policy_scope or scope)[1],
        "rules": b64(canonical(default_rules if rules is None else rules)),
    })
    transition = admin.sign("transition", {"generation": generation, "project": PROJECT,
        "recordsPath": str(records), "status": "active", "activation": activation,
        "enrollmentDigest": digest(canonical(enrollment)), "policyDigest": digest(canonical(policy))})
    return {"enrollment": enrollment, "policy": splice or policy, "transition": transition}


def retire_package(admin, records, generation):
    return {"transition": admin.sign("transition", {"generation": generation, "project": PROJECT,
        "recordsPath": str(records), "status": "retired", "activation": "activation-2",
        "enrollmentDigest": "", "policyDigest": ""})}


def build(args, place, admin, scope, bundle, generation, uid=None):
    build_pins = {
        "draftRuleInstallRoot": admin.public, "draftRuleInstallGeneration": str(generation),
        "draftRuleInstallDigest": digest(base64.b64decode(bundle["transition"]["body"])),
        "draftRuleInstallerUID": str(os.geteuid() if uid is None else uid),
        "draftRuleProject": PROJECT, "draftRuleSnapshot": scope[0], "draftRuleEntry": scope[1],
    }
    flags = " ".join(f"-X main.{name}={value}" for name, value in build_pins.items())
    subprocess.run([args.go, "build", "-ldflags", flags, "-o", place, "./src/Syseng/cmd/syseng"],
                   cwd=args.project, check=True)
    return place


def provision(binary, records, package, path, expected_error=None):
    path.write_bytes(canonical(package))
    result = subprocess.run([binary, "provision-draft-rules", "-records", records, "-package", path],
                            text=True, capture_output=True, check=False)
    if expected_error:
        assert result.returncode != 0 and expected_error in result.stderr, result
    else:
        assert result.returncode == 0, f"native installer did not provision signed rules: {result.stderr}"
    assert "engineerKey" not in result.stdout + result.stderr
    return path


def stored(records):
    with sqlite3.connect(f"file:{records}?mode=ro", uri=True) as db:
        rows = db.execute("SELECT payload FROM project_records WHERE project_id=? AND record_type=?",
                          (PROJECT, NAMESPACE)).fetchall()
    assert len(rows) <= 1
    return rows[0][0] if rows else None


def restart(binary, config, evidence, state, exercise=False):
    env = dict(os.environ, SYSENG_ENABLE_NATIVE_DESIGN="1")
    with evidence.open("wb") as log:
        child = subprocess.Popen([binary, "host", "-config", config], env=env,
                                 stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=log)
        client = NativeClient(child)
        try:
            tools = client.initialize()
            assert TOOL in tools and DESIGN in tools, tools.keys()
            if exercise:
                question = client.call(DESIGN, PROBLEM)["result"]
                assert question.get("structuredContent") == QUESTION, question
                generated = client.call(TOOL, {"model": {"snapshotKey": "and", "modelEntry": ENTRY},
                                               "targetLanguage": "Go"})["result"]
                assert generated.get("structuredContent", {}).get("files"), generated
        finally:
            client.close()
    lines = [json.loads(line) for line in evidence.read_text().splitlines() if '"sysengNativeDraftAuthority"' in line]
    assert lines == [{"sysengNativeDraftAuthority": state}], lines
    assert "engineerKey" not in evidence.read_text()


def acceptance(args, root):
    admin = Signer(args.openssl, root/"admin.key")
    engineer = Signer(args.openssl, root/"engineer.key")
    foreign = Signer(args.openssl, root/"foreign.key")
    _, snapshots = make_snapshots(root, args.git)
    scope = (snapshots[0]["CommitID"], ENTRY)
    config = native_config(root, args, snapshots)
    config["Policies"].append({**config["Policies"][0], "Operation": DESIGN, "RequiredTool": DESIGN,
                               "Workflow": "NativeDesign", "Step": "Design", "RequiredStep": "Design"})
    records = Path(config["RecordsPath"])
    config_path = root/"native.json"
    config_path.write_bytes(canonical(config))
    package_path = root/"signed.json"

    first = active_package(admin, engineer, scope, records, 1)
    former_binary = build(args, root/"old-syseng", admin, scope, first, 1)
    provision(former_binary, records, first, package_path)
    stale_db = root/"old.sqlite"
    with sqlite3.connect(records) as before, sqlite3.connect(stale_db) as after:
        before.backup(after)

    current = active_package(admin, engineer, scope, records, 2)
    binary = build(args, root/"current-syseng", admin, scope, current, 2)
    provision(binary, records, current, package_path)
    provision(binary, records, current, package_path)
    assert stored(records) == canonical(current)
    restart(binary, config_path, args.evidence/"valid-host.log", "current", exercise=True)
    restart(binary, config_path, args.evidence/"restarted-host.log", "current")
    assert stored(records) == canonical(current)

    retired = retire_package(admin, records, 3)
    retired_binary = build(args, root/"retired-syseng", admin, scope, retired, 3)
    provision(retired_binary, records, retired, package_path)
    restart(retired_binary, config_path, args.evidence/"retired-host.log", "retired")
    assert stored(records) == canonical(retired)
    provision(retired_binary, records, current, package_path, "protected deployment")
    restart(binary, config_path, args.evidence/"superseded-host.log", "unavailable")

    records.write_bytes(stale_db.read_bytes())
    restart(binary, config_path, args.evidence/"stale-host.log", "unavailable")
    records.unlink()
    restart(binary, config_path, args.evidence/"missing-host.log", "unavailable")
    assert stored(records) is None
    provision(binary, records, current, package_path)
    tampered = canonical(active_package(admin, foreign, scope, records, 2))
    with sqlite3.connect(records) as db:
        db.execute("UPDATE project_records SET payload=? WHERE record_type=?", (tampered, NAMESPACE))
    restart(binary, config_path, args.evidence/"corrupt-host.log", "unavailable")

    negatives = [
        ("wrong-engineer", active_package(admin, engineer, scope, records, 2, signing_key=foreign), "engineer signature"),
        ("foreign-scope", active_package(admin, engineer, scope, records, 2, policy_scope=("foreign", ENTRY)), "registered scope"),
        ("malformed", active_package(admin, engineer, scope, records, 2, rules=[
            {"id": "bad", "kind": "allow", "selectorKind": "unrecognized", "selector": "X"}]), "draft rule"),
        ("spliced", active_package(admin, engineer, scope, records, 2, splice=first["policy"]), "policy digest"),
    ]
    for name, package, error in negatives:
        negative = build(args, root/name, admin, scope, package, 2)
        provision(negative, records, package, package_path, error)
        assert stored(records) == tampered
    refused = build(args, root/"unprivileged", admin, scope, current, 2, uid=os.geteuid()+1)
    provision(refused, records, current, package_path, "protected installer")
    assert stored(records) == tampered


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for flag in ("project", "go", "git", "sysml", "openssl", "evidence"):
        parser.add_argument(f"--{flag}", type=Path, required=True)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="uc01p-", dir="/private/tmp") as work:
        acceptance(args, Path(work))
    print("Native protected rule provisioning acceptance passed.", flush=True)


if __name__ == "__main__":
    main()
