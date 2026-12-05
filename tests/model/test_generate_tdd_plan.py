"""Check opt-in endpoint subtasks and preservation of aggregate acceptance."""

from copy import deepcopy
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "planning"))
from generate_tdd_plan import with_red_green


BROKER = "LocalBroker.implement"
HOST = "AgentHostProfile.implement"
DISPATCH = "PortContracts.AgentDispatchPort"
OBSERVATION = "PortContracts.HostObservationPort"
REVIEW = "PortContracts.EngineerReviewPort"
REQUESTS = "LocalBroker.port.requests.implement"
REVIEWS = "LocalBroker.port.reviews.implement"
HOST_CLIENT = "AgentHostProfile.port.check.implement"
HOST_OBSERVER = "AgentHostProfile.port.observe.implement"


def task(group, model=(), prerequisites=()):
    return {"group": group, "label": group, "outcome": "Exercise the approved scope.",
            "model": list(model), "prerequisites": list(prerequisites)}


class ComponentSubtasksTest(unittest.TestCase):
    def setUp(self):
        self.scaffold = {"verificationTests": []}
        self.plan = {"tasks": {
            DISPATCH: task("PortContracts"),
            OBSERVATION: task("PortContracts"),
            REVIEW: task("PortContracts"),
            "Setup.check": task("Setup"),
            "Peer.UC06": task("Peer"),
            BROKER: task("LocalBroker", ["Architecture::LocalBroker"], ["Setup.check", DISPATCH, REVIEW]),
            HOST: task("AgentHostProfile", ["Architecture::Host"], [DISPATCH, OBSERVATION]),
            "LocalBroker.check": task("LocalBroker", prerequisites=[BROKER]),
            "Syseng.wire.requests": task("Syseng", ["Model::requests", "Architecture::LocalBroker::requests",
                                                   "Architecture::Host::check"], [BROKER, HOST, DISPATCH]),
            "LocalBroker.wire.otherRequests": task("LocalBroker", ["Model::otherRequests", "Architecture::LocalBroker::requests",
                                                                   "Architecture::Peer::requests"], [BROKER, "Peer.UC06", DISPATCH]),
            "LocalBroker.wire.reviews": task("LocalBroker", ["Model::reviews", "Architecture::LocalBroker::reviews",
                                                            "Architecture::Peer::reviews"], [BROKER, "Peer.UC06", REVIEW]),
            "Syseng.wire.observations": task("Syseng", ["Model::observations", "Architecture::Host::observe",
                                                       "Architecture::Peer::observe"], [HOST, "Peer.UC06", OBSERVATION]),
        }}

    def test_opt_in_splits_ports_and_rewires_both_ends(self):
        original = deepcopy(self.plan)
        legacy = with_red_green(self.plan, self.scaffold)
        tasks = with_red_green(self.plan, self.scaffold, component_subtasks=True)
        self.assertEqual(self.plan, original)
        self.assertEqual(with_red_green(self.plan, self.scaffold), legacy)
        self.assertEqual(tasks[BROKER]["subtasks"], [REQUESTS, REVIEWS])
        self.assertEqual(tasks[HOST]["subtasks"], [HOST_CLIENT, HOST_OBSERVER])
        self.assertEqual(tasks[BROKER + ".red"], legacy[BROKER + ".red"])
        self.assertEqual(tasks[BROKER]["prerequisites"], [BROKER + ".red", REQUESTS, REVIEWS])
        self.assertEqual(tasks["LocalBroker.check"], legacy["LocalBroker.check"])
        self.assertEqual(tasks[REQUESTS + ".red"]["prerequisites"], ["Setup.check", DISPATCH])
        self.assertIn("Architecture::LocalBroker::requests", tasks[REQUESTS + ".red"]["model"])
        self.assertEqual(tasks[REQUESTS]["prerequisites"], [REQUESTS + ".red", BROKER + ".red"])
        self.assertEqual(tasks[HOST_CLIENT + ".red"]["phase"], "red")
        self.assertEqual(tasks[HOST_CLIENT]["prerequisites"], [HOST_CLIENT + ".red", HOST + ".red"])
        self.assertEqual(tasks["Syseng.wire.requests.red"]["prerequisites"], [REQUESTS, HOST_CLIENT, DISPATCH])
        self.assertEqual(tasks["LocalBroker.wire.otherRequests.red"]["prerequisites"], [REQUESTS, "Peer.UC06", DISPATCH])
        self.assertEqual(tasks["LocalBroker.wire.reviews.red"]["prerequisites"], [REVIEWS, "Peer.UC06", REVIEW])
        self.assertEqual(tasks["Syseng.wire.observations"]["prerequisites"], ["Syseng.wire.observations.red"])

    def test_single_port_and_ambiguous_components_keep_their_broad_tasks(self):
        plan = self.plan["tasks"]
        plan.pop("LocalBroker.wire.reviews")
        plan[BROKER]["prerequisites"].remove(REVIEW)
        plan["Syseng.wire.observations"]["model"][1] = "Unmapped::Host::observe"
        self.assertEqual(with_red_green(self.plan, self.scaffold, component_subtasks=True),
                         with_red_green(self.plan, self.scaffold))

    def test_conflicting_port_contracts_keep_the_component_broad(self):
        self.plan["tasks"]["LocalBroker.wire.otherRequests"]["prerequisites"][-1] = REVIEW
        tasks = with_red_green(self.plan, self.scaffold, component_subtasks=True)
        self.assertNotIn("subtasks", tasks[BROKER])
        self.assertIn(BROKER, tasks["LocalBroker.wire.reviews.red"]["prerequisites"])
        self.assertNotIn(REQUESTS, tasks)
        self.assertEqual(tasks[HOST]["subtasks"], [HOST_CLIENT, HOST_OBSERVER])

    def test_existing_endpoint_task_id_is_never_overwritten(self):
        self.plan["tasks"][REQUESTS] = task("LocalBroker")
        with self.assertRaisesRegex(ValueError, r"already exists.*LocalBroker\.port\.requests\.implement"):
            with_red_green(self.plan, self.scaffold, component_subtasks=True)


if __name__ == "__main__":
    unittest.main()
