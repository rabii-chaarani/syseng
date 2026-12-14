"""Focused test cases for the UC08 production callback witness."""

import json
import unittest

from check_uc08_provider_bindings import CASE, MARKER, PACKAGE, SITES, verify_witness


def trace(sites=SITES, witness=True, duplicate=False, package=PACKAGE):
    events = [{"Action": "pass", "Package": PACKAGE, "Test": CASE}]
    if witness:
        output = {"Action": "output", "Package": package, "Test": CASE,
                  "Output": "    admitted_scenario_test.go:100: " + MARKER + json.dumps(sites)}
        events.append(output)
        if duplicate:
            events.append(output)
    return "\n".join(map(json.dumps, events))


def bindings():
    return [{"kind": "provider-dispatch", "site": {"scope": site}} for site in SITES]


class UC08ProviderBindingTests(unittest.TestCase):
    def test_exact_ordered_witness(self):
        self.assertEqual(SITES, verify_witness(trace(), bindings()))

    def test_reject_incomplete_ambiguous_or_foreign_witness(self):
        for evidence in (trace(sites=SITES[:4]), trace(sites=SITES[::-1]), trace(witness=False),
                         trace(duplicate=True), trace(package="another-package"), "not-json"):
            with self.subTest(evidence=evidence), self.assertRaises(ValueError):
                verify_witness(evidence, bindings())

    def test_reject_unproved_or_duplicate_dispatch_rows(self):
        for rows in (bindings()[:-1], bindings() + bindings()[:1]):
            with self.subTest(rows=rows), self.assertRaises(ValueError):
                verify_witness(trace(), rows)


if __name__ == "__main__":
    unittest.main()
