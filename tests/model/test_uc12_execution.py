"""Do not credit a legacy caller or an unexecuted enriched occurrence."""
from copy import deepcopy
import unittest
from unittest.mock import patch

import check_current_bindings as audit
import check_owner_actions as owners
import check_traceability as trace


class EnrichedImpactTest(unittest.TestCase):
    def test_legacy_caller_cannot_resolve_enriched_actions(self):
        old = {owners.IMPACT: {"model":"only", "test":"TestMilestone5UC12OwnerStagesPartialWhenOnlyChangeEvidenceIsMissing"}}
        self.assertFalse(audit.qualified_owners(old))
        self.assertTrue(trace.current_gaps({"unmatchedSites":[{}], "unmatchedActions":[owners.IMPACT],
                                            "unresolvedActions":[owners.IMPACT], "unassessedCallbacks":[]}))

    def test_exact_site_multiset_includes_both_rows_of_a_call(self):
        import check_uc12_execution as uc12
        rows = [{"installed":[], "current":[
            {"model":"a", "target":"perform", "occurrence":["owner"], "route":"enriched",
             "site":{"scope":"trace", "graph":"wrapper","location":["nodes",1]}, "kind":"interpreted","table":{}},
            {"model":"b", "target":"invoke", "occurrence":["owner"], "route":"enriched",
             "site":{"scope":"trace","graph":"wrapper","location":["nodes",1]}, "kind":"interpreted","table":{"symbol":"shared"}},
        ]}]
        expected = uc12.signature(rows)
        with patch.object(uc12, "SITE_SIGNATURE", expected):
            uc12.require_sites(rows)
        variants = [[], rows*2, [{"installed":[], "current":rows[0]["current"][:1]}]]
        for field in rows[0]["current"][0]:
            changed = deepcopy(rows)
            changed[0]["current"][0][field]="different"
            variants.append(changed)
        for change in variants:
            self.assertNotEqual(expected,uc12.signature(change))
            with patch.object(uc12, "SITE_SIGNATURE", expected), self.assertRaisesRegex(ValueError,"UC12 occurrence"):
                uc12.require_sites(change)

    def test_reject_modified_build_before_running_tests(self):
        import check_uc12_execution as uc12
        with patch.object(uc12, "reviewed_inputs",return_value="unreviewed"), patch.object(uc12,"run_case") as case:
            with self.assertRaisesRegex(ValueError,"Unreviewed UC12"):
                uc12.execute(audit.ROOT, "go")
            case.assert_not_called()

    def test_current_owner_closes_only_the_exact_witnessed_groups(self):
        import check_uc12_execution as uc12
        groups = [{"installed": [], "current": [{"model": "a", "target": "perform"},
                                                {"model": "b", "target": "invoke"}]}]
        receipt = {"siteDigest": uc12.signature(groups), "sites": [uc12.signature(groups[0])]}
        report = {"unmatchedSites": groups, "unmatchedActions": ["a"], "unresolvedActions": [],
                  "unassessedCallbacks": [], "enrichedImpact": receipt}
        with patch.object(uc12, "SITE_SIGNATURE", uc12.signature(groups)):
            self.assertEqual(trace.current_gaps(report), [])
            report["unmatchedSites"][0]["current"].pop()
            self.assertTrue(trace.current_gaps(report))
