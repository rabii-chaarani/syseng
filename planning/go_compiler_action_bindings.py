"""Trace modeled lifecycle routes to the Go interpreter and its loaded tables."""

from collections import defaultdict

from go_compiler_contracts import MODULE
from go_compiler_tables import ACTION_KINDS


RUNTIME_IMPORT = f"{MODULE}/src/Syseng/modelruntime"


def reachable(starts, edges):
    # Reachability here is structural. Guard feasibility requires execution evidence.
    successors = defaultdict(list)
    for edge in edges:
        successors[edge["source"]].append(edge["target"])
    pending = list(starts)
    visited = set(pending)
    while pending:
        for target in successors[pending.pop()]:
            if target not in visited:
                visited.add(target)
                pending.append(target)
    return visited


def block_sites(block, path):
    if graph := block.get("graph"):
        yield from action_sites(graph, (*path, "graph"))
    yield from statement_sites(block.get("statements") or (), (*path, "statements"))


def statement_sites(statements, path):
    for index, statement in enumerate(statements):
        fields = {"if": ("then", "else"), "block": ("body",)}.get(statement["kind"], ())
        for field in fields:
            if block := statement.get(field):
                yield from block_sites(block, (*path, index, field))


def action_sites(graph, path=()):
    nodes = graph.get("nodes") or ()
    if not nodes:
        return
    ends = set(graph.get("finals") or ()) | {node["id"] for node in nodes if node["kind"] == "end"}
    active = reachable((graph["initial"],), (edge for edge in graph.get("edges") or ()
                                            if edge["source"] not in ends))
    for index, node in enumerate(nodes):
        if node["id"] not in active or node["kind"] not in ("action", "action usage"):
            continue
        position = (*path, "nodes", index)
        yield position, node
        if not node.get("performs"):
            yield from statement_sites(node.get("body") or (), (*position, "body"))
            if block := node.get("block"):
                yield from block_sites(block, (*position, "block"))


def behavior_sites(record, field, path):
    for index, behavior in enumerate(record.get(field) or ()):
        yield from statement_sites(behavior.get("body") or (), (*path, field, index, "body"))


def machine_sites(machine):
    entries = machine.get("entryTransitions") or ()
    transitions = machine.get("transitions") or ()
    root = machine["machine"]
    vertices = machine["vertices"]
    active = reachable([entry["target"] for entry in entries] or [machine["initial"]], transitions)
    exits = {link["source"] for link in transitions}
    root_vertex = next(((index, vertex) for index, vertex in enumerate(vertices) if vertex["id"] == root), None)
    if root_vertex is None:
        raise ValueError(f"Lifecycle graph has no machine vertex {root}")
    index, vertex = root_vertex
    yield from behavior_sites(vertex, "entry", ("vertices", index))
    for index, vertex in enumerate(vertices):
        if vertex["id"] not in active:
            continue
        path = ("vertices", index)
        if vertex["id"] != root:
            yield from behavior_sites(vertex, "entry", path)
        yield from behavior_sites(vertex, "do", path)
        if vertex["id"] in exits:
            yield from behavior_sites(vertex, "exit", path)
    for index, entry in enumerate(entries):
        yield from behavior_sites(entry, "effect", ("entryTransitions", index))
    for index, link in enumerate(transitions):
        if link["source"] in active:
            yield from behavior_sites(link, "effect", ("transitions", index))


def resolve_action(name, aliases):
    visited = set()
    while name in aliases:
        if name in visited:
            raise ValueError(f"Cyclic action alias at {name}")
        visited.add(name)
        name = aliases[name]
    return name


def lifecycle_action_bindings(model, component, tables, action_locations, machine_locations):
    for root in component.behaviors:
        if root.kind == "state":
            yield from route_bindings(model, component.occurrence, root, tables,
                                      action_locations, machine_locations[root.qualified])


def route_bindings(model, occurrence, root, tables, action_locations, machine_location):
    actions = tables["actions"]
    providers = set(tables["providers"])
    site_providers = tables.get("siteProviders", {})

    def binding(identity, site, table, method):
        provider = method == "callProvider"
        return {
            "model": identity, "occurrence": list(occurrence), "route": root.usage,
            "site": site, "table": table,
            "kind": "provider-dispatch" if provider else "interpreted",
            "target": {"path": f"src/Syseng/modelruntime/{'providers' if provider else 'run'}.go",
                       "package": RUNTIME_IMPORT, "symbol": f"(*execution).{method}"},
        }

    def action_binding(scope, site, table, method):
        element = model.named(scope, ACTION_KINDS)
        return binding(element["@id"], site, table, method)

    # The root and structural site identify a binding even when several paths reach it.
    pending = [(root.qualified, machine_location, machine_sites(tables["machines"][root.qualified]))]
    visited = set()
    while pending:
        graph, table, sites = pending.pop()
        for path, node in sites:
            scope = node.get("scope")
            site = {"graph": graph, "location": list(path), "scope": scope}
            if scope:
                yield action_binding(scope, site, table, "perform")
            if scope in site_providers:
                yield action_binding(scope, site, table, "callProvider")
            for called in node.get("performs") or ():
                name = resolve_action(called, tables["aliases"])
                location = action_locations[name]
                if name in providers:
                    if not scope:
                        raise ValueError(f"Provider {name} has no modeled call site")
                    yield action_binding(name, site, location, "callProvider")
                    continue
                yield action_binding(name, site, location, "invoke")
                if name not in visited:
                    visited.add(name)
                    pending.append((name, location, action_sites(actions[name])))
