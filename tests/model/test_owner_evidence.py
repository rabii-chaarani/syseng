"""Negative controls for execution evidence in the current-model diagnostic."""

from pathlib import Path
from tempfile import TemporaryDirectory
import json
import unittest
from unittest.mock import patch

import check_current_bindings as audit
import owner_evidence as evidence


class OwnerEvidenceTest(unittest.TestCase):
    def test_terminal_draft_reply_has_its_own_publication_witness(self):
        import check_owner_actions as owners
        sites = [(case, file) for (_, case), rows in owners.CASES.items()
                 for action, file, _ in rows if action == owners.REPLY + "::settleReply"]
        self.assertEqual(sites, [("TestNativeMissingInventoryPreservesHead", "gateway/source_publication_write.go")])

    def test_governed_witness_requires_each_installed_callback(self):
        rows, _ = audit.installed(audit.ROOT)
        sites = tuple(r["site"]["scope"] for r in rows if r["kind"] == "provider-dispatch"
                      and r["site"]["scope"].startswith("SysengUC01Governed"))
        self.assertEqual(len(sites), 11)
        self.assertCountEqual(sites, getattr(evidence, "DRAFT", ()))
        with self.assertRaisesRegex(ValueError, "ambiguous"):
            evidence.verify_callbacks(audit.ROOT, "unused", {}, evidence.DRAFT, rows + rows)

    def test_only_unique_exact_passing_run_counts(self):
        event = {"Package": "p", "Test": "TestRun/complete", "Action": "pass"}
        line = json.dumps(event)
        evidence.require_pass(line, "p", event["Test"])
        for invalid in ("", line + "\n" + line, json.dumps(dict(event, Package="other")),
                        json.dumps(dict(event, Test="TestRun")), json.dumps(dict(event, Action="skip")),
                        json.dumps(dict(event, Action="fail")) + "\n" + line):
            with self.assertRaises(ValueError):
                evidence.require_pass(invalid, "p", event["Test"])

    def test_reject_missing_ambiguous_or_unexecuted_block(self):
        hit = "pkg/owner.go:7.2,10.3 1 1"
        self.assertEqual(evidence.hits("mode: count\n" + hit, "pkg/owner.go", (8, 3)), 1)
        for wrong in ("", hit + "\n" + hit, hit[:-1] + "0", hit.replace("owner", "other"),
                      hit.replace("7.2", "8.4"), hit.replace("10.3", "8.3")):
            with self.assertRaises(ValueError):
                evidence.hits("mode: count\n" + wrong, "pkg/owner.go", (8, 3))

    def test_managed_test_overlay_is_pinned(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            for name in ("initializer", "controls"):
                file = root / "tests/Syseng/broker/managed" / (name + ".go.txt")
                file.parent.mkdir(parents=True, exist_ok=True)
                file.write_bytes((audit.ROOT / file.relative_to(root)).read_bytes())
            self.assertEqual(len(evidence.managed_overlay(root)["Replace"]), 2)
            file.write_text("changed")
            with self.assertRaises(ValueError):
                evidence.managed_overlay(root)

    def test_unregistered_generated_draft_sites_never_receive_credit(self):
        rows, _ = audit.installed(audit.ROOT)
        sites = set(audit.providers(rows))
        self.assertEqual(len(sites.intersection(evidence.EARLY)), 5)
        self.assertEqual(len(sites.intersection(evidence.FIRST)), 4)
        self.assertFalse(any("GovernedDraft" in site or "GovernedValidation" in site
                             for site in (*evidence.EARLY, *evidence.FIRST)))

    def test_provider_requires_a_unique_matched_dispatch(self):
        rows, _ = audit.installed(audit.ROOT)
        for bad in ([], rows + rows):
            with self.assertRaisesRegex(ValueError, "ambiguous"):
                evidence.verify_callbacks(audit.ROOT, "unused", {}, evidence.EARLY, bad)

    def test_handwritten_evidence_requires_the_exact_reviewed_site(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            path = root / evidence.BROKER / "owner.go"
            path.parent.mkdir(parents=True)
            path.write_text("package owner\nfunc run() {\n\tobserve()\n}\n")
            profile = f"mode: count\n{evidence.MODULE}{evidence.BROKER}/owner.go:3.2,3.11 1 1"
            proof = evidence.operation(root, profile, "owner.go", "observe()")
            self.assertEqual(proof["line"], 3)
            for changed in ("\tother()", "\tobserve()\n\tobserve()", "// observe()"):
                path.write_text("package owner\nfunc run() {\n" + changed + "\n}\n")
                with self.assertRaises(ValueError):
                    evidence.operation(root, profile, "owner.go", "observe()")

    def test_generated_callback_site_must_match_installed_inventory(self):
        original = audit.verifier.read

        def substituted(root, name):
            data = original(root, name)
            if name == evidence.DESIGN + "/workflow/provider_bindings.gen.go":
                return data.replace(b"::admitExecution", b"::launchScenario")
            return data

        with patch.object(audit.verifier, "read", substituted):
            with self.assertRaisesRegex(ValueError, "provider_bindings.gen.go"):
                audit.installed(audit.ROOT)

    def test_coverage_of_a_condition_does_not_prove_the_return(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            path = root / evidence.BROKER / "owner.go"
            path.parent.mkdir(parents=True)
            path.write_text("package owner\nfunc run() {\n\tif blocked {\n\t\treturn\n\t}\n}\n")
            key = evidence.MODULE + evidence.BROKER + "/owner.go:"
            header = f"mode: count\n{key}3.2,3.14 1 1\n{key}4.3,5.2 1 "
            with self.assertRaises(ValueError):
                evidence.operation(root, header + "0", "owner.go", "if blocked {\nreturn")
            proof = evidence.operation(root, header + "1", "owner.go", "if blocked {\nreturn")
            self.assertEqual(proof["line"], 4)

    def test_retirement_requires_both_causes_invalidation_and_delivery(self):
        import check_owner_actions as owners
        projection = "SysengUC01ScenarioAgreementRetirement::ProjectScenario"
        owner = "SysengUC01ScenarioRetirementOwner::"
        expected = set()
        for cause, qualifier in (("Reopening", "Authorized"), ("Supersession", "Committed")):
            expected.update(projection + cause + step for step in ("", "::observe" + cause))
            expected.update(owner + "Apply" + qualifier + "Scenario" + cause + step
                            for step in ("", "::project", "::invalidate"))
        for action, step in (("DispatchWitnessedScenarioRetirement", "deliverNotice"),
                             ("InvalidateWitnessedAuthority", "invalidateAuthority")):
            expected.update((owner + action, owner + action + "::" + step))
        actions = [action for rows in owners.CASES.values() for action, _, _ in rows
                   if action.startswith((projection, owner))]
        self.assertCountEqual(expected, actions)

    def test_handwritten_operations_require_unique_live_action_identity(self):
        import check_owner_actions as owners
        action = owners.EDIT
        self.assertEqual(owners.identity({"id": action}, action), "id")
        for invalid in ({}, {"id": action + "::missing"}, {"first": action, "second": action}):
            with self.assertRaises(ValueError):
                owners.identity(invalid, action)

    def test_owner_evidence_rejects_changed_source_or_test_before_execution(self):
        import check_owner_actions as owners
        with TemporaryDirectory() as tmp:
            root = Path(tmp).resolve()
            values = [("owner.go", "observe()")]
            cases = {("tests/owner", "TestOwner"): [("Action", *values[0])]}
            with patch.object(owners, "CASES", cases), patch.object(owners, "run_case") as invoke:
                files = ["src/Syseng/broker/owner.go", owners.UC12 + "/milestone5_impact_owner_test.go",
                         owners.NATIVE + "/native_draft_test.go", "tests/Syseng/nativeGo/verify_native_design_route.py"]
                files.extend(evidence.BROKER + "/" + name for name in (
                    "native_design_invocation_darwin_arm64.go", "native_draft_darwin_arm64.go",
                    "gateway/design_publication_admission.go", "gateway/native_draft.go", "gateway/source_publication_evidence.go",
                    "gateway/draft_publication_payload.go", "gateway/native_draft_binding.go",
                    "gateway/native_draft_policy.go", "projectRecords/native_draft_test.go",
                    "internal/sourcepublication/design_proposal.go"))
                for name in files + [owners.RECORDS + "/" + n + "_test.go" for n in
                                     ("draft_effect_outcome", "draft_flow", "draft_gateway", "scenario_review")]:
                    path = root / name
                    path.parent.mkdir(parents=True, exist_ok=True)
                    path.write_text("original")
                with patch.object(owners, "OWNER_INPUTS", owners.owner_inputs(root)):
                    for name in files:
                        (root / name).write_text("different")
                        with self.assertRaisesRegex(ValueError, "Unreviewed owner"):
                            owners.assess_owners(root, "go", {"id": "Action"}, ["Action"], sysml="unused")
                        (root / name).write_text("original")
                invoke.assert_not_called()

    def test_explicit_sysml_reaches_owner_even_with_another_filename(self):
        import shutil
        with TemporaryDirectory() as temp:
            tool = Path(temp).resolve() / "pinned-cli"
            tool.touch(mode=0o700)

            def observe(*args, **kwargs):
                found = shutil.which("sysml", path=kwargs["env"]["PATH"])
                self.assertTrue(found and Path(found).samefile(tool))
                raise InterruptedError("verified selection")

            with patch("owner_evidence.subprocess.run", side_effect=observe):
                with self.assertRaisesRegex(InterruptedError, "verified selection"):
                    evidence.run_case(audit.ROOT, "go", "src", "TestRun", ["src"], sysml=tool)
