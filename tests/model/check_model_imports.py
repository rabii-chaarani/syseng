"""Exercise import diagnostics through the model validation command."""

import argparse
from collections import Counter
from pathlib import Path
import re
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory
from textwrap import dedent


TYPES = """
    package FixtureTypes {
        item def Payload { doc /* Public input. */ }
        private item def Hidden { doc /* Internal input. */ }
    }
    package FixtureOther {
        item def Payload { doc /* A different input. */ }
        item def Extra { doc /* Another type to make available. */ }
    }
"""


def run_case(sysml, contents, *flags, command="check_model.py"):
    with TemporaryDirectory(prefix="syseng-import-scenarios-") as directory:
        root = Path(directory)
        tests = root / "tests/model"
        tests.mkdir(parents=True)
        for name in ("check_model.py", "check_workflow_complexity.py", "report_sysml_mci.cjs",
                     "UC01_checks.sysml.txt"):
            shutil.copyfile(Path(__file__).with_name(name), tests / name)
        model = root / "model"
        model.mkdir()
        sources = {model / name: dedent(source) for name, source in contents.items()}
        for path, source in sources.items():
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(source, encoding="utf-8")
        run = subprocess.run([sys.executable, str(tests / command), "--sysml", sysml, *flags],
                             cwd=root, capture_output=True, text=True, timeout=30)
        for path, source in sources.items():
            if path.read_text(encoding="utf-8") != source:
                raise SystemExit(f"Validation changed {path.name}")
        return run


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable")
    args = parser.parse_args()
    executable = shutil.which(args.sysml)
    if not executable:
        raise SystemExit(f"OpenSysML executable not found: {args.sysml}")
    sysml = str(Path(executable).absolute())
    cases = (
        ("cross-file imports and re-exports", """
            package Facade {
                public import FixtureTypes::Payload;
                protected import FixtureOther::Extra;
            }
            package Client {
                private import Facade::Payload;
                item value : Payload;
            }
            package AnotherClient {
                private import FixtureTypes::*;
                item value : Payload;
            }
        """, {}),
        ("missing visibility", """
            package Client {
                import FixtureTypes::Payload;
                item value : Payload;
            }
        """, {"import-visibility": 1}),
        ("invalid top-level visibility", "public import FixtureTypes::Payload;",
         {"import-top-level-visibility": 1}),
        ("malformed import", "package Client { private import ; }", {"syntax": 1}),
        ("unresolved target", "package Client { private import FixtureTypes::Missing; }", {"unresolved": 1}),
        ("inaccessible target", "package Client { private import FixtureTypes::Hidden; }", {"unresolved": 1}),
        ("undefined type", "package Client { item value : MissingPayload; }",
         {"unresolved": 1}, ("model/client.sysml:1:31", "unresolved")),
        ("unqualified type without an import", "package Client { item value : Extra; }",
         {"unresolved": 1}, ("model/client.sysml:1:31", "unresolved")),
        ("type made visible by an import", """
            package Client {
                private import FixtureOther::Extra;
                item value : Extra;
            }
        """, {}),
        ("fully qualified type", "package Client { item value : FixtureOther::Extra; }", {}),
        ("name conflict without a reference", """
            package Client {
                private import FixtureTypes::*;
                private import FixtureOther::*;
            }
        """, {"name-conflict": 1}),
        ("duplicates in each visibility", """
            package Client {
                private import FixtureTypes::Payload;
                private import FixtureTypes::Payload;
                item value : Payload;
            }
            package PublicExports {
                public import FixtureTypes::*;
                public import FixtureTypes::*;
            }
            package ProtectedExports {
                protected import FixtureTypes::Payload;
                protected import FixtureTypes::Payload;
            }
        """, {"duplicate-import": 3}),
        ("unused named and wildcard imports", """
            package Client {
                item 'café' : FixtureOther::Extra; private import FixtureOther::Extra;
                private import
                    FixtureTypes::*;
                item other : FixtureTypes::Payload;
            }
        """, {"unused-import": 2}),
        ("keep a needed import when two supply the same name", """
            package Client {
                private import FixtureTypes::*;
                private import FixtureTypes::Payload;
                item value : Payload;
            }
        """, {"unused-import": 1}),
        ("keep imports whose removal changes a binding", """
            package Alternate {
                package Shared { item def Exposed { doc /* Imported element. */ } }
            }
            package Ambient {
                item def Payload { doc /* A fallback input. */ }
                package Shared { item def Exposed { doc /* Fallback export. */ } }
                package Client {
                    private import FixtureTypes::Payload;
                    item value : Payload;
                }
                package Facade {
                    private import Alternate::Shared;
                    public import Shared::Exposed;
                }
            }
        """, {}),
        ("unused file-level private import", """
            private import FixtureTypes::Payload;
            package Client { item value : FixtureTypes::Payload; }
        """, {"unused-import": 1}),
    )
    for name, source, expected, *expected_diagnostics in cases:
        run = run_case(sysml, {"types.sysml": TYPES, "client.sysml": source})
        diagnostics = re.findall(
            r"^(model/[^\n]+\.sysml:\d+:\d+): error\[([^\]]+)\]:", run.stderr, re.MULTILINE,
        )
        codes = Counter(code for _, code in diagnostics)
        if (run.returncode != int(bool(expected)) or codes != expected
                or any(diagnostic not in diagnostics for diagnostic in expected_diagnostics)):
            raise SystemExit(f"{name}: expected {expected} with locations {expected_diagnostics}\n"
                             f"{run.stdout}{run.stderr}")
    print(f"{len(cases)} model import scenarios passed")


if __name__ == "__main__":
    main()
