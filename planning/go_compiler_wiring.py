"""Emit typed channels for each connected set of architecture endpoints."""

from collections import defaultdict

from go_compiler_contracts import Package, common_owner, identifier, modeled_field


def connection_groups(connections):
    adjacent = defaultdict(set)
    for connection in connections:
        source, target = connection.source, connection.target
        if source.definition != target.definition:
            raise ValueError(f"Incompatible modeled port types on {connection.model_id}")
        adjacent[source].add(target)
        adjacent[target].add(source)
    ordering = lambda endpoint: (endpoint.component, endpoint.port)
    visited = set()
    for start in sorted(adjacent, key=ordering):
        group, pending = [], [start]
        while pending:
            endpoint = pending.pop()
            if endpoint in visited:
                continue
            visited.add(endpoint)
            group.append(endpoint)
            pending.extend(adjacent[endpoint])
        if group:
            yield sorted(group, key=ordering)


def wiring_sources(model, catalog, connections, revision):
    groups = defaultdict(list)
    for group in connection_groups(connections):
        groups[common_owner([endpoint.component for endpoint in group])].append(group)
    for owner, connected in sorted(groups.items()):
        package = Package(owner, owner[-1].lower(), revision)
        fields, declarations, values, field_names = [], [], [], set()
        for index, group in enumerate(connected):
            definition = group[0].definition
            port_type = catalog.type(package, definition)
            names = {}
            for feature in catalog.fields(model.elements[definition]):
                field = identifier(feature["declaredName"])
                channel = f"channel{index}{field}"
                item = catalog.field_type(package, modeled_field(model, feature), feature)
                declarations.append(f"{channel} := make(chan {item})")
                names[field] = channel
            initialization = ", ".join(f"{field}: {channel}" for field, channel in names.items())
            for endpoint in group:
                port = model.elements[endpoint.port]
                declared = port.get("declaredName") or port.get("name")
                if not declared:
                    raise ValueError(f"Unnamed modeled port {endpoint.port}")
                name = identifier("_".join((*endpoint.component, declared)))
                if name in field_names:
                    raise ValueError(f"Go wiring field collision on {port['@id']}")
                field_names.add(name)
                typ = port_type + ("Peer" if endpoint.conjugated else "")
                fields.append(f"{name} {typ}")
                values.append(f"{name}: {typ}{{{initialization}}},")
        body = "\n".join(("// Connections exposes the modeled endpoint channels.",
                          "type Connections struct {", *fields, "}", "",
                          "func NewConnections() Connections {", *declarations,
                          "return Connections{", *values, "}", "}"))
        yield ("src", *owner, "connections.gen.go"), package.render(body + "\n")
