"""Controls for concrete UC02 save callback evidence."""

import json
import unittest

from check_uc02_provider_binding import BINDER, CASE, MODULE, OWNER, TEST_PACKAGE, verify_observation

SOURCE = f"\t{BINDER}\n\t\tfunc() {{\n\t\t\tproviderCalls++\n\t\t}}\n"
PASS = json.dumps({"Package": MODULE + TEST_PACKAGE.as_posix(), "Test": CASE, "Action": "pass"})


def profile(count=1, region="3.4,4.3"):
    return f"mode: count\n{MODULE}{OWNER.as_posix()}:{region} 1 {count}\n"


class UC02ProviderBindingTests(unittest.TestCase):
    def test_exact_owner_callback_executed(self):
        verify_observation(PASS, profile(), SOURCE)

    def test_reject_missing_or_ambiguous_execution(self):
        covered = profile()
        for evidence in (profile(0), profile(2), profile(region="2.2,3.4"),
                         covered + covered.splitlines()[1] + "\n"):
            with self.subTest(evidence=evidence), self.assertRaises(ValueError):
                verify_observation(PASS, evidence, SOURCE)

    def test_reject_unrelated_test_or_changed_callback(self):
        for stdout, source in ((PASS.replace(CASE, "TestAlternateRoute"), SOURCE),
                               (PASS, SOURCE.replace("providerCalls++", "unrelated()"))):
            with self.subTest(stdout=stdout, source=source), self.assertRaises(ValueError):
                verify_observation(stdout, profile(), source)


if __name__ == "__main__":
    unittest.main()
