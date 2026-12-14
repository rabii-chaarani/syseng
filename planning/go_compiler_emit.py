"""Emit the Go component APIs and their model-compiled execution tables."""

from collections import Counter, defaultdict
from hashlib import sha256
import json
import re

from go_compiler_action_bindings import RUNTIME_IMPORT, lifecycle_action_bindings
from go_compiler_contracts import Catalog, MEMBER_KINDS, MODULE, Package, VALUE_IMPORT, identifier, modeled_field
from go_compiler_graphs import ancestry
from go_compiler_providers import apply_observation_bindings, provider_calls, provider_signature, provider_source
from go_compiler_tables import ACTION_KINDS, component_tables
from go_compiler_wiring import wiring_sources


def quote(value):
    return json.dumps(value, ensure_ascii=False)


def model_features(model, name, kinds):
    declaration = model.named(name, kinds)
    return {feature["declaredName"]: feature for feature in model.members(declaration)
            if feature["@type"] in MEMBER_KINDS and feature.get("declaredName")}


def pins(model, name, table, direction):
    features = model_features(model, name, ACTION_KINDS)
    for parameter in table.get("parameters") or ():
        if parameter["direction"] != direction:
            continue
        field = parameter["name"]
        if field not in features:
            raise ValueError(f"{name}: unresolved Go parameter {field}")
        yield field, features[field]


def names_in(value, field):
    if isinstance(value, dict):
        yield from value.get(field) or ()
        for child in value.values():
            yield from names_in(child, field)
    elif isinstance(value, list):
        for child in value:
            yield from names_in(child, field)


def action_entries(tables, component):
    return sorted({binding.qualified for binding in component.behaviors if binding.kind == "action"}
                  | set(names_in(tables["machines"], "performs")))


def symbol_map(names):
    short = {name: identifier(name.rsplit("::", 1)[-1]) for name in names}
    counts = Counter(short.values())
    return {name: value if counts[value] == 1 else identifier(name)
            for name, value in short.items()}


def action_source(model, catalog, package, bindings, action, action_name, symbol):
    action_definition = bindings.get(action_name, action_name)
    parameters = [
        [(name, identifier(name), catalog.field_type(package, modeled_field(model, feature), feature))
         for name, feature in pins(model, action_definition, action, direction)]
        for direction in ("in", "out")
    ]
    inputs, outputs = parameters
    lines = []
    for suffix, fields in (("Input", inputs), ("Output", outputs)):
        lines.extend((f"type {symbol}{suffix} struct {{", *(f"{go} {typ}" for _, go, typ in fields), "}"))
    lines.extend((
        f"// Run{symbol} executes {action_name}.",
        f"func Run{symbol}(ctx context.Context, program *modelruntime.Program, "
        f"input {symbol}Input, providers modelruntime.Providers) "
        f"({symbol}Output, []modelruntime.Step, error) {{",
        f"var output {symbol}Output",
        "var err error",
        "slots := modelvalue.Slots{}",
    ))
    for name, go, _ in inputs:
        lines.append(f"if slots[{quote(name)}], err = modelvalue.FromGo(input.{go}); err != nil "
                     "{ return output, nil, err }")
    lines.extend((f"result, err := program.Run(ctx, {quote(action_name)}, slots, providers)",
                  "if err != nil { return output, result.Trace, err }"))
    for name, go, typ in outputs:
        lines.append(f"if output.{go}, err = modelvalue.ToGo[{typ}](result.Slots[{quote(name)}], "
                     "contractValue); err != nil { return output, result.Trace, err }")
    lines.extend(("return output, result.Trace, nil", "}"))
    return "\n".join(lines) + "\n"


def machine_source(catalog, package, machine, symbol):
    name = machine["name"]
    lines = [
        f"type {symbol} struct {{ instance *modelruntime.Instance }}",
        f"// New{symbol} binds one instance of {name}.",
        f"func New{symbol}(program *modelruntime.Program, slots modelvalue.Slots, "
        f"providers modelruntime.Providers) (*{symbol}, error) {{",
        f"instance, err := program.NewMachine({quote(name)}, slots, providers)",
        "if err != nil { return nil, err }",
        f"return &{symbol}{{instance: instance}}, nil",
        "}",
        f"func (lifecycle *{symbol}) Start(ctx context.Context) (modelruntime.Snapshot, error) {{",
        "return lifecycle.instance.Start(ctx)",
        "}",
        f"func (lifecycle *{symbol}) Snapshot() modelruntime.Snapshot {{",
        "return lifecycle.instance.Snapshot()",
        "}",
    ]
    signals = {transition["trigger"]["signalType"] for transition in machine.get("transitions") or ()
               if transition.get("trigger", {}).get("kind") == "accept"}
    for signal, method in sorted(symbol_map(signals).items()):
        typ = catalog.type(package, catalog.named_key(signal))
        lines.extend((
            f"func (lifecycle *{symbol}) Send{method}(ctx context.Context, event {typ}) "
            "(modelruntime.Snapshot, error) {",
            "payload, err := modelvalue.FromGo(event)",
            "if err != nil { return lifecycle.instance.Snapshot(), err }",
            f"return lifecycle.instance.Send(ctx, modelruntime.Event{{Type: {quote(signal)}, Payload: payload}})",
            "}",
        ))
    return "\n".join(lines) + "\n"


def action_entrypoint(symbol):
    return f"""type {symbol}Input = workflow.{symbol}Input
type {symbol}Output = workflow.{symbol}Output

func Run{symbol}(ctx context.Context, input {symbol}Input, providers modelruntime.Providers,
    sites ...modelruntime.ObservationSites) ({symbol}Output, []modelruntime.Step, error) {{
    program, err := boundProgram(sites)
    if err != nil {{ return {symbol}Output{{}}, nil, err }}
    return workflow.Run{symbol}(ctx, program, input, providers)
}}"""


def machine_entrypoint(symbol):
    return f"""type {symbol} = lifecycle.{symbol}

func New{symbol}(slots modelvalue.Slots, providers modelruntime.Providers,
    sites ...modelruntime.ObservationSites) (*{symbol}, error) {{
    program, err := boundProgram(sites)
    if err != nil {{ return nil, err }}
    return lifecycle.New{symbol}(program, slots, providers)
}}"""


def contract_factory(model, catalog, package, component):
    lines = ["func contractValue(name string) any {", "switch name {"]
    for key, owners in sorted(catalog.users.items()):
        if key not in catalog.symbols or component.path not in owners:
            continue
        node = catalog.nodes[key]
        if node.get("isAbstract") or node["@type"] in {"EnumerationDefinition", "PortDefinition"}:
            continue
        name = node["qualifiedName"]
        typ = catalog.type(package, key)
        lines.extend((f"case {quote(name)}:", f"return {typ}{{}}"))
    lines.extend(("}", "return nil", "}"))
    return "\n".join(lines)


def filenames(kind, labels):
    stems = {key: re.sub(r"(?<=[a-z0-9])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])",
                         "_", identifier(label)).lower() for key, label in labels.items()}
    counts = Counter(stems.values())
    return {
        key: f"{kind}_{stem}.gen.go" if counts[stem] == 1
        else f"{kind}_{stem}_{sha256(key.encode()).hexdigest()[:8]}.gen.go"
        for key, stem in stems.items()
    }


def table_json(value, depth=0):
    """Keep short table entries together and indent larger records."""
    flat = json.dumps(value, ensure_ascii=False, sort_keys=True)
    indent = "  " * depth
    if not value or not isinstance(value, (list, dict)) or len(indent + flat) <= 100:
        return flat
    if isinstance(value, dict):
        start, end = "{", "}"
        rows = (f"{quote(key)}: {table_json(item, depth + 1)}" for key, item in sorted(value.items()))
    else:
        start, end = "[", "]"
        rows = (table_json(item, depth + 1) for item in value)
    padding = indent + "  "
    return f"{start}\n{padding}" + (",\n" + padding).join(rows) + f"\n{indent}{end}"


def table_literal(value):
    return "`" + table_json(value).replace("`", "` + \"`\" + `") + "`"


def table_object(entries):
    """Assemble references to the JSON records as a Go string constant."""
    fragments = []
    for key, value in entries:
        prefix = "," if fragments else "{"
        fragments.append(f"{quote(prefix + quote(key) + ':')} + {value}")
    return " +\n".join((*fragments, quote("}"))) if fragments else quote("{}")


def expression_groups(model, declarations, graphs):
    scopes = {"ActionDefinition", "StateDefinition", "CalculationDefinition", "CalculationUsage", "Package"}
    groups = defaultdict(list)
    for identity, source in declarations.items():
        scope = next((element["qualifiedName"] for element in ancestry(model, model.elements[identity])
                      if element.get("qualifiedName")
                      and (element["@type"] in scopes or element["qualifiedName"] in graphs)), "Shared")
        groups[scope].append((identity, source))
    return groups


def component_sources(model, catalog, executable, component, tables, roots, revision, action_bindings):
    from go_compiler_expressions import expression_declarations

    imports = {"context": "context", "sync": "sync", "modelvalue": VALUE_IMPORT, "modelruntime": RUNTIME_IMPORT}

    def package(*aliases, location=()):
        owner = (*component.path, *location)
        result = Package(owner, owner[-1].lower(), revision)
        for alias in aliases:
            result.use(alias, imports[alias])
        return result

    def component_import(*parts):
        return "/".join((MODULE, "src", *component.path, *parts))

    sources, trace = {}, []

    def emit(filename, output, *parts):
        path = ("src", *output.owner, filename)
        if path in sources:
            raise ValueError(f"Generated file name collision at {'/'.join(path)}")
        sources[path] = output.render("\n\n".join(part for part in parts if part) + "\n")
        return path

    def link(identity, symbol, kind, path, **details):
        trace.append({"model": identity, "symbol": symbol, "kind": kind, "occurrence": component.occurrence,
                      "path": "/".join(path), **details})

    program = package("sync", "modelruntime")
    api = package("modelruntime")
    entrypoints = []
    actions, machines = tables["actions"], tables["machines"]
    action_symbols = symbol_map(action_entries(tables, component))
    if actions:
        program.use("workflow", component_import("workflow"))
    if action_symbols:
        api.use("workflow", component_import("workflow"))
        api.use("context", "context")
    action_files = filenames("workflow", action_symbols)
    action_files.update(filenames("action", {name: name.rsplit("::", 1)[-1]
                                             for name in actions.keys() - action_symbols.keys()}))
    action_tables, action_locations = {}, {}
    for name, action in sorted(actions.items()):
        filename = action_files[name]
        constant = "Table" + identifier(filename.removesuffix(".gen.go"))
        action_tables[name] = f"workflow.{constant}"
        element = model.named(name, ACTION_KINDS)
        declaration = f"const {constant} = {table_literal(action)}"
        if name in action_symbols:
            output = package("context", "modelruntime", "modelvalue", location=("workflow",))
            symbol = action_symbols[name]
            definition = tables["aliases"].get(name, name)
            source = action_source(model, catalog, output, tables["aliases"], actions[definition], name, symbol)
            path = emit(filename, output, declaration, source)
            entrypoints.append(action_entrypoint(symbol))
            link(element["@id"], "Run" + symbol, "action", path)
        else:
            path = emit(filename, package(location=("workflow",)), declaration)
            link(element["@id"], constant, "action", path, entry=name)
        action_locations[name] = {"path": "/".join(path), "symbol": constant}

    labels, usages = {}, {}
    for binding in component.behaviors:
        if binding.kind == "state":
            owner = model.elements[binding.invocation[-1] if binding.invocation else binding.usage]
            labels[binding.qualified] = identifier(owner.get("declaredName") or owner["name"])
            usages[binding.qualified] = binding.usage
    machine_files = filenames("lifecycle", {name: labels.get(name, name.rsplit("::", 1)[-1]) for name in machines})
    counts = Counter(labels.values())
    machine_tables, machine_locations = {}, {}
    if machines:
        program.use("lifecycle", component_import("lifecycle"))
    if labels:
        api.use("lifecycle", component_import("lifecycle"))
        api.use("modelvalue", VALUE_IMPORT)
    for name, machine in sorted(machines.items()):
        filename = machine_files[name]
        constant = "Table" + identifier(filename.removesuffix(".gen.go"))
        machine_tables[name] = f"lifecycle.{constant}"
        declaration = f"const {constant} = {table_literal(machine)}"
        if name in labels:
            output = package("context", "modelruntime", "modelvalue", location=("lifecycle",))
            symbol = labels[name] if counts[labels[name]] == 1 else identifier(name)
            path = emit(filename, output, declaration, machine_source(catalog, output, machine, symbol))
            entrypoints.append(machine_entrypoint(symbol))
            link(usages[name], "New" + symbol, "lifecycle", path)
        else:
            path = emit(filename, package(location=("lifecycle",)), declaration)
        machine_locations[name] = {"path": "/".join(path), "symbol": constant}
        for transition in machine.get("transitions") or ():
            qualified = f"{transition['scope']}::{transition['name']}"
            element = model.named(qualified, {"TransitionUsage"})
            link(element["@id"], constant, "transition", path, entry=qualified)

    expressions, functions, symbols = expression_declarations(model, executable, roots, table_name="Table")
    expression_location = ("internal", "expressions")
    program.use("expressions", component_import(*expression_location))
    emit("table.gen.go", package("modelvalue", location=expression_location), expressions)
    groups = expression_groups(model, functions, actions.keys() | machines.keys())
    expression_files = filenames("expressions", {scope: scope.rsplit("::", 1)[-1] for scope in groups})
    for scope, declarations in sorted(groups.items()):
        filename = expression_files[scope]
        path = emit(filename, package("modelvalue", location=expression_location),
                    f"// Compiled expressions for {scope}.", *(source for _, source in declarations))
        for identity, _ in declarations:
            if identity in roots:
                link(identity, symbols[identity], "expression", path, entry=identity)

    calls = provider_calls(tables)
    if calls:
        api.use("workflow", component_import("workflow"))
        api.use("context", "context")
        providers = package("context", "modelruntime", "modelvalue", location=("workflow",))
        emit("provider_bindings.gen.go", providers, provider_source(model, catalog, providers, tables, calls))
        for site, _ in calls:
            symbol = identifier(site)
            entrypoints.append(f"""type {symbol}ProviderInput = workflow.{symbol}ProviderInput
type {symbol}ProviderOutput = workflow.{symbol}ProviderOutput

{provider_signature(symbol)} {{
    return workflow.Bind{symbol}Provider(callback)
}}""")
    if action_symbols or calls:
        contracts = package(location=("workflow",))
        emit("contract_values.gen.go", contracts, contract_factory(model, catalog, contracts, component))
    if entrypoints:
        emit("behavior_api.gen.go", api, *entrypoints)
    references = {"actions": action_tables, "machines": machine_tables}
    behavior_tables = table_object(
        (key, table_object(references[key].items()) if key in references else table_literal(value))
        for key, value in sorted(tables.items())
    )
    emit("behavior_program.gen.go", program, f"const behaviorTables = {behavior_tables}",
         "var behaviorProgram = sync.OnceValues(func() (*modelruntime.Program, error) {\n"
         "\treturn modelruntime.Load(behaviorTables, expressions.Table)\n})",
         "func boundProgram(sites []modelruntime.ObservationSites) (*modelruntime.Program, error) {\n"
         "\tif len(sites) == 0 { return behaviorProgram() }\n"
         "\treturn modelruntime.LoadWithObservations(behaviorTables, expressions.Table, sites...)\n}")
    if action_bindings is not None:
        action_bindings.extend(lifecycle_action_bindings(model, component, tables, action_locations, machine_locations))
    return sources, trace


def generate(model, executable, graphs, revision, bindings=(), *, action_bindings=None):
    by_component = {
        component.path: component_tables(model, executable, graphs, component)
        for component in executable.architecture if component.behaviors
    }
    apply_observation_bindings(model, executable.connections, by_component, bindings)
    catalog = Catalog(model, executable.architecture,
                      {path: table for path, (table, _) in by_component.items()},
                      executable.connections)
    outputs = dict(catalog.render(revision))
    outputs.update(wiring_sources(model, catalog, executable.connections, revision))
    occurrences = {component.path: component.occurrence for component in executable.architecture}
    trace = [{
        "model": key, "occurrence": occurrences[catalog.owners[key]],
        "path": "/".join(("src", *catalog.owners[key], "contracts", "types.gen.go")),
        "symbol": symbol, "kind": "contract",
    } for key, symbol in sorted(catalog.symbols.items())]
    for component in executable.architecture:
        if component.path not in by_component:
            continue
        table, roots = by_component[component.path]
        sources, symbols = component_sources(model, catalog, executable, component, table, roots, revision,
                                             action_bindings)
        if collision := outputs.keys() & sources.keys():
            raise ValueError(f"Generated file name collision at {'/'.join(min(collision))}")
        outputs.update(sources)
        trace.extend(symbols)
    return outputs, trace
