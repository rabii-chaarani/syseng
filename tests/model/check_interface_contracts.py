"""Check Stage 7 port wiring, catalog authority and modeled boundary cases."""

from collections import defaultdict
from pathlib import Path
from tempfile import TemporaryDirectory

from check_model import export_graph, reference
from check_uc01_workflow import invoke
from check_uc02_lifecycle import StateTrace, dispatch

ROOT = Path(__file__).resolve().parents[2]
SYSTEM = "SysengSystem::Syseng"
BROKER = "SysengBrokerArchitecture::LocalBroker"
ADAPTER = "SysengProjectServices::ModelAdapter"
PROVIDER = "SysengDesktopDeployment::UC08ScenarioExecutionProvider"
NATIVE = "SysengUC08NativeExecutionInterface::"
NATIVE_PORT = NATIVE + "NativeScenarioExecutionPort"
CLI = "SysengHostArchitecture::EngineerCli"
CONTRACTS = "SysengWorkflowContracts::"
DELEGATED = {
    "codexRequests", "claudeCodeRequests", "codexAttempts", "claudeCodeAttempts",
    "humanDecisions", "engineerRequests",
}
AGENT_UCS = {1, 2, 3, 4, 5, 11, 12, 13, 14}
ENGINEER_UCS = {2, 6, 7, 8, 9, 10}


# Instance paths from the approved system.sysml and broker.sysml. Hosts
# share port definitions, so the terminal port alone cannot identify a peer.
OUTER_PATHS = {
    SYSTEM: {
        "codexMcp": ("codexProfile.mcp", "codexAdapter.client"),
        "claudeCodeMcp": ("claudeCodeProfile.mcp", "claudeCodeAdapter.client"),
        "codexDispatch": ("codexAdapter.broker", "broker.codexTools"),
        "claudeCodeDispatch": ("claudeCodeAdapter.broker", "broker.claudeCodeTools"),
        "codexObservation": ("codexProfile.observation", "broker.codexObservations"),
        "claudeCodeObservation": ("claudeCodeProfile.observation", "broker.claudeCodeObservations"),
        "engineerReview": ("engineerCli.broker", "broker.engineerDecisions"),
        "engineerWorkflow": ("engineerCli.workflows", "broker.engineerWorkflows"),
    },
    BROKER: {
        "codexRequests": ("codexTools", "gateway.agentTools"),
        "claudeCodeRequests": ("claudeCodeTools", "gateway.agentTools"),
        "codexAttempts": ("codexObservations", "gateway.hostObservations"),
        "claudeCodeAttempts": ("claudeCodeObservations", "gateway.hostObservations"),
        "humanDecisions": ("engineerDecisions", "designControl.reviews"),
        "engineerRequests": ("engineerWorkflows", "gateway.engineerWork"),
        "designOperations": ("gateway.design", "designControl.work"),
        "planningOperations": ("gateway.plans", "planning.work"),
        "generationOperations": ("gateway.generation", "artifactGeneration.work"),
        "reviewOperations": ("gateway.review", "modelReviewAndExecution.work"),
        "evidenceOperations": ("gateway.evidence", "codeEvidence.work"),
        "governedRecords": ("gateway.records", "projectRecords.access"),
        "governedModelAccess": ("gateway.modelAccess", "modelAdapter.access"),
        "governedRepositoryAccess": ("gateway.repositoryAccess", "repositoryAdapter.access"),
        "governedCheckExecution": ("gateway.checks", "testRunner.execute"),
    },
}


def outer_path(by_id, connector, side, port, owner):
    end, = ref_ids(connector, side)
    if end == port["@id"]:
        assert by_id[reference(port, "owner")]["qualifiedName"] == owner
        return port["declaredName"]
    path = ref_ids(by_id[end], "chainingFeature")
    assert len(path) == 2 and path[1] == port["@id"], connector["qualifiedName"]
    instance = by_id[path[0]]
    assert by_id[reference(instance, "owner")]["qualifiedName"] == owner
    assert ref_ids(instance, "partDefinition") == [reference(port, "owner")], instance["qualifiedName"]
    return instance["declaredName"] + "." + port["declaredName"]


def ref_ids(node, field):
    return [ref["@id"] for ref in node.get(field, [])]


def check_native_route(by_id, connector, source, target, port_type):
    """Require the private adapter path, including the selected provider instance."""
    assert connector["qualifiedName"] == f"{ADAPTER}::nativeExecution"
    assert source["qualifiedName"] == f"{ADAPTER}::nativeScenario"
    assert target["qualifiedName"] == f"{PROVIDER}::execute"
    assert by_id[port_type]["qualifiedName"] == NATIVE_PORT
    assert ref_ids(target, "portDefinition") == [port_type]
    for node in (connector, source):
        membership = by_id[reference(node, "owningMembership")]
        assert membership["visibility"] == "private", node["qualifiedName"]

    assert ref_ids(connector, "source") == [source["@id"]]
    chain = by_id[ref_ids(connector, "target")[0]]
    path = ref_ids(chain, "chainingFeature")
    assert len(path) == 2 and path[1] == target["@id"], path
    instance = by_id[path[0]]
    assert instance["qualifiedName"] == f"{ADAPTER}::scenarioExecution"
    assert ref_ids(instance, "partDefinition") == [reference(target, "owner")]


def check_connections(by_id):
    conjugate = {reference(node, "conjugatedPortDefinition"): node["@id"]
                 for node in by_id.values() if node["@type"] == "PortDefinition"}
    topology = [node for node in by_id.values() if node["@type"] == "ConnectionUsage"
                and by_id[reference(node, "owner")].get("qualifiedName") in {SYSTEM, BROKER, ADAPTER}]

    def endpoint(connector, side):
        end, = ref_ids(connector, side)
        return by_id[reference(by_id[end], "featureTarget") or end]

    def port_signature(port):
        assert port["@type"] == "PortUsage", port.get("qualifiedName")
        port_type, = ref_ids(port, "portDefinition")
        definition = by_id[conjugate.get(port_type, port_type)]
        assert definition["qualifiedName"].startswith("Syseng"), port.get("qualifiedName")
        members = [by_id[member] for member in ref_ids(definition, "ownedMember")]
        directions = {member.get("direction") for member in members if member["@type"] == "ItemUsage"}
        assert directions == {"in", "out"}, definition["qualifiedName"]
        return definition["@id"], port_type in conjugate

    routes = {}
    for connector in topology:
        source, target = (endpoint(connector, side) for side in ("source", "target"))
        source_type, source_conjugated = port_signature(source)
        target_type, target_conjugated = port_signature(target)
        owner = by_id[reference(connector, "owner")]["qualifiedName"]
        delegated = owner == BROKER and connector["declaredName"] in DELEGATED
        assert source_type == target_type, connector["qualifiedName"]
        assert (source_conjugated == target_conjugated) == delegated, connector["qualifiedName"]
        if owner == ADAPTER:
            check_native_route(by_id, connector, source, target, source_type)
        else:
            paths = (outer_path(by_id, connector, "source", source, owner),
                     outer_path(by_id, connector, "target", target, owner))
            assert connector["qualifiedName"] == owner + "::" + connector["declaredName"]
            assert OUTER_PATHS[owner].get(connector["declaredName"]) == paths, (connector["qualifiedName"], paths)
        assert connector["qualifiedName"] not in routes, connector["qualifiedName"]
        routes[connector["qualifiedName"]] = (source["qualifiedName"], target["qualifiedName"])

    assert f"{ADAPTER}::nativeExecution" in routes
    assert len(routes) == 24, len(routes)
    assert routes[f"{SYSTEM}::engineerReview"] == (f"{CLI}::broker", f"{BROKER}::engineerDecisions")
    assert routes[f"{SYSTEM}::engineerWorkflow"] == (f"{CLI}::workflows", f"{BROKER}::engineerWorkflows")
    assert routes[f"{BROKER}::engineerRequests"] == (
        f"{BROKER}::engineerWorkflows", "SysengOperationGateway::OperationGateway::engineerWork")

    def item_ports(name):
        definition, = (node for node in by_id.values() if node.get("qualifiedName") == name)
        return {member["declaredName"]: member for member in
                (by_id[key] for key in ref_ids(definition, "ownedMember")) if member["@type"] == "ItemUsage"}

    native_fields = item_ports(NATIVE_PORT)
    expected = {
        "launch": ("in", "NativeScenarioLaunch"),
        "cancel": ("in", "NativeScenarioCancel"),
        "evidence": ("out", "NativeScenarioFrame"),
    }
    assert native_fields.keys() == expected.keys(), native_fields.keys()
    for name, (direction, item_type) in expected.items():
        field = native_fields[name]
        assert field["direction"] == direction, field["qualifiedName"]
        definition, = ref_ids(field, "itemDefinition")
        assert by_id[definition]["qualifiedName"] == NATIVE + item_type, field["qualifiedName"]

    workflow_fields = item_ports("SysengWorkflowDispatchInterface::WorkflowDispatchPort")
    exchanges = {
        "SysengModelEvidenceInterface::ModelEvidencePort": {
            "request": "modelRequest", "result": "modelEvidence"},
        "SysengRepositoryEvidenceInterface::RepositoryEvidencePort": {
            "request": "repositoryRequest", "result": "repositoryEvidence"},
        "SysengRecordsInterface::ProjectRecordsPort": {
            "selection": "recordSelection", "records": "projectRecords",
            "update": "recordUpdate", "commit": "commitReceipt"},
        "SysengVerificationExecutionInterface::VerificationExecutionPort": {
            "target": "checkTarget", "result": "runnerEvidence"},
    }
    for provider, fields in exchanges.items():
        provider_fields = item_ports(provider)
        for provider_name, owner_name in fields.items():
            provider_field = provider_fields[provider_name]
            owner_field = workflow_fields[owner_name]
            assert ref_ids(provider_field, "itemDefinition") == ref_ids(owner_field, "itemDefinition"), owner_name
            assert {provider_field["direction"], owner_field["direction"]} == {"in", "out"}, owner_name
    runner_type, = ref_ids(workflow_fields["runnerEvidence"], "itemDefinition")
    runner_fields = {by_id[key]["declaredName"] for key in ref_ids(by_id[runner_type], "ownedMember")
                     if by_id[key]["@type"] in {"ItemUsage", "AttributeUsage"}}
    assert runner_fields == {"launchCause", "launchObservations", "ended"}, runner_fields
    policy_fields = item_ports("SysengRecordsInterface::ProjectRecordsResult")
    policy_type, = ref_ids(policy_fields["policy"], "itemDefinition")
    stored_names = {by_id[key]["declaredName"] for key in ref_ids(by_id[policy_type], "ownedMember")}
    assert {"attemptId", "operation", "policyRevision"}.issubset(stored_names), stored_names
    assert stored_names.isdisjoint({"toolAvailable", "actualRoute"}), stored_names
    attempt = item_ports("SysengRecordsInterface::RecordSelection")["attempt"]
    attempt_type, = ref_ids(attempt, "itemDefinition")
    assert by_id[attempt_type]["qualifiedName"] == "SysengUC15Interface::AgentAttempt"
    print("24 typed connections use compatible peer or delegation directions.")
    print("Workflow owners exchange typed requests and evidence with all four providers through the gateway.")


def check_catalog(by_id):
    by_name = {node["qualifiedName"]: node for node in by_id.values() if node.get("qualifiedName")}
    parents = defaultdict(set)
    for node in by_id.values():
        if node["@type"] == "Subclassification":
            parents[reference(node, "specific")].add(reference(node, "general"))

    def ancestors(node_id):
        found = set()
        pending = list(parents[node_id])
        while pending:
            parent = pending.pop()
            if parent not in found:
                found.add(parent)
                pending.extend(parents[parent])
        return found

    protected = {
        f"{CONTRACTS}AuthenticatedCaller", "SysengUC15Interface::AgentAttempt",
        "SysengUC15Effect::AttemptConditions", "SysengUC02Attempt::PlanningAttempt",
        "SysengUC02Attempt::RequestEvidence", "SysengUC10Attempt::RunnerEvidence",
        "SysengUC01Drafts::UC01ApprovalReply", "SysengUC01Checks::UC01ValidationAttempt",
        "SysengUC14Validation::Submission", "SysengRecordsInterface::StoreReceipt",
    }
    trusted_names = {
        "callerId", "principalId", "projectId", "role", "responder", "attemptId",
        "actualRoute", "saveSucceeded", "checkedInputs", "actualBuild",
        "allChecksSucceeded", "stepPermits", "toolAvailable",
    }

    def check_caller_fields(item):
        pending = [item["@id"]]
        visited = set()
        while pending:
            node = by_id.get(pending.pop())
            # The compact export references standard-library types without exporting them.
            if node is None or node["@id"] in visited or node.get("isLibraryElement"):
                continue
            visited.add(node["@id"])
            assert node.get("qualifiedName") not in protected, node.get("qualifiedName")
            pending.extend(parents[node["@id"]])
            for member in (by_id[key] for key in ref_ids(node, "ownedMember")):
                if member["@type"] in {"ItemUsage", "AttributeUsage"}:
                    assert member["declaredName"] not in trusted_names, member["qualifiedName"]
                    pending.extend(ref_ids(member, "type"))

    catalog = (ROOT / "docs/interfaces.md").read_text(encoding="utf-8")
    items = set()
    use_cases = set()
    agent_base = by_name[f"{CONTRACTS}AgentCall"]["@id"]
    engineer_base = by_name[f"{CONTRACTS}EngineerCall"]["@id"]
    reply_base = by_name[f"{CONTRACTS}WorkflowReply"]["@id"]
    for row in catalog.splitlines():
        if not row.startswith("| UC"):
            continue
        use, channel, _, request, reply, trace = [field.strip() for field in row.split("|")[1:-1]]
        uc = int(use[2:])
        request_type = by_name[request.strip("`")]
        reply_type = by_name[reply.strip("`")]
        roles = ancestors(request_type["@id"])
        is_agent = "MCP" in channel
        is_engineer = "CLI" in channel
        assert (agent_base in roles) == is_agent, request
        assert (engineer_base in roles) == is_engineer, request
        assert not is_agent or uc in AGENT_UCS, request
        assert not is_engineer or uc in ENGINEER_UCS or (
            uc == 1 and request_type["qualifiedName"] == "SysengUC01EarlySimulationInterface::RequestEarlySimulation"
        ), request
        assert reply_base in ancestors(reply_type["@id"]), reply
        assert f"R-UC{uc:02}" in trace and f"VC-UC{uc:02}" in trace, use
        check_caller_fields(request_type)
        assert request_type["@id"] not in items, request
        items.add(request_type["@id"])
        use_cases.add(uc)

    public = {node["@id"] for node in by_id.values() if node["@type"] == "ItemDefinition"
              and not node.get("isAbstract") and ancestors(node["@id"]) & {agent_base, engineer_base}}
    assert public == items, (public - items, items - public)
    assert use_cases == AGENT_UCS | ENGINEER_UCS
    for command in ("ReadReviewOffer", "DecideReviewOffer", "ReopenApprovedStage"):
        review = by_name[f"SysengUC01ReviewInterface::{command}"]
        assert not ancestors(review["@id"]) & {agent_base, engineer_base}
        check_caller_fields(review)
    assert "R-UC15-01–04" in catalog and "VC-UC15-01–04" in catalog
    print(f"{len(items)} caller request types and the protected review and UC15 channels cover UC01–UC15.")


def check_native_fixtures():
    fixture = Path(__file__).with_name("Stage7_interface_fixtures.sysml")
    checks = invoke("sysml", [ROOT / "model"],
                    ["-action", "Stage7InterfaceFixtures::verifyBoundaries"],
                    fixture.read_text(encoding="utf-8"))
    check, = checks
    pins = {pin["name"]: pin["value"] for pin in check["values"] if "." not in pin["name"]}
    assert len(pins) == 15 and all(value == "true" for value in pins.values()), pins
    print("15 native checks cover current and stale offers, role, scoped evidence and UC15 effects.")

    trace = StateTrace()
    owner = ("engineer", "R7", "old")
    projection = "SysengUC02Interface::PublicPlanningReply(r.life.latestReply)"
    no_plan = f"{projection}.returnedPlan->isEmpty()"
    trace.send("r", dispatch("engineer", "R7", fresh=True, save=False), "awaitingSave")
    trace.observe("r", "saveBlocker", "engineer", "R7", accepted=owner,
                  extra=(no_plan, "r.life.lastAccepted.record.plan->notEmpty()"))
    trace.outputs.append("out item candidate : ImplementationPlan[0..1] = ();")
    trace.steps.append("then action { assign candidate := r.life.lastAccepted.record.plan; }")
    trace.send("r", dispatch("other", "R7"), "awaitingSave")
    trace.observe("r", "refused", "other", "R7", accepted=owner,
                  extra=(no_plan, "r.life.lastAccepted.record.plan == candidate"))
    trace.send("r", dispatch("engineer", "R7"), "closed")
    trace.observe("r", "plan", "engineer", "R7", accepted=owner,
                  extra=(f"{projection}.returnedPlan == candidate",))
    trace.send("r", dispatch("engineer", "R7"), "closed")
    trace.observe("r", "refused", "engineer", "R7", accepted=owner,
                  extra=(no_plan, "r.life.lastAccepted.record.plan == candidate"))
    trace.run("Planning interface projection preserves save and refusal semantics", saves=2, returns=1)


def main():
    with TemporaryDirectory(prefix="syseng-stage7-interfaces-") as directory:
        graph = export_graph("sysml", ROOT, Path(directory), sorted((ROOT / "model").rglob("*.sysml")))
    by_id = {node["@id"]: node for node in graph}
    check_connections(by_id)
    check_catalog(by_id)
    check_native_fixtures()


if __name__ == "__main__":
    main()
