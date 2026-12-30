"""Exercise the standalone prerequisite of VC-UC01-09."""
from pathlib import Path

from check_uc01_workflow import Fixture, invoke


def check():
    f = Fixture()
    f.blocks.extend(["private import SysengUC01StandaloneAgreement::*;",
                     "private import SysengWorkflowContracts::*;"])
    f.revision("assemblyOne", "Final validation")
    f.revision("assemblyTwo", "Final validation")
    for name, role in [("human", "engineer"), ("robot", "agent")]:
        f.obj(name, "AuthenticatedCaller", {"principalId": "one", "projectId": "pilot"},
              references={"role": "CallerRole::" + role})
    for name, key, expected in [("one", "first", "yes"), ("two", "second", "yes"),
                                ("changed", "first", "no")]:
        f.obj(name, "ScenarioTerms", {"designId": "design", "scenarioId": key, "inputs": "input",
              "expectedBehaviour": expected, "closureFingerprint": "source"}, {"assembly": "assemblyOne"})
        f.obj(name + "Receipt", "Agreement", {"reviewId": name}, {"reviewer": "human", "terms": name})

    def gate(terms="one", receipts="oneReceipt", reviewer="human", assembly="assemblyOne",
             design="design", reconciled="true"):
        return f'AllSelectedAgreed("{design}", {assembly}, {reviewer}, {terms}, {receipts}, {reconciled})'

    cases = {
        "single": gate(), "both": gate("(one,two)", "(oneReceipt,twoReceipt)"),
        "empty": gate("()", "()"), "partial": gate("(one,two)"),
        "wrong": gate(receipts="changedReceipt"), "foreign": gate(design="other"),
        "stale": gate(assembly="assemblyTwo"), "unauthorized": gate(reviewer="robot"),
        "uncertain": gate(reconciled="false"),
        "duplicate": gate("(one,changed)", "(oneReceipt,changedReceipt)"),
    }
    f.blocks.append("\n".join([
        "action checkAll {", *(f"out attribute {k}Result : Boolean;" for k in cases),
        "first start; then action evaluate {",
        *(f"assign {k}Result := {v};" for k, v in cases.items()), "} then done; }",
    ]))
    root = Path(__file__).resolve().parents[2]
    report, = invoke("sysml", [root / "model"], ["-action", "UC01Fixture::checkAll"],
                     f.render(), [root / "tests/model/UC01_workflow_fixtures.sysml"])
    values = {v["name"]: v["value"] for v in report["values"]}
    for k in cases:
        if values.get(k + "Result") != ("true" if k in ("single", "both") else "false"):
            raise SystemExit(f"Unexpected standalone agreement result for {k}: {values}")
    print(f"{len(cases)} standalone agreement checks passed")


if __name__ == "__main__":
    check()
