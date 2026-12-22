"""Check that Stage 9 readers reach the canonical criteria for every case."""

from pathlib import Path
import re
import unittest


ROOT = Path(__file__).resolve().parents[2]


class Stage9Links(unittest.TestCase):
    def test_case_links_land_on_their_definitions(self):
        definitions = {}
        for path in (ROOT / "model/verification").glob("*.sysml"):
            for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
                match = re.match(r"\s*verification\s+def\s+<'([^']+)'>", line)
                if match:
                    case = match.group(1)
                    self.assertNotIn(case, definitions)
                    definitions[case] = f"../{path.relative_to(ROOT).as_posix()}#L{number}"

        ledger = (ROOT / "docs/stage-9-verification.md").read_text(encoding="utf-8")
        links = re.findall(r"^\|\s*\[`(VC-[^`]+)`\]\(([^)]+)\)", ledger, re.MULTILINE)
        self.assertEqual(len(definitions), 63)
        self.assertCountEqual([case for case, _ in links], definitions.keys())
        for case, target in links:
            with self.subTest(case=case):
                self.assertEqual(target, definitions[case])
