"""Compile standalone verification drivers for cases with a linear action body."""

from collections import defaultdict
from dataclasses import dataclass
import json
from pathlib import Path
import re
import shutil
from types import SimpleNamespace

from go_compiler_contracts import MEMBER_KINDS, multiplicity
from go_compiler_expressions import expression_source
from go_compiler_graphs import export_names
from go_compiler_inventory import inventory
from go_compiler_model import SUBJECT
from go_compiler_model import Model, export_model, refs
from go_compiler_tables import component_tables, type_name


class UnsupportedProcedure(ValueError):
    """The modeled procedure needs a different verification driver."""


@dataclass(frozen=True)
class Replay:
    case: object
    program: dict
    roots: tuple
    scenarios: tuple
    parameter: str
    receiver: object
    observations: dict


def slot(model, field):
    name = field.get("declaredName")
    if not name:
        candidates = refs(field, "redefinedFeature") or tuple(
            key for relation in refs(field, "ownedRedefinition")
            for key in refs(model.elements[relation], "redefinedFeature")
        )
        if len(candidates) != 1:
            raise UnsupportedProcedure(f"{field['@id']} has no resolved feature name")
        base, = candidates
        name = model.elements[base]["declaredName"]
    result = {"name": name, "direction": field.get("direction") or "",
              "types": [type_name(model, key) for key in refs(field, "definition")]}
    card = multiplicity(model, field)
    if card in {"optional", "sequence"}:
        result["optional"] = True
    if card in {"sequence", "nonempty"}:
        result["many"] = True
    if value := refs(field, "value"):
        child, = value
        result["value"] = {"id": child}
    return result


def statement(model, node):
    if node["@type"] != "AssignmentActionUsage":
        raise UnsupportedProcedure(f"{node['@id']} requires a non-assignment verification step")
    destination, = refs(node, "sysx:target")
    target = model.elements[destination]
    if target["@type"] != "FeatureReferenceExpression":
        raise UnsupportedProcedure(f"{node['@id']} assigns to a nonlocal verification slot")
    feature, = refs(target, "referent")
    value, = refs(node, "value")
    return {"kind": "assign", "name": model.elements[feature]["declaredName"], "value": {"id": value}}


def receiver_for(model, case, subject, tables, component):
    if subject is None:
        raise UnsupportedProcedure(f"{case.id} sends to a subject that is not bound")
    subject_type, = refs(subject, "definition")
    declaration = model.elements[subject_type]
    exhibit = [item for item in model.members(declaration) if item["@type"] == "ExhibitStateUsage"]
    if len(exhibit) != 1:
        raise UnsupportedProcedure(f"{case.id} needs a dedicated multi-instance driver")
    type_id, = refs(exhibit[0], "definition")
    effective = [binding.qualified for binding in component.behaviors
                 if binding.kind == "state" and binding.definition == type_id]
    if len(effective) != 1:
        raise UnsupportedProcedure(f"{case.id} has no unique compiled receiver")
    name, = effective
    transitions = tables["machines"][name].get("transitions") or ()
    if any(step.get("trigger", {}).get("kind") not in {None, "accept", "change"} for step in transitions):
        raise UnsupportedProcedure(f"{case.id} uses a clock-dependent receiver")
    return {"field": subject["declaredName"], "type": type_name(model, subject_type),
            "member": exhibit[0]["declaredName"], "memberType": type_name(model, type_id),
            "machine": name, "sites": [],
            **({"modeled_save_receipt": True}
               if "SysengUC02Save::SavePlanningCandidate" in tables["providers"] else {})}


def observation_barrier(model, step):
    argument, = refs(step, "payloadArgument")
    trigger = model.elements[argument]
    duration, = refs(trigger, "argument")
    quantity = model.elements[duration]
    operands = refs(quantity, "argument")
    if (trigger["@type"] != "TriggerInvocationExpression" or trigger.get("kind") != "after"
            or quantity.get("operator") != "[" or len(operands) != 2
            or model.elements[operands[0]]["@type"] != "LiteralInteger"
            or model.elements[operands[0]]["value"] <= 0):
        raise UnsupportedProcedure(f"{step['@id']} needs a timed simulation driver")


def procedure_table(model, case, tables, component):
    procedure = model.elements[case.procedure]
    name = procedure["qualifiedName"]
    members = [feature for feature in model.members(procedure) if feature.get("sysx:sourceLine")]
    parameters, attributes = [], []
    subject = None
    for field in members:
        if field["@type"] not in MEMBER_KINDS:
            continue
        membership = model.elements.get(next(iter(refs(field, "owningMembership")), ""), {})
        if membership.get("@type") == "SubjectMembership":
            subject = field
            continue
        item = slot(model, field)
        (parameters if item["direction"] else attributes).append(item)
    inputs = [field["name"] for field in parameters if field["direction"] == "in"]
    if len(inputs) != 1:
        raise UnsupportedProcedure(f"{case.id} needs a multi-argument or bound-subject driver")
    receiver, observations = None, {}
    if any(step["@type"] == "SendActionUsage" for step in members):
        receiver = receiver_for(model, case, subject, tables, component)
        parameters.append(slot(model, subject))
    sender = f"{name}::FixtureSend"

    nodes = []
    identities = {}
    barriers = set()
    for step in members:
        kind = step["@type"]
        if kind not in {"ActionUsage", "PerformActionUsage", "SendActionUsage", "AcceptActionUsage"}:
            continue
        scope = step.get("qualifiedName") or step.get("sysx:positionalName")
        if not scope:
            raise UnsupportedProcedure(f"{case.id} has an unnamed verification step")
        number = len(nodes) + 1
        entry = {"id": number, "kind": "action usage", "name": step.get("declaredName") or f"step{number}",
                 "scope": scope}
        identities[step["@id"]] = number
        if kind == "SendActionUsage":
            destination, = refs(step, "receiverArgument")
            if refs(model.elements[destination], "referent") != (subject["@id"],):
                raise UnsupportedProcedure(f"{scope} has a nonlocal verification receiver")
            payload, = refs(step, "payloadArgument")
            entry["performs"] = [sender]
            entry["features"] = [{"name": "message", "direction": "in", "optional": True,
                                  "value": {"id": payload}}]
            binding = f"{name}::observation::{number}"
            observations[binding] = entry["name"]
            entry["observation"] = binding
            receiver["sites"].append(scope)
            nodes.append(entry)
            continue
        if kind == "AcceptActionUsage":
            if receiver is None:
                raise UnsupportedProcedure(f"{scope} waits without a controlled receiver")
            observation_barrier(model, step)
            barriers.add(number)
            nodes.append(entry)
            continue
        performed = refs(step, "definition")
        owned = [model.elements[key] for key in refs(step, "ownedMember")
                 if model.elements[key].get("sysx:sourceLine")]
        if performed:
            targets = [type_name(model, key) for key in performed]
            if not set(targets).issubset(tables["actions"]):
                raise UnsupportedProcedure(f"{scope} invokes behavior outside the generated component")
            entry["performs"] = targets
        fields = [slot(model, feature) for feature in owned if feature["@type"] in MEMBER_KINDS]
        body = [statement(model, child) for child in owned
                if child["@type"] not in MEMBER_KINDS | {"Documentation"}]
        if fields:
            entry["features"] = fields
        if body:
            entry["body"] = body
        nodes.append(entry)

    edges = []
    start, end = 0, len(nodes) + 1
    for step in members:
        if step["@type"] != "SuccessionAsUsage":
            continue
        source, = refs(step, "source")
        target, = refs(step, "target")
        if source not in identities and model.library.get(source, {}).get("qualifiedName") != "Actions::Action::start":
            raise UnsupportedProcedure(f"{case.id} has a nonlocal verification succession source")
        if target not in identities and model.library.get(target, {}).get("qualifiedName") != "Actions::Action::done":
            raise UnsupportedProcedure(f"{case.id} has a nonlocal verification succession target")
        edges.append({"source": identities.get(source, start), "target": identities.get(target, end)})
    if sorted((edge["source"], edge["target"]) for edge in edges) != [(i, i + 1) for i in range(end)]:
        raise UnsupportedProcedure(f"{case.id} does not have a linear verification action body")
    if receiver:
        if any(i + 1 >= len(nodes) or nodes[i + 1]["id"] not in barriers
               for i, node in enumerate(nodes) if "observation" in node):
            raise UnsupportedProcedure(f"{case.id} sends competing messages before observing quiescence")
        expanded = []
        for node in nodes:
            binding = node.pop("observation", None)
            expanded.append(node)
            if binding:
                expanded.append({"kind": "action usage", "scope": binding, "body": [
                    {"kind": "assign", "name": receiver["field"], "value": {"id": binding}},
                ]})
        nodes = expanded
        for number, entry in enumerate(nodes, start=1):
            entry["id"] = number
        end = len(nodes) + 1
        edges = [{"source": i, "target": i + 1} for i in range(end)]
    record = {"name": name, "scope": name, "kind": "actionDef",
              "initial": start, "finals": [end], "parameters": parameters, "attributes": attributes,
              "nodes": [{"id": start, "kind": "start", "name": "start"}, *nodes,
                        {"id": end, "kind": "end", "name": "done"}], "edges": edges}
    return record, inputs[0], receiver, observations


def expression_ids(node):
    if isinstance(node, dict):
        if set(node) == {"id"} and isinstance(node["id"], str):
            yield node["id"]
        else:
            for child in node.values():
                yield from expression_ids(child)
    elif isinstance(node, list):
        for child in node:
            yield from expression_ids(child)


def expected_observations(report, outputs):
    observed = {"verdict": report["verdict"]}
    for name, value in report["observations"].items():
        if name == "verdict" or name not in outputs:
            continue
        try:
            observed[name] = json.loads(value)
        except ValueError as error:
            if re.fullmatch(r"Instance\(ID: \d+\)", value):
                # The case verdict checks the record. The native run-local ID has no portable value.
                observed[name] = {"$record": True}
            elif re.fullmatch(r"(?:[A-Za-z0-9_]+::)+[A-Za-z0-9_]+", value):
                observed[name] = value.rsplit("::", 1)[-1]
            else:
                raise UnsupportedProcedure(f"Observation {name} needs a structured verification decoder") from error
    return observed


def compile_case(model, case, component, tables, root_expressions, enrollment, native):
    if enrollment.get("provider"):
        raise UnsupportedProcedure(f"{case.id} requires an explicit verification provider")
    table, parameter, receiver, observations = procedure_table(model, case, tables, component)
    outputs = {pin["name"] for pin in table["parameters"] if pin["direction"] == "out"}
    scenarios = []
    for sample, observation in zip(enrollment["scenarios"], native):
        try:
            data = model.named(sample["args"], {"ItemUsage"})
        except ValueError as error:
            raise UnsupportedProcedure(str(error)) from error
        expression, = refs(data, "value")
        trace = None
        if "trace" in enrollment:
            trace = {"events": enrollment["trace"]["events"], "steps": observation["trace"]["steps"]}
        scenarios.append((sample["name"], expression, expected_observations(observation, outputs), trace))
    if len(scenarios) != len(enrollment["scenarios"]) or len(scenarios) != len(native):
        raise ValueError(f"Native and Go scenarios differ for {case.id}")
    roots = {*root_expressions, *expression_ids(table), *(scenario[1] for scenario in scenarios)}
    return Replay(case, table, tuple(sorted(roots - observations.keys())), tuple(scenarios),
                  parameter, receiver, observations)


def q(value):
    return json.dumps(value, ensure_ascii=False)


HEADER = """// Code generated from the OpenSysML verification procedure. DO NOT EDIT.
package verification_test

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "slices"
    "strings"
    "testing"

    "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
    "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)

"""

TEST_HEADER = """// Code generated from the OpenSysML verification procedure. DO NOT EDIT.
package verification_test

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "slices"
    "strings"
    "testing"

    "github.com/rabii-chaarani/syseng/src/Syseng/modelruntime"
    "github.com/rabii-chaarani/syseng/src/Syseng/modelvalue"
)
"""


def run_source(replay, package_initializer):
    rows = []
    for name, expression, expected, trace in replay.scenarios:
        rows.append("{" + ", ".join(map(q, (name, expression, json.dumps(expected, sort_keys=True),
                                           json.dumps(trace, sort_keys=True)))) + "},")
    test_name = "Test" + replay.case.id.replace("-", "")
    header = HEADER if package_initializer else TEST_HEADER
    receiver_providers = "nil"
    if replay.receiver and replay.receiver.get("modeled_save_receipt"):
        # Verification uses the model's own observation at the typed storage boundary.
        receiver_providers = """modelruntime.Providers{
                    "SysengUC02Save::SaveAndReturn::saveCandidate": func(_ context.Context, supplied modelvalue.Slots) (modelvalue.Slots, error) {
                        return modelvalue.Slots{"stored": supplied["modeledReceipt"]}, nil
                    },
                }"""
    return f"""{header}
{package_initializer}
func {test_name}(t *testing.T) {{
    program, err := verificationProgram()
    if err != nil {{ t.Fatal(err) }}
    var receiver *struct {{
        Field, Type, Member, MemberType, Machine string
        Sites []string
    }}
    if err := json.Unmarshal([]byte({q(json.dumps(replay.receiver, sort_keys=True))}), &receiver); err != nil {{ t.Fatal(err) }}
    for _, sample := range []struct{{ name, expression, expected, trace string }}{{
        {''.join(rows)}
    }} {{
        t.Run(sample.name, func(t *testing.T) {{
            input, err := modelExpressions[sample.expression](modelvalue.Slots{{}})
            if err != nil {{ t.Fatal(err) }}
            slots := modelvalue.Slots{{{q(replay.parameter)}: input}}
            providers := modelruntime.Providers{{}}
            ctx := context.Background()
            if receiver != nil {{
                instance, err := program.NewMachine(receiver.Machine, nil, {receiver_providers})
                if err != nil {{ t.Fatal(err) }}
                snapshot, err := instance.Start(ctx)
                if err != nil {{ t.Fatal(err) }}
                subject := func(current modelruntime.Snapshot) modelvalue.Record {{
                    return modelvalue.Record{{Type: receiver.Type, Fields: modelvalue.Slots{{
                        receiver.Member: modelvalue.Record{{Type: receiver.MemberType, Fields: current.Slots}},
                    }}}}
                }}
                slots[receiver.Field] = subject(snapshot)
                for _, site := range receiver.Sites {{
                    providers[site] = func(ctx context.Context, supplied modelvalue.Slots) (modelvalue.Slots, error) {{
                        message := supplied["message"]
                        if sequence, ok := message.(modelvalue.Sequence); ok {{
                            switch len(sequence) {{
                            case 0: message = nil
                            case 1: message = sequence[0]
                            default: return nil, fmt.Errorf("controlled receiver requires one message")
                            }}
                        }}
                        current := instance.Snapshot()
                        if message != nil {{
                            record, ok := message.(modelvalue.Record)
                            if !ok {{ return nil, fmt.Errorf("controlled receiver expected a record, got %T", message) }}
                            var err error
                            current, err = instance.Send(ctx, modelruntime.Event{{Type: record.Type, Payload: record}})
                            if err != nil {{ return nil, err }}
                        }}
                        return modelvalue.Slots{{"receiver": subject(current)}}, nil
                    }}
                }}
            }}
            result, err := program.Run(ctx, {q(replay.program['name'])}, slots, providers)
            if err != nil {{ t.Fatalf("%v, trace %v", err, result.Trace) }}
            var trace *struct {{ Events, Steps []string }}
            if err := json.Unmarshal([]byte(sample.trace), &trace); err != nil {{ t.Fatal(err) }}
            if trace != nil {{
                var steps []string
                for _, event := range result.Trace {{
                    if event.Kind != "action" {{ continue }}
                    name := event.Name
                    if separator := strings.LastIndex(name, "::"); separator >= 0 {{ name = name[separator+2:] }}
                    if slices.Contains(trace.Events, name) {{ steps = append(steps, name) }}
                }}
                if !slices.Equal(steps, trace.Steps) {{ t.Errorf("action trace %v, want %v", steps, trace.Steps) }}
            }}
            var expected map[string]json.RawMessage
            if err := json.Unmarshal([]byte(sample.expected), &expected); err != nil {{ t.Fatal(err) }}
            for slot, want := range expected {{
                raw := result.Slots[slot]
                if string(want) == `{{"$record": true}}` {{
                    if sequence, ok := raw.(modelvalue.Sequence); ok && len(sequence) == 1 {{
                        raw = sequence[0]
                    }}
                    if _, ok := raw.(modelvalue.Record); !ok {{ t.Errorf("%s got %T, want modeled record", slot, raw) }}
                    continue
                }}
                if raw == nil && string(want) == "[]" {{ raw = modelvalue.Sequence{{}} }}
                if sequence, ok := raw.(modelvalue.Sequence); ok && len(sequence) == 1 && want[0] != '[' {{
                    raw = sequence[0]
                }}
                if raw != nil && want[0] == '[' {{
                    if _, ok := raw.(modelvalue.Sequence); !ok {{ raw = modelvalue.Sequence{{raw}} }}
                }}
                got, err := json.Marshal(raw)
                if err != nil {{ t.Fatal(err) }}
                var canonical bytes.Buffer
                if err := json.Compact(&canonical, want); err != nil {{ t.Fatal(err) }}
                if !bytes.Equal(got, canonical.Bytes()) {{ t.Errorf("%s got %s, want %s", slot, got, &canonical) }}
            }}
        }})
    }}
}}
"""


def direct_replays(model, fixture_model, scope, graphs, cases, registry, native, existing=(), extra=()):
    architecture = {component.path: component for component in scope.architecture}
    grouped, failures = defaultdict(list), {}
    for case in cases:
        if not case.procedure or case.path in existing or case.id not in registry:
            continue
        try:
            component = architecture[case.owner]
            tables, roots = component_tables(model, scope, graphs, component, extra)
            replay = compile_case(fixture_model, case, component, tables, roots,
                                  registry[case.id], native[case.id])
            expression_source(fixture_model, SimpleNamespace(expressions=fixture_model.elements), replay.roots)
        except (KeyError, UnsupportedProcedure, ValueError) as error:
            failures[case.id] = str(error)
            continue
        grouped[case.path[:-1]].append((replay, tables))

    files = {}
    for entries in grouped.values():
        tables = entries[0][1]
        expressions = set()
        bindings = []
        for replay, _ in entries:
            tables["actions"][replay.program["name"]] = replay.program
            expressions.update(replay.roots)
            if replay.receiver:
                sender = replay.program["name"] + "::FixtureSend"
                tables["actions"][sender] = {"name": sender, "scope": sender, "kind": "actionDef",
                                             "parameters": [
                                                 {"name": "message", "direction": "in", "optional": True},
                                                 {"name": "receiver", "direction": "out"},
                                             ]}
                tables["providers"].append(sender)
                for identity, site in replay.observations.items():
                    bindings.append(f"modelExpressions[{q(identity)}] = func(scope modelvalue.Scope) "
                                    "(modelvalue.Value, error) {\n"
                                    "return modelvalue.Project(scope, \"receiver\", "
                                    f"func(inner modelvalue.Scope) (modelvalue.Value, error) {{ "
                                    f"return modelvalue.Read(inner, {q(site)}) }})\n}}")
        source = expression_source(fixture_model, SimpleNamespace(expressions=fixture_model.elements), expressions)
        if bindings:
            source += "\nfunc init() {\n" + "\n".join(bindings) + "\n}\n"
        encoded = q(json.dumps(tables, ensure_ascii=False, sort_keys=True))
        source += "\nfunc verificationProgram() (*modelruntime.Program, error) {\n"
        source += f"return modelruntime.Load({encoded}, modelExpressions)\n}}\n"
        for index, (replay, _) in enumerate(entries):
            files[replay.case.path] = run_source(replay, source if index == 0 else "")
    return files, failures


def verification_model(root, snapshot, sysml, model, registry, cases, existing):
    """Resolve verification fixtures in a separate copy of the same model."""
    stage = snapshot / "verification"
    stage.mkdir()
    shutil.copytree(snapshot / "model", stage / "model")
    test_root = (root / "tests" / "model").resolve()
    files = set()
    for case in cases:
        if case.path in existing or case.id not in registry or not case.procedure:
            continue
        spec = registry[case.id]
        if spec.get("provider"):
            continue
        files.update((spec["fixture"], *(spec.get("fixtureDependencies") or ())))
    sources = list(sorted((stage / "model").rglob("*.sysml")))
    for filename in sorted(files):
        source = (test_root / filename).resolve()
        if not source.is_relative_to(test_root):
            raise ValueError(f"Verification fixture is outside the model-test directory: {source}")
        path = stage / "fixtures" / source.relative_to(test_root)
        path.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, path)
        sources.append(path)
    fixture_model = export_model(sysml, stage, sources, inherited=False)
    elements = [*model.elements.values(),
                *(node for key, node in fixture_model.elements.items() if key not in model.elements)]
    return Model(elements, {**model.library, **fixture_model.library}.values()), stage, sources


def verification_helpers(sysml, directory, sources, model, scope, graphs, cases, registry, existing):
    helper_names = set()
    for case in cases:
        if not case.procedure or case.path in existing or case.id not in registry:
            continue
        specification = registry[case.id]
        if specification.get("provider"):
            continue
        for step in model.members(model.elements[case.procedure]):
            if step.get("sysx:sourceLine") and step["@type"] in {"ActionUsage", "PerformActionUsage"}:
                for target in refs(step, "definition"):
                    definition = model.elements.get(target, {})
                    name = definition.get("qualifiedName")
                    if name and definition.get("@type") == "ActionDefinition" and name not in scope.actions:
                        helper_names.add(name)
    extra = []
    for name in sorted(helper_names):
        try:
            candidate = export_names(sysml, directory, sources, [name])
            inventory(model, directory, (*graphs, *candidate), SUBJECT)
        except (KeyError, ValueError):
            # The case compiler reports the missing fixture behavior at its invocation site.
            continue
        extra.extend(candidate)
    if not extra:
        return scope, graphs, ()
    combined = (*graphs, *extra)
    return inventory(model, directory, combined, SUBJECT), combined, tuple(item["subject"] for item in extra)
