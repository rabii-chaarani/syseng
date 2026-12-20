"""Compatibility launcher for the Go TDD plan generator."""

import argparse
import json
import os
from pathlib import Path
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[1]
FALLBACK = ROOT / "planning" / "task-ledger" / ".bin" / ("tdd-plan.exe" if os.name == "nt" else "tdd-plan")


def command():
    go = shutil.which("go")
    if go:
        return [go, "run", "./planning/tdd-plan"]
    if FALLBACK.is_file():
        return [str(FALLBACK)]
    raise ValueError("Go is not on PATH and no installed TDD plan binary is available.")


def with_red_green(plan, scaffold, *, component_subtasks=False):
    request = json.dumps({
        "plan": plan, "scaffold": scaffold, "componentSubtasks": component_subtasks,
    }, ensure_ascii=False)
    try:
        result = subprocess.run(
            [*command(), "project"], cwd=ROOT, input=request, text=True,
            capture_output=True, timeout=60, check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        raise ValueError(str(error)) from error
    if result.returncode:
        raise ValueError(result.stderr.strip() or result.stdout.strip())
    try:
        return json.loads(result.stdout)
    except json.JSONDecodeError as error:
        raise ValueError(result.stderr.strip() or result.stdout.strip()) from error


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("architecture_plan", type=Path)
    parser.add_argument("verification_scaffold", type=Path)
    parser.add_argument("tdd_plan", type=Path, help="Path to a new TDD plan JSON file.")
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable.")
    parser.add_argument("--component-subtasks", action="store_true",
                        help="Plan separate Red/Green tasks for distinct modeled component endpoints.")
    parser.add_argument("--task-subtasks", action="store_true",
                        help="Generate ordered subtasks for every task.")
    args = parser.parse_intermixed_args()
    inputs = [Path(value).resolve() for value in
              (args.architecture_plan, args.verification_scaffold, args.tdd_plan)]
    sysml = args.sysml
    if os.sep in sysml or (os.altsep and os.altsep in sysml) or Path(sysml).is_absolute():
        sysml = str(Path(sysml).resolve())
    try:
        generator = command()
    except ValueError as error:
        parser.exit(1, f"TDD plan: {error}\n")
    invocation = [*generator, "--root", str(ROOT), "--sysml", sysml]
    if args.component_subtasks:
        invocation.append("--component-subtasks")
    if args.task_subtasks:
        invocation.append("--task-subtasks")
    try:
        result = subprocess.run([*invocation, *map(str, inputs)], cwd=ROOT, check=False)
    except OSError as error:
        parser.exit(1, f"TDD plan: {error}\n")
    if result.returncode:
        parser.exit(result.returncode)


if __name__ == "__main__":
    main()
