"""Exercise the standalone checker against the assembled Syseng model."""

from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from check_interface_contracts import ROOT, check_connections, ref_ids
from check_model import export_graph, reference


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


class InterfaceAudit(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with TemporaryDirectory() as directory:
            sources = sorted((ROOT / "model").rglob("*.sysml"))
            graph = export_graph("sysml", ROOT, Path(directory), sources)
        cls.nodes = {node["@id"]: node for node in graph}
        cls.link, = (n for n in graph if n.get("qualifiedName") ==
                     "SysengProjectServices::ModelAdapter::nativeExecution")

    def test_complete_topology(self):
        report = StringIO()
        with redirect_stdout(report):
            check_connections(self.nodes)
        self.assertIn("24 typed connections", report.getvalue())

    def test_missing_or_duplicate_link(self):
        for duplicate in (False, True):
            nodes = self.nodes.copy()
            if duplicate:
                nodes["extra"] = dict(self.link, **{"@id": "extra"})
            else:
                del nodes[self.link["@id"]]
            with self.subTest(duplicate=duplicate), self.assertRaises(AssertionError):
                check_connections(nodes)

    def test_peer_links_cannot_duplicate_or_cross_host_instances(self):
        links = {n.get("qualifiedName"): n for n in self.nodes.values()
                 if n["@type"] == "ConnectionUsage"}
        codex = links["SysengSystem::Syseng::codexMcp"]
        claude = links["SysengSystem::Syseng::claudeCodeMcp"]
        for sides in (("source", "target"), ("target",)):
            nodes = self.nodes.copy()
            for side in sides:
                key = ref_ids(codex, side)[0]
                other = nodes[ref_ids(claude, side)[0]]
                nodes[key] = dict(nodes[key], chainingFeature=other["chainingFeature"])
            with self.subTest(sides=sides), self.assertRaises(AssertionError):
                check_connections(nodes)

    def test_reject_invalid_native_route(self):
        source = self.nodes[ref_ids(self.link, "source")[0]]
        target = self.nodes[ref_ids(self.link, "target")[0]]
        port = self.nodes[reference(target, "featureTarget")]
        for key, changes in [
            (reference(self.link, "owningMembership"), {"visibility": "public"}),
            (reference(source, "owningMembership"), {"visibility": "public"}),
            (source["@id"], {"portDefinition": port["portDefinition"]}),
            (target["@id"], {"chainingFeature": target["chainingFeature"][1:]}),
            (self.link["@id"], {"target": self.link["source"]}),
        ]:
            nodes = self.nodes.copy()
            nodes[key] = {**nodes[key], **changes}
            with self.subTest(element=key), self.assertRaises(AssertionError):
                check_connections(nodes)

    def test_native_commands_cannot_swap_direction_or_type(self):
        fields = {node["declaredName"]: node for node in self.nodes.values()
                  if (node.get("qualifiedName") or "").startswith(
                      "SysengUC08NativeExecutionInterface::NativeScenarioExecutionPort::")
                  and node["@type"] == "ItemUsage"}
        launch = fields["launch"]
        for changes in ({"direction": "out"}, {"itemDefinition": fields["cancel"]["itemDefinition"]}):
            nodes = self.nodes.copy()
            nodes[launch["@id"]] = {**launch, **changes}
            with self.subTest(change=changes), self.assertRaises(AssertionError):
                check_connections(nodes)
