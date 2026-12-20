"""Check item typing through the whole-model OpenSysML validation gate."""

import argparse
from pathlib import Path
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    sources = sorted((root / "model").rglob("*.sysml"))
    command = [
        args.sysml, "-no-record-cache", "-validate", "-warnings-as-errors",
        "-self-check-package", "SysengRules", "tests/model/UC01_checks.sysml.txt",
        *map(str, sources), "-",
    ]

    planning_input = """
        action def ReceivePlanningCall {
            doc /* Receives the planning request. */
            in item request : PlanningCall;
        }
    """
    cases = (
        ("typed declarations and redefinition", planning_input + """
            port def PlanningInputPort {
                doc /* Carries the planning request. */
                in item request : PlanningCall;
            }
            item validRequest : NewPlanningCall;
            port planner : PlanningInputPort;
            bind planner.request = validRequest;
            action receive : ReceivePlanningCall {
                in item :>> request = validRequest;
            }
        """, 0, ("0 violations, 0 unevaluated",)),
        ("bare and generic items", """
            port def BarePort {
                doc /* Carries an untyped item. */
                in item bareInput;
            }
            item genericItem : Items::Item;
            action def BareAction {
                doc /* Receives an untyped item. */
                in item request;
            }
            action inheritBare : BareAction {
                in item :>> request;
            }
        """, 1, ("error[self-check-rule]", "ItemTypingFixture::BarePort::bareInput",
                 "ItemTypingFixture::genericItem", "ItemTypingFixture::inheritBare::request")),
        ("unknown type", "item unknownItem : MissingPayloadType;", 2,
         ("error[unresolved]", "MissingPayloadType")),
        ("incompatible binding", planning_input + """
            item wrongPayload : ImplementationPlan;
            action invalidCall : ReceivePlanningCall {
                in item :>> request = wrongPayload;
            }
        """, 2, ("[bound-feature-types]",)),
    )
    for name, declarations, expected_status, expected_messages in cases:
        fixture = f"package ItemTypingFixture {{\nprivate import SysengPlanningTypes::*;\n{declarations}\n}}"
        run = subprocess.run(command, input=fixture, cwd=root, capture_output=True, text=True, timeout=30)
        output = run.stdout + run.stderr
        if expected_status == 0 and any(diagnostic in output for diagnostic in ("error[", "warning[")):
            raise SystemExit(f"{name}: unexpected validation diagnostics\n{output}")
        if run.returncode != expected_status or any(message not in output for message in expected_messages):
            raise SystemExit(f"{name}: expected exit status {expected_status}, got {run.returncode}\n{output}")
    print(f"{len(cases)} item typing scenarios passed")


if __name__ == "__main__":
    main()
