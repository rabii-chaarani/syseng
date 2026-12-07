"""Project versioned OpenSysML graph records into the standalone Go tables."""

from copy import deepcopy

from go_compiler_graphs import definitions
from go_compiler_model import lower_bound, refs


ACTION_KINDS = {"ActionDefinition", "ActionUsage", "PerformActionUsage"}
SLOT_KINDS = {"AttributeUsage", "ItemUsage", "ReferenceUsage"}


def type_name(model, key):
    element = model.elements.get(key) or model.library.get(key) or {}
    name = element.get("qualifiedName")
    if not name:
        raise ValueError(f"No qualified modeled type for {key}")
    return name


def supertypes(model, node):
    return tuple(dict.fromkeys(
        type_name(model, parent)
        for ref in refs(node, "ownedSubclassification")
        for parent in refs(model.elements[ref], "general")
    ))


def accept_type(model, transition):
    trigger = transition["trigger"]
    qualified = f"{transition['scope']}::{transition['name']}"
    node = model.named(qualified, {"TransitionUsage"})
    types = {
        type_name(model, key)
        for behavior in refs(node, "triggerAction")
        for feature in model.members(model.elements[behavior])
        if feature.get("declaredName") == trigger["payload"]
        for key in refs(feature, "definition")
    }
    if len(types) != 1:
        raise ValueError(f"Cannot resolve the accepted payload type of {qualified}")
    return types.pop()


def local_slots(model, record, declaration, owned_only=False):
    present = {feature["name"] for section in ("parameters", "attributes", "features")
               for feature in record.get(section) or ()}
    result = []
    for feature in model.members(declaration):
        name = feature.get("declaredName")
        if (not name or feature["@type"] not in SLOT_KINDS
                or not feature.get("sysx:sourceLine") or feature.get("direction") not in {None, ""}):
            continue
        if owned_only and declaration["@id"] not in refs(feature, "owner"):
            continue
        types = refs(feature, "definition")
        if not types:
            continue
        if name in present:
            if lower_bound(model, feature) == 0:
                result.append({"name": name, "optional": True})
            continue
        row = {"name": name, "scope": record["scope"], "types": [type_name(model, key) for key in types]}
        if lower_bound(model, feature) == 0:
            row["optional"] = True
        values = refs(feature, "value")
        if values:
            value, = values
            row["value"] = {"id": value}
        result.append(row)
        present.add(name)
    return tuple(result)


def missing_slots(model, record, kinds):
    declaration = model.named(record["name"], kinds)
    result = [((), "attributes", local_slots(model, record, declaration))]

    def visit(value, path):
        if isinstance(value, dict):
            if value.get("kind") == "action usage" and value.get("scope"):
                declared = [node for node in model.names.get(value["scope"], ())
                            if node["@type"] in ACTION_KINDS]
                if len(declared) == 1:
                    result.append((path, "features", local_slots(model, value, declared[0], owned_only=True)))
            for key, child in value.items():
                visit(child, (*path, key))
        if isinstance(value, list):
            for index, child in enumerate(value):
                visit(child, (*path, index))

    visit(record, ())
    return tuple((path, field, slots) for path, field, slots in result if slots)


def remove_provenance(value):
    if isinstance(value, dict):
        value.pop("span", None)
        value.pop("decl", None)
        for item in value.values():
            remove_provenance(item)
    if isinstance(value, list):
        for item in value:
            remove_provenance(item)


def component_tables(model, executable, graphs, component, extra=()):
    names = {binding.qualified for binding in component.behaviors}.union(extra)
    aliases = {}
    for binding in component.behaviors:
        if binding.kind == "action":
            definition = type_name(model, binding.definition)
            names.add(definition)
            if not executable.actions[binding.qualified].get("nodes"):
                aliases[binding.qualified] = definition
    selected = tuple(graph for graph in graphs if graph["subject"] in names)
    records = deepcopy(definitions(selected))
    actions = {name: row for (kind, name), row in records.items() if kind == "actions"}
    machines = {name: row for (kind, name), row in records.items() if kind == "states"}
    expressions = set()
    for site in executable.sites:
        record = actions.get(site.behavior) or machines.get(site.behavior)
        if record is None:
            continue
        for key in site.path:
            record = record[key]
        record["id"] = site.expression
        record.pop("text", None)
        expressions.add(site.expression)
    for machine in machines.values():
        for transition in machine.get("transitions") or ():
            trigger = transition.get("trigger", {})
            if trigger.get("kind") == "accept":
                trigger["signalType"] = accept_type(model, transition)
    for name, record in (*actions.items(), *machines.items()):
        for path, field, additional in executable.local_slots[name]:
            location = record
            for key in path:
                location = location[key]
            rows = list(location.get(field) or ())
            present = {row["name"]: row for row in rows}
            for row in additional:
                existing = present.get(row["name"])
                if existing:
                    if row.get("optional"):
                        existing["optional"] = True
                else:
                    copy = deepcopy(row)
                    rows.append(copy)
                    present[row["name"]] = copy
            location[field] = rows
            expressions.update(row["value"]["id"] for row in additional if "value" in row)
    base_types = {}
    for node in model.elements.values():
        if node.get("qualifiedName") and node["@type"] in {"ItemDefinition", "PartDefinition", "AttributeDefinition"}:
            if parents := supertypes(model, node):
                base_types[node["qualifiedName"]] = parents
    tables = {
        "actions": actions,
        "aliases": aliases,
        "machines": machines,
        "providers": sorted(set(actions).intersection(executable.provider_actions)),
        "supertypes": base_types,
        "enumerations": sorted(node["qualifiedName"] for node in model.elements.values()
                               if node["@type"] == "EnumerationDefinition" and node.get("qualifiedName")),
    }
    remove_provenance(tables)
    return tables, expressions
