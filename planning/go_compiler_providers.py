"""Expose typed Go bindings for provider calls in the compiled model."""

import json

from go_compiler_contracts import MEMBER_KINDS, identifier, modeled_field
from go_compiler_tables import type_name


def apply_observation_bindings(model, connections, components, bindings):
    wired = {endpoint.definition for link in connections for endpoint in (link.source, link.target)}

    def sites(value, scope):
        if isinstance(value, dict):
            if value.get("scope") == scope and value.get("kind") == "action usage":
                yield value
            for child in value.values():
                yield from sites(child, scope)
        elif isinstance(value, list):
            for child in value:
                yield from sites(child, scope)

    for binding in bindings:
        name = binding["site"]
        port = model.named(binding["port"], {"PortDefinition"})
        if port["@id"] not in wired:
            raise ValueError(f"{name}: observation provider has no architecture connection")
        result = [feature for feature in model.members(port)
                  if feature.get("declaredName") == binding["receipt"] and feature.get("direction") == "out"]
        if len(result) != 1:
            raise ValueError(f"{name}: unresolved typed provider receipt")
        receipt = model.elements[modeled_field(model, result[0])]
        receipt_fields = {field["declaredName"]: field for field in model.members(receipt)
                          if field["@type"] in MEMBER_KINDS and field.get("declaredName")}
        uses = [(tables, node) for tables, _ in components.values() for node in sites(tables, name)]
        if len(uses) != 1:
            raise ValueError(f"{name}: expected one architecture occurrence for the observation binding")
        tables, node = uses[0]
        outputs = {feature["name"]: feature for feature in node.get("features") or ()
                   if feature.get("direction") == "out"}
        for output, receipt_field in binding["observes"].items():
            if output not in outputs or receipt_field not in receipt_fields:
                raise ValueError(f"{name}: unresolved provider observation {output}")
            expected = type_name(model, modeled_field(model, receipt_fields[receipt_field]))
            if outputs[output].get("types") != [expected]:
                raise ValueError(f"{name}: provider observation {output} has a different type")
        required = tables.setdefault("siteProviders", {})
        if name in required:
            raise ValueError(f"{name}: repeated observation binding")
        required[name] = sorted(binding["observes"])


def provider_calls(tables):
    names = set(tables["providers"])

    def visit(node):
        if isinstance(node, dict):
            for provider in set(node.get("performs") or ()).intersection(names):
                if not node.get("scope"):
                    raise ValueError(f"Provider {provider} has no resolved call site")
                yield node["scope"], provider
            for child in node.values():
                yield from visit(child)
        if isinstance(node, list):
            for child in node:
                yield from visit(child)

    return sorted(set(visit(tables)))


def provider_signature(symbol):
    return (f"func Bind{symbol}Provider(callback func(context.Context, {symbol}ProviderInput) "
            f"({symbol}ProviderOutput, error)) (string, modelruntime.Provider)")


def provider_source(model, catalog, package, tables, calls):
    blocks = []
    for site, provider in calls:
        symbol = identifier(site)
        declaration = model.named(provider, {"ActionDefinition"})
        fields = {feature["declaredName"]: feature for feature in model.members(declaration)
                  if feature["@type"] in MEMBER_KINDS and feature.get("declaredName")}
        pins = []
        for parameter in tables["actions"][provider].get("parameters") or ():
            name = parameter["name"]
            feature = fields[name]
            typ = catalog.field_type(package, modeled_field(model, feature), feature)
            pins.append((name, identifier(name), typ, parameter["direction"]))
        lines = []
        for direction, suffix in (("in", "Input"), ("out", "Output")):
            lines.append(f"type {symbol}Provider{suffix} struct {{")
            lines.extend(f"{go} {typ}" for _, go, typ, kind in pins if kind == direction)
            lines.append("}")
        lines.extend((
            f"// Bind{symbol}Provider connects the typed provider at {site}.",
            f"{provider_signature(symbol)} {{",
            f"if callback == nil {{ return {json.dumps(site)}, nil }}",
            f"return {json.dumps(site)}, func(ctx context.Context, slots modelvalue.Slots) (modelvalue.Slots, error) {{",
            f"var input {symbol}ProviderInput",
            "var err error",
        ))
        for name, go, typ, kind in pins:
            if kind == "in":
                lines.append(f"if input.{go}, err = modelvalue.ToGo[{typ}](slots[{json.dumps(name)}], contractValue); "
                             "err != nil { return nil, err }")
        lines.extend(("output, err := callback(ctx, input)", "if err != nil { return nil, err }",
                      "result := modelvalue.Slots{}"))
        for name, go, _, kind in pins:
            if kind == "out":
                lines.append(f"if result[{json.dumps(name)}], err = modelvalue.FromGo(output.{go}); err != nil "
                             "{ return nil, err }")
        lines.extend(("return result, nil", "}", "}"))
        blocks.append("\n".join(lines))
    return "\n\n".join(blocks)
