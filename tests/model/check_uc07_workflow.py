"""Execute the UC07 workflow and check the engineer's reply and action order."""

import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, strings


ROOT = Path(__file__).resolve().parents[2]
FIELDS = ("architecture", "interfaces", "needs", "requirements", "constraints", "establishedLinks")


def review_cases():
    for name, prefix, blocker, empty, design_gaps, link_gaps in (
        ("complete", "A", "", False, [], []),
        ("otherModel", "B", "", False, [], []),
        ("unreadable", "B", "permission denied for B", False, [], []),
        ("missingElement", "A", "", False, ["A::Monitor"], []),
        ("missingLink", "A", "", False, [], ["A::Port -> R2"]),
        ("bothGaps", "B", "", False, ["B::Monitor"], ["B::Port -> R2"]),
        ("emptyReadable", "C", "", True, ["C::Controller"], ["C::Controller -> N1"]),
        ("emptyWithoutExpectations", "D", "", True, [], []),
    ):
        # A qualified external part represents a resolved reference of this selection.
        values = ([[], [], [], [], [], []] if empty else [
            [prefix + "::Controller", prefix + "Library::ReferencedPart"],
            [prefix + "::Port"], [prefix + "::N1"], [prefix + "::R1"], [prefix + "::C1"],
            [prefix + "::Controller -> " + prefix + "::N1"],
        ])
        evidence = obj("SelectedModelEvidence", readBlocker=strings([blocker] if blocker else []),
                       resolved=obj("ReviewMaterial", **dict(zip(FIELDS, map(strings, values)))),
                       expectedDesign=strings(values[0] + values[1] + design_gaps),
                       expectedLinks=strings(values[-1] + link_gaps))
        pins = {field: ("String[*]", "run.material." + field, [] if blocker else contents)
                for field, contents in zip(FIELDS, values)}
        pins.update({
            "hasReview": ("Boolean", "run.material->notEmpty()", not blocker),
            "reason": ("String[*]", "run.blocker", [blocker] if blocker else []),
            "designGaps": ("String[*]", "run.missingDesign", design_gaps),
            "linkGaps": ("String[*]", "run.missingLinks", link_gaps),
        })
        path = (["readSelection", "reportBlocker"] if blocker else
                ["readSelection", "resolveMaterial", "identifyGaps", "presentReview"])
        yield name, evidence, pins, path


def check():
    actions, expected = [], {}
    for name, evidence, pins, path in review_cases():
        expected[name] = ({pin: value for pin, (_, _, value) in pins.items()}, path)
        outputs = [f"out attribute {pin} : {kind};" for pin, (kind, _, _) in pins.items()]
        inspect = [f"assign {pin} := {expr};" for pin, (_, expr, _) in pins.items()]
        actions.append(f"""action {name} {{
            {' '.join(outputs)}
            first start;
            then action run : ReviewExistingDesignWorkflow {{ in item :>> selected = {evidence}; }}
            then action observe {{ {' '.join(inspect)} }}
            then done;
        }}""")

    source = ("package UC07Trace { private import ScalarValues::*; private import SequenceFunctions::*; "
              "private import SysengUC07Workflow::*; " + "\n".join(actions) + "}")
    flags = [arg for name in expected for arg in ("-action", "UC07Trace::" + name)]
    model = ROOT / "model"
    sources = [model / "library", model / "needs", model / "use_cases/UC07.sysml",
               model / "architecture", model / "behaviour/workflows/UC07_workflow.sysml"]
    reports = invoke("sysml", sources, ["-trace", *flags], source)
    workflow_actions = {node for _, path in expected.values() for node in path}
    for report in reports:
        name = report["subject"].split("::")[-1]
        values, path = expected.pop(name)
        actual = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in values}
        for pin, value in values.items():
            observed = actual[pin]
            if isinstance(value, list):
                observed = observed if isinstance(observed, list) else [] if observed is None else [observed]
                assert sorted(observed) == sorted(value), (name, pin, observed, value)
            else:
                assert observed == value, (name, pin, observed, value)
        steps = re.findall(r"token \d+@(\w+)", "\n".join(report["lines"]))
        assert [step for step in steps if step in workflow_actions] == path, (name, steps)
    assert not expected, expected.keys()
    print(f"{len(reports)} UC07 workflow traces passed")


if __name__ == "__main__":
    check()
