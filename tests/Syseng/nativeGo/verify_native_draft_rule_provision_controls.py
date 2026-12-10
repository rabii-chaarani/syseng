#!/usr/bin/env python3
"""Additional installer signature, exact scope, and SQLite serialization controls."""
import argparse
import base64
import json
import sqlite3
import subprocess
import tempfile
from pathlib import Path

from verify_native_draft_rule_provision import (
    DESIGN, ENTRY, NAMESPACE, Signer, active_package, build, canonical, digest,
    make_snapshots, native_config, provision, restart, retire_package, stored,
)


def replace_transition(admin, package, **changes):
    result = dict(package)
    fields = json.loads(base64.b64decode(result["transition"]["body"]))
    fields.update(changes)
    result["transition"] = admin.sign("transition", fields)
    return result


def command(binary, records, package_path):
    return [binary, "provision-draft-rules", "-records", records, "-package", package_path]


def exercise(args, root):
    admin = Signer(args.openssl, root/"admin.key")
    engineer = Signer(args.openssl, root/"engineer.key")
    foreign = Signer(args.openssl, root/"foreign.key")
    _, snapshots = make_snapshots(root, args.git)
    scope = (snapshots[0]["CommitID"], ENTRY)
    records = root/"records.sqlite"
    active = active_package(admin, engineer, scope, records, 1)

    unsigned_change = dict(active)
    policy = dict(active["policy"])
    body = json.loads(base64.b64decode(policy["body"]))
    body["rules"] = base64.b64encode(canonical([])).decode()
    policy["body"] = base64.b64encode(canonical(body)).decode()
    unsigned_change["policy"] = policy
    unsigned_change = replace_transition(admin, unsigned_change, policyDigest=digest(canonical(policy)))
    negatives = [
        ("wrong-installer", replace_transition(foreign, active), "installer signature"),
        ("changed-rule-bytes", unsigned_change, "engineer signature"),
        ("foreign-entry", active_package(admin, engineer, scope, records, 1,
                                        policy_scope=(scope[0], "model/decoy.sysml")), "registered scope"),
        ("foreign-project", replace_transition(admin, active, project="another-project"), "protected deployment"),
    ]
    for name, package, reason in negatives:
        binary = build(args, root/name, admin, scope, package, 1)
        provision(binary, records, package, root/"rejected.json", reason)
        assert not records.exists(), name

    active_binary = build(args, root/"active", admin, scope, active, 1)
    active_path = root/"active.json"
    active_path.write_bytes(canonical(active))
    parallel = [subprocess.Popen(command(active_binary, records, active_path),
                                 stdout=subprocess.PIPE, stderr=subprocess.PIPE) for _ in range(2)]
    for process in parallel:
        stdout, stderr = process.communicate(timeout=20)
        assert process.returncode == 0, (stdout, stderr)
    assert stored(records) == canonical(active)

    replay = replace_transition(admin, active, generation=2)
    replay_binary = build(args, root/"reactivation-attempt", admin, scope, replay, 2)
    provision(replay_binary, records, replay, root/"replay.json", "activation does not match its protected generation")
    assert stored(records) == canonical(active)

    retired = replace_transition(admin, retire_package(admin, records, 2), activation="activation-1")
    retired_binary = build(args, root/"retired", admin, scope, retired, 2)
    with sqlite3.connect(records) as db:
        db.executescript(f"""CREATE TRIGGER force_rollback AFTER UPDATE ON project_records
            WHEN NEW.record_type = '{NAMESPACE}' BEGIN
            SELECT RAISE(ABORT, 'injected provisioning transaction failure'); END;""")
    provision(retired_binary, records, retired, root/"retired.json", "injected provisioning transaction failure")
    assert stored(records) == canonical(active)
    with sqlite3.connect(records) as db:
        db.execute("DROP TRIGGER force_rollback")
    provision(retired_binary, records, retired, root/"retired.json")
    assert stored(records) == canonical(retired)
    config = native_config(root, args, snapshots)
    config["Policies"].append({**config["Policies"][0], "Operation": DESIGN, "RequiredTool": DESIGN,
                               "Workflow": "NativeDesign", "Step": "Design", "RequiredStep": "Design"})
    config_path = root/"native.json"
    config_path.write_bytes(canonical(config))
    restart(retired_binary, config_path, args.evidence/"retired-legacy-calls.log", "retired", exercise=True)

    missing_scope = (scope[0], "model/no-committed-entry.sysml")
    missing_entry = active_package(admin, engineer, missing_scope, records, 3)
    missing_binary = build(args, root/"missing-entry", admin, missing_scope, missing_entry, 3)
    provision(missing_binary, records, missing_entry, root/"missing-entry.json")
    restart(missing_binary, config_path, args.evidence/"missing-entry-host.log", "unavailable")

    wrong_kind = (scope[0], "go.mod")
    nonmodel_entry = active_package(admin, engineer, wrong_kind, records, 4)
    nonmodel_binary = build(args, root/"nonmodel-entry", admin, wrong_kind, nonmodel_entry, 4)
    provision(nonmodel_binary, records, nonmodel_entry, root/"nonmodel-entry.json")
    restart(nonmodel_binary, config_path, args.evidence/"nonmodel-entry-host.log", "unavailable")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for flag in ("project", "go", "git", "openssl", "sysml", "evidence"):
        parser.add_argument(f"--{flag}", type=Path, required=True)
    args = parser.parse_args()
    args.evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="u1pc-", dir="/private/tmp") as work:
        exercise(args, Path(work))
    print("Native signature, immutable scope, concurrent retry and rollback controls passed.")


if __name__ == "__main__":
    main()
