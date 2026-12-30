"""Keep export failure coverage for the remaining Python model validation callers."""

from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from check_model import export_graph


class ExportFailures(unittest.TestCase):
    def test_failed_export_never_reuses_output(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            output = root / "resolved.json"
            for status, payload in [(1, "[{}]"), (0, None), (0, "["), (0, "[]")]:
                def finish(*args, **kwargs):
                    if payload is not None:
                        output.write_text(payload)
                    return subprocess.CompletedProcess(args, status, "", "export failed")

                output.write_text("[{}]")
                with self.subTest(status=status, payload=payload), \
                     patch("check_model.subprocess.run", side_effect=finish), \
                     self.assertRaises((RuntimeError, ValueError)):
                    export_graph("sysml", root, root, [])

    def test_timeout_reports_stage_and_deadline_without_listing_every_source(self):
        def expire(command, *, timeout, **kwargs):
            raise subprocess.TimeoutExpired(command, timeout)

        with TemporaryDirectory() as directory, patch("check_model.subprocess.run", side_effect=expire):
            root = Path(directory)
            with self.assertRaisesRegex(RuntimeError, "export.*300 seconds") as error:
                export_graph("sysml", root, root, ["private.sysml"])
            self.assertNotIn("private.sysml", str(error.exception))


if __name__ == "__main__":
    unittest.main()
