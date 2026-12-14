"""Account for the native executable surface before emitting Go."""

from dataclasses import dataclass

from go_compiler_graphs import definitions, resolve_expressions
from go_compiler_model import discover, package_values, resolve_connections, refs
from go_compiler_tables import ACTION_KINDS, missing_slots


EXPRESSION_KINDS = {
    "ConstructorExpression", "Expression", "FeatureChainExpression", "FeatureReferenceExpression",
    "IndexExpression", "InvocationExpression", "LiteralBoolean", "LiteralInteger", "LiteralString",
    "NullExpression", "OperatorExpression",
}
GRAPH_KINDS = {
    "actionDef", "actionUsage", "performActionUsage", "stateDef", "stateUsage",
    "start", "end", "decision", "merge", "action usage", "block", "assign", "if",
    "state", "accept", "change",
}


@dataclass(frozen=True)
class ExecutableModel:
    architecture: tuple
    connections: tuple
    actions: dict
    machines: dict
    sites: tuple
    expressions: dict
    calculations: dict
    library_functions: dict
    provider_actions: tuple
    local_slots: dict


def check_graph(graph, behavior):
    if isinstance(graph, list):
        for row in graph:
            check_graph(row, behavior)
    if not isinstance(graph, dict):
        return
    kind = graph.get("kind")
    if kind and kind not in GRAPH_KINDS:
        raise ValueError(f"{behavior}: unsupported OpenSysML graph construct {kind!r}")
    for key, value in graph.items():
        if key in {"error", "refusal", "unsupported"} and value:
            raise ValueError(f"{behavior}: OpenSysML {key}: {value}")
        check_graph(value, behavior)


def expression_inventory(model, sites, extra_roots=()):
    expressions, calculations, library = {}, {}, {}

    def visit(expression):
        if expression in expressions:
            return
        node = model.elements[expression]
        kind = node["@type"]
        if kind not in EXPRESSION_KINDS:
            raise ValueError(f"{expression}: unsupported OpenSysML expression {kind!r}")
        expressions[expression] = node
        for child in refs(node, "argument"):
            visit(child)
        for child in refs(node, "ownedMember") + refs(node, "result"):
            entry = model.elements.get(child, {})
            child_kind = entry.get("@type", "")
            if child_kind.endswith("Expression") or child_kind.startswith("Literal"):
                visit(child)
        if kind == "ConstructorExpression":
            instantiated, = refs(node, "instantiatedType")
            supplied = {model.elements[arg].get("sysx:argumentName") for arg in refs(node, "argument")}
            for member in model.members(model.elements[instantiated]):
                if member.get("declaredName") not in supplied:
                    for value in refs(member, "value"):
                        visit(value)
        if kind == "FeatureReferenceExpression":
            for referent in refs(node, "referent"):
                value, fields = package_values(model, referent)
                if value:
                    visit(value)
                if fields is not None:
                    for field in fields.values():
                        visit(field)
        if kind in {"InvocationExpression", "OperatorExpression"}:
            for key in refs(node, "function"):
                if key in model.library:
                    library[key] = model.library[key]
                elif key in model.elements:
                    calculation(key)
                else:
                    raise ValueError(f"{expression}: unresolved function {key}")
            if kind == "InvocationExpression" and not refs(node, "function"):
                raise ValueError(f"{expression}: unresolved invocation")

    def calculation(key):
        if key in calculations:
            return
        definition = model.elements[key]
        if definition["@type"] not in {"CalculationDefinition", "CalculationUsage"}:
            raise ValueError(f"{key}: unresolved calculation implementation")
        calculations[key] = definition
        for member in model.members(definition):
            for value in refs(member, "value"):
                visit(value)

    for site in sites:
        visit(site.expression)
    for root in extra_roots:
        visit(root)
    return expressions, calculations, library


def inventory(model, directory, graphs, subject):
    architecture = tuple(discover(model, subject))
    connections = resolve_connections(model, architecture)
    actions, machines = {}, {}
    for (kind, name), graph in definitions(graphs).items():
        check_graph(graph, name)
        (actions if kind == "actions" else machines)[name] = graph
    for component in architecture:
        for binding in component.behaviors:
            group = actions if binding.kind == "action" else machines
            if binding.qualified not in group:
                raise ValueError(f"{'/'.join(component.path)}: missing graph for {binding.qualified}")
    sites = resolve_expressions(model, directory, graphs)
    supplements = {name: missing_slots(model, graph, ACTION_KINDS) for name, graph in actions.items()}
    supplements.update((name, missing_slots(model, graph, {"ExhibitStateUsage", "StateUsage", "StateDefinition"}))
                       for name, graph in machines.items())
    expressions, calculations, library = expression_inventory(
        model, sites, (row["value"]["id"] for locations in supplements.values()
                       for _, _, rows in locations for row in rows if "value" in row),
    )
    provider_actions = tuple(sorted(name for name, action in actions.items()
                                    if action["kind"] == "actionDef" and not action.get("nodes")))
    for name in provider_actions:
        if not actions[name].get("parameters"):
            raise ValueError(f"{name}: bodyless action has no provider signature")
    return ExecutableModel(architecture, connections, actions, machines, sites,
                           expressions, calculations, library, provider_actions, supplements)
