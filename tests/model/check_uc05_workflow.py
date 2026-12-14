"""Execute UC05 request sequences and check actions and replies against fixture expectations."""
import json
import re
from pathlib import Path

from check_uc01_workflow import invoke
from check_uc02_workflow import obj, seq, strings

ROOT = Path(__file__).resolve().parents[2]
ACTIONS = {"checkInputs", "assessOutputs", "generateFiles", "reportZeroFiles",
           "reportInputBlockers", "deliver", "markIncomplete"}


def part(name, specified=False, full=(), fallback=(), missing=()):
    return obj("PartEvidence", partName=json.dumps(name),
               behaviourAndDependenciesSpecified=str(specified).lower(),
               fullFileKeys=strings(full), fallbackFileKeys=strings(fallback),
               missingDependencies=strings(missing))


def main():
    complete = part("Independent", True, ("core.c", "core.h"))
    partial = part("Adapter", fallback=("adapter.h",), missing=("Service",))
    blocked = part("Dependent", missing=("Protocol",))
    declarations, body, expected, paths = [], [], {}, []

    def call(parts, *, readable=True, usable=True, language="C", files=(), remaining=(),
             affected=(), deps=(), blockers=(), incomplete=False):
        i = len(paths)
        body.append(f"""then action call{i} : GenerateSourceCodeWorkflow {{
            in item :>> request = new SourceRequest(modelReadable = {str(readable).lower()},
                languageUsable = {str(usable).lower()}, targetLanguage = {json.dumps(language)},
                parts = {seq(parts)});
        }}""")
        assignments = []
        for field, kind, value in (
            ("returnedFiles", "String[*]", files), ("remainingImplementation", "String[*]", remaining),
            ("affectedParts", "String[*]", affected), ("unresolvedDependencies", "String[*]", deps),
            ("blockers", "String[*]", blockers), ("replyLanguage", "String[*]", (language,) if files else ()),
            ("incomplete", "Boolean", incomplete)):
            pin = f"{field}{i}"
            declarations.append(f"out attribute {pin} : {kind};")
            assignments.append(f"assign {pin} := call{i}.reply.{field};")
            expected[pin] = value
        body.append(f"then action inspect{i} {{ " + " ".join(assignments) + " }")
        if not readable or not usable:
            path = ["checkInputs", "reportInputBlockers"]
        elif not files:
            path = ["checkInputs", "assessOutputs", "reportZeroFiles"]
        else:
            path = ["checkInputs", "assessOutputs", "generateFiles"]
            if incomplete:
                path.append("markIncomplete")
            path.append("deliver")
        paths.append(path)

    call([blocked], readable=False, blockers=("unreadable model",))
    call([complete, partial], files=("core.c", "core.h", "adapter.h"), remaining=("adapter.h",))
    call([complete], usable=False, language="unknown", blockers=("unusable target language",))
    call([part("Main", True, ("main.rs",))], language="Rust", files=("main.rs",))
    call([], readable=False, usable=False, blockers=("unreadable model", "unusable target language"))
    call([blocked, partial, complete], files=("core.c", "core.h", "adapter.h"),
         remaining=("adapter.h",), affected=("Dependent",), deps=("Protocol",), incomplete=True)
    call([blocked], blockers=("model gaps",), affected=("Dependent",), deps=("Protocol",))
    call([], blockers=("empty generation scope",))
    source = """package UC05Trace {
        private import SysengUC05Workflow::*;
        private import ScalarValues::*;
        private import SysengUC05Evidence::*;
        action exercise {
    """ + "\n".join(declarations + ["first start;"] + body + ["then done;", "}", "}"])
    report, = invoke("sysml", [ROOT / "model"], ["-trace", "-action", "UC05Trace::exercise"], source)
    pins = {pin["name"]: json.loads(pin["value"]) for pin in report["values"] if pin["name"] in expected}
    for name, value in expected.items():
        actual = pins[name]
        if isinstance(value, tuple):
            actual = sorted(actual if isinstance(actual, list) else [] if actual is None else [actual])
            value = sorted(value)
        assert actual == value, (name, actual, value)
    tokens = [m[1] for line in report["lines"] if (m := re.search(r"token \d+@(\w+)", line))]
    for i, path in enumerate(paths):
        section = tokens[tokens.index(f"call{i}") + 1:tokens.index(f"inspect{i}")]
        actual = [token for token in section if token in ACTIONS]
        assert actual == path, (i, actual, path)
    print(f"{len(paths)} UC05 invocation traces passed")


if __name__ == "__main__":
    main()
