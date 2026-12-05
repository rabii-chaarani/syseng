"""Generate a Red/Green task plan from the OpenSysML plan and test scaffold."""

import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

sys.dont_write_bytecode = True
from generate_scaffold import invoke, snapshot_model

ORDER = "SysengTDDPlan::OrderedKeys()"
BATCHES = "SysengTDDPlan::ParallelKeys()"
VERIFICATION_STEPS = {"check", "verify", "verify-wiring", "integrated-evidence"}


def connected_endpoints(tasks, component, model, contracts):
    endpoints = {}
    for name, wire in tasks.items():
        if ".wire." not in name or component not in wire["prerequisites"]:
            continue
        references = wire.get("model")
        if not isinstance(references, list) or len(references) != 3:
            return {}
        matches = [endpoint for endpoint in references[1:]
                   if isinstance(endpoint, str) and endpoint.rpartition("::")[0] in model]
        required = [dep for dep in wire["prerequisites"] if dep.startswith("PortContracts.")]
        if len(matches) != 1 or len(required) != 1:
            return {}
        endpoint, = matches
        contract, = required
        original, wires = endpoints.setdefault(endpoint, (contract, []))
        if original != contract or contract not in contracts:
            return {}
        wires.append(name)
    return endpoints


def add_endpoint_subtask(refined, parent, endpoint, contract, wires):
    task = refined[parent]
    group = task["group"]
    port = endpoint.rpartition("::")[2]
    child = f"{group}.port.{port}.implement"
    if child in refined:
        raise ValueError(f"Component subtask already exists: {child}.")
    refined[child] = {
        "group": group,
        "label": f"Implement {group} {port} endpoint",
        "outcome": f"Build {endpoint} against {contract} and observe replies, blockers, and state with a controlled peer.",
        "model": [*task["model"], endpoint],
        "prerequisites": [dep for dep in task["prerequisites"] if dep == contract or not dep.startswith("PortContracts.")],
    }
    for name in wires:
        wire = refined[name]
        refined[name] = {**wire, "prerequisites": [child if dep == parent else dep for dep in wire["prerequisites"]]}
    return child


def split_component_tasks(tasks):
    refined, subtasks = dict(tasks), {}
    for name, task in tasks.items():
        if set(task["prerequisites"]) - tasks.keys():
            raise ValueError(f"Unresolved prerequisite for {name}.")
    for name, task in tasks.items():
        if name != f"{task['group']}.implement":
            continue
        contracts = {dep for dep in task["prerequisites"] if dep.startswith("PortContracts.")}
        endpoints = connected_endpoints(tasks, name, task["model"], contracts)
        ports = {endpoint.rpartition("::")[2] for endpoint in endpoints}
        if len(endpoints) < 2 or len(ports) != len(endpoints) or "" in ports:
            continue
        if {contract for contract, _ in endpoints.values()} != contracts:
            continue

        subtasks[name] = [add_endpoint_subtask(refined, name, endpoint, contract, wires)
                          for endpoint, (contract, wires) in sorted(endpoints.items())]
    return refined, subtasks


def with_red_green(plan, scaffold, *, component_subtasks=False):
    original = plan["tasks"]
    if not original or any(key.endswith(".red") for key in original):
        raise ValueError("Use the architecture plan as the base input.")
    cases = {test["id"]: test for test in scaffold["verificationTests"]}
    if len(cases) != len(scaffold["verificationTests"]):
        raise ValueError("The scaffold has duplicate verification case IDs.")

    subtasks = {}
    if component_subtasks:
        original, subtasks = split_component_tasks(original)

    tasks = {}
    assigned_cases = set()
    referenced_cases = set()
    for key, base in original.items():
        prerequisites = base["prerequisites"]
        if set(prerequisites) - original.keys():
            raise ValueError(f"Unresolved prerequisite for {key}.")
        case_ids = base.get("verificationCases", [])
        if set(case_ids) - cases.keys():
            raise ValueError(f"Missing verification scaffold entry for {key}.")
        referenced_cases.update(case_ids)
        use_case = key.rsplit(".", 1)[-1]
        if use_case in VERIFICATION_STEPS:
            tasks[key] = {
                **base, "phase": "verification",
                "verificationTests": [cases[case_id] for case_id in case_ids],
            }
            continue

        owned_cases = [case_id for case_id in case_ids if cases[case_id]["useCase"] == use_case]
        overlap = set(owned_cases) & assigned_cases
        if overlap:
            raise ValueError(f"Multiple Red owners for {', '.join(sorted(overlap))}.")
        assigned_cases.update(owned_cases)
        tests = [cases[case_id] for case_id in owned_cases]
        red = f"{key}.red"
        tasks[red] = {
            "group": base["group"],
            "phase": "red",
            "label": f"Red test for {key}",
            "implementationTask": key,
            "expectedBehavior": base["outcome"],
            "outcome": "Write and run focused tests for the expected behavior. Record the intended failure before implementation.",
            "model": base["model"],
            "prerequisites": prerequisites,
            "verificationCases": owned_cases,
            "verificationTests": tests,
        }
        tasks[key] = {
            **base,
            "phase": "green",
            "prerequisites": [red],
            "verificationTests": tests,
            "outcome": f"{base['outcome']} Run the same Red tests again and record passing results.",
        }
    if referenced_cases != assigned_cases:
        missing = ", ".join(sorted(referenced_cases - assigned_cases))
        raise ValueError(f"No owning Red task for {missing}.")
    for parent, children in subtasks.items():
        tasks[parent]["subtasks"] = children
        tasks[parent]["prerequisites"].extend(children)
        for child in children:
            tasks[child]["prerequisites"].append(f"{parent}.red")
    return tasks


def native_plan_source(tasks):
    members = []
    for key, task in sorted(tasks.items()):
        prerequisites = ", ".join(json.dumps(dep) for dep in task["prerequisites"])
        members.append(
            f"new ImplementationTask(sourceElement = {json.dumps(key)}, "
            f"prerequisites = ({prerequisites}), observableOutcome = {json.dumps(task['outcome'])})"
        )
    return """package SysengTDDPlan {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import ControlFunctions::*;
    private import SysengPlanningTypes::ImplementationTask;
    private import SysengUC02Ordering::OrderTasks;

    calc def PlanTasks {
        return item tasks : ImplementationTask[*] ordered = (
            """ + ",\n            ".join(members) + """);
    }

    calc def OrderedKeys {
        return attribute keys : String[*] ordered = OrderTasks(PlanTasks(), ()).sourceElement;
    }

    calc def ReadyBatches {
        in ref remaining : ImplementationTask[*] ordered;
        in attribute completed : String[*];
        ref ready : ImplementationTask[*] ordered = remaining->select {
            in task : ImplementationTask;
            task.prerequisites->forAll { in key : String; completed->includes(key) }
        };
        return attribute keys : String[*] ordered nonunique =
            if remaining->isEmpty() ? () else
            if ready->isEmpty() ? ("#blocked") else (
                ready.sourceElement, "#batch",
                ReadyBatches(remaining->select {
                    in task : ImplementationTask; not ready.sourceElement->includes(task.sourceElement)
                }, (completed, ready.sourceElement))
            );
    }

    calc def ParallelKeys {
        return attribute keys : String[*] ordered nonunique = ReadyBatches(PlanTasks(), ());
    }
}
"""


def validate_order(tasks, linear, tokens):
    position = {key: number for number, key in enumerate(linear, 1)}
    if position.keys() != tasks.keys() or len(linear) != len(tasks):
        raise ValueError("OpenSysML did not return each task exactly once.")
    for key, task in tasks.items():
        if any(position[dep] >= position[key] for dep in task["prerequisites"]):
            raise ValueError(f"OpenSysML placed {key} before a prerequisite.")

    batches = [[]]
    for token in tokens:
        if token == "#batch":
            batches.append([])
        else:
            batches[-1].append(token)
    if batches.pop() or "#blocked" in tokens:
        raise ValueError("OpenSysML did not return complete parallel batches.")
    complete = set()
    for batch in batches:
        ready = {key for key in tasks.keys() - complete
                 if set(tasks[key]["prerequisites"]) <= complete}
        if not ready or set(batch) != ready or len(batch) != len(ready):
            raise ValueError("An OpenSysML batch differs from its ready task set.")
        complete.update(batch)
    if complete != tasks.keys():
        raise ValueError("OpenSysML returned an incomplete batch schedule.")
    return batches


def generate(sysml, base_data, scaffold_data, *, component_subtasks=False):
    base = json.loads(base_data)
    scaffold = json.loads(scaffold_data)
    tasks = with_red_green(base, scaffold, component_subtasks=component_subtasks)
    with TemporaryDirectory(prefix="syseng-tdd-model-") as temporary:
        revision, files = snapshot_model(Path(temporary))
        if revision != base["modelRevision"] or revision != scaffold["modelRevision"]:
            raise ValueError("The model, architecture plan and verification scaffold must share a revision.")
        checks = invoke(sysml, files, ["-calc", ORDER, "-calc", BATCHES], native_plan_source(tasks))
    linear, tokens = (json.loads(check["values"][0]["value"]) for check in checks)
    batches = validate_order(tasks, linear, tokens)
    position = {key: order for order, key in enumerate(linear, 1)}
    batch_of = {key: batch for batch, ready in enumerate(batches, 1) for key in ready}
    return {
        "modelRevision": revision,
        "basePlanSha256": hashlib.sha256(base_data).hexdigest(),
        "verificationScaffoldSha256": hashlib.sha256(scaffold_data).hexdigest(),
        "orderedKeys": linear,
        "parallelBatches": batches,
        "tasks": {key: {**task, "order": position[key], "batch": batch_of[key]}
                  for key, task in sorted(tasks.items())},
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("architecture_plan", type=Path)
    parser.add_argument("verification_scaffold", type=Path)
    parser.add_argument("tdd_plan", type=Path, help="Path to a new TDD plan JSON file.")
    parser.add_argument("--sysml", default="sysml", help="OpenSysML executable.")
    parser.add_argument("--component-subtasks", action="store_true",
                        help="Plan separate Red/Green tasks for distinct modeled component endpoints.")
    args = parser.parse_args()
    try:
        plan = generate(args.sysml, args.architecture_plan.read_bytes(), args.verification_scaffold.read_bytes(),
                        component_subtasks=args.component_subtasks)
        with args.tdd_plan.open("x", encoding="utf-8") as file:
            json.dump(plan, file, indent=2, ensure_ascii=False)
            file.write("\n")
    except (OSError, ValueError, subprocess.TimeoutExpired) as error:
        parser.exit(1, f"TDD plan: {error}\n")
    print(f"OpenSysML ordered {len(plan['tasks'])} tasks in {len(plan['parallelBatches'])} batches.")
    print(args.tdd_plan.resolve())


if __name__ == "__main__":
    main()
