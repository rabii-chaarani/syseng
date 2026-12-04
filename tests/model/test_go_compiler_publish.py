"""Check generated file ownership and interrupted publication recovery."""

import json
from pathlib import Path
import sys
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "planning"))

import go_compiler_publish as compiler


SOURCE = "src/Syseng/first.gen.go"
SECOND = "src/Syseng/second.gen.go"


def candidate(files):
    manifest = {"files": {name: compiler.digest(content) for name, content in files.items()}}
    return {**files, compiler.MANIFEST: json.dumps(manifest).encode()}


class PublicationTest(unittest.TestCase):
    def test_drift_is_read_only_and_stale_exits_the_owned_tree(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            previous = candidate({SOURCE: b"first", SECOND: b"second"})
            self.assertEqual(set(compiler.drift(root, previous)), set(previous))
            self.assertEqual(list(root.iterdir()), [])
            compiler.publish(root, previous)
            next_files = candidate({SECOND: b"changed"})
            compiler.publish(root, next_files)
            self.assertFalse((root / SOURCE).exists())
            self.assertEqual(compiler.drift(root, next_files), [])

    def test_a_user_edit_is_not_replaced(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            compiler.publish(root, candidate({SOURCE: b"generated"}))
            (root / SOURCE).write_bytes(b"user edit")
            with self.assertRaisesRegex(ValueError, "modified file"):
                compiler.publish(root, candidate({SOURCE: b"next", SECOND: b"new"}))
            self.assertEqual((root / SOURCE).read_bytes(), b"user edit")
            self.assertFalse((root / SECOND).exists())

    def test_failure_restores_previous_bytes_and_manifest(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            previous = candidate({SOURCE: b"before"})
            compiler.publish(root, previous)
            original = compiler.write

            def interrupted(root, name, content):
                if name == SECOND and content is not None:
                    raise OSError("interrupted")
                return original(root, name, content)

            with patch.object(compiler, "write", interrupted):
                with self.assertRaisesRegex(OSError, "interrupted"):
                    compiler.publish(root, candidate({SOURCE: b"after", SECOND: b"new"}))
            self.assertEqual(compiler.drift(root, previous), [])
            self.assertFalse((root / compiler.JOURNAL).exists())

    def test_persistent_journal_recovers_an_interrupted_publication(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            previous = candidate({SOURCE: b"accepted"})
            compiler.publish(root, previous)
            wanted = candidate({SOURCE: b"partially written", SECOND: b"new"})
            rows = [
                (name, compiler.encoded(previous.get(name)), compiler.encoded(content))
                for name, content in wanted.items()
            ]
            compiler.write(root, compiler.JOURNAL, json.dumps(rows).encode())
            compiler.write(root, SOURCE, wanted[SOURCE])
            compiler.publish(root, previous)
            self.assertEqual(compiler.drift(root, previous), [])
            self.assertFalse((root / compiler.JOURNAL).exists())

    def test_active_publisher_excludes_a_second_writer(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            with compiler.publication_lock(root):
                with self.assertRaises(OSError):
                    compiler.publish(root, candidate({SOURCE: b"competing"}))
                self.assertFalse((root / SOURCE).exists())


if __name__ == "__main__":
    unittest.main()
