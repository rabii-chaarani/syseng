"""Compile resolved expression elements into Go functions."""

import json

from go_compiler_model import effective_ids, package_values, refs


BUILTINS = {
    "BaseFunctions::'!='": "!=",
    "BaseFunctions::','": ",",
    "BaseFunctions::'=='": "==",
    "BaseFunctions::as": "as",
    "BaseFunctions::istype": "istype",
    "ControlFunctions::and": "and",
    "ControlFunctions::collect": "collect",
    "ControlFunctions::exists": "exists",
    "ControlFunctions::forAll": "forAll",
    "ControlFunctions::if": "if",
    "ControlFunctions::or": "or",
    "ControlFunctions::select": "select",
    "DataFunctions::'+'": "+",
    "DataFunctions::'-'": "-",
    "DataFunctions::'<'": "<",
    "DataFunctions::'<='": "<=",
    "DataFunctions::'>'": ">",
    "DataFunctions::not": "not",
    "SequenceFunctions::includes": "includes",
    "SequenceFunctions::isEmpty": "isEmpty",
    "SequenceFunctions::notEmpty": "notEmpty",
    "SequenceFunctions::size": "size",
}
COLLECTIONS = {"collect", "exists", "forAll", "select"}
COUNTS = {
    "==": {2}, "!=": {2}, "+": {2}, "-": {1, 2}, "<": {2}, "<=": {2}, ">": {2},
    "and": {2}, "or": {2}, "if": {3}, "not": {1}, "size": {1},
    "isEmpty": {1}, "notEmpty": {1}, "includes": {2},
}
FEATURES = {"AttributeUsage", "Feature", "ItemUsage", "PartUsage", "ReferenceUsage"}
LITERALS = {"LiteralBoolean": bool, "LiteralInteger": int, "LiteralString": str}


def quoted(value):
    return json.dumps(value, ensure_ascii=False)


def one(values, location):
    if len(values) != 1:
        raise ValueError(f"{location}: expected one resolved reference, found {len(values)}")
    return values[0]


def apply(name, *args):
    return f"modelvalue.{name}({', '.join(('scope', *args))})"


class Compiler:
    def __init__(self, model):
        self.model = model
        self.expressions = {}
        self.calculations = {}
        self.constants = {}
        self.bodies = {}
        self.descendants = None
        self.type_fields = {}

    def element(self, identity):
        result = self.model.elements.get(identity) or self.model.library.get(identity)
        if not result:
            raise ValueError(f"unresolved element {identity}")
        return result

    def member_ids(self, node):
        return tuple(key for key in refs(node, "ownedMember") if key in self.model.elements)

    def declared_name(self, identity):
        node = self.element(identity)
        name = node.get("declaredName") or node.get("name")
        if not name and identity in self.model.library and node.get("qualifiedName"):
            name = node["qualifiedName"].rsplit("::", 1)[-1].strip("'")
        if not name:
            raise ValueError(f"{identity}: resolved element has no declared name")
        return name

    def qualified_name(self, identity):
        name = self.element(identity).get("qualifiedName")
        if not name:
            raise ValueError(f"{identity}: resolved element has no qualified name")
        return name

    def parents(self, node):
        for relation in refs(node, "ownedSubclassification"):
            yield one(refs(self.element(relation), "general"), relation)

    def fields(self, identity):
        if identity in self.type_fields:
            return self.type_fields[identity]
        fields = {}
        for parent in self.parents(self.element(identity)):
            if parent not in self.model.elements:
                continue
            for name, members in self.fields(parent):
                fields.setdefault(name, set()).update(members)
        for member in self.member_ids(self.element(identity)):
            element = self.element(member)
            name = element.get("declaredName") or element.get("name")
            if element["@type"] not in FEATURES or not name:
                continue
            candidates = fields.setdefault(name, set())
            candidates.difference_update(effective_ids(self.model, member))
            candidates.add(member)
        result = tuple((name, tuple(sorted(candidates))) for name, candidates in fields.items())
        self.type_fields[identity] = result
        return result

    def target_features(self, node):
        if references := refs(node, "targetFeature"):
            return (one(references, node["@id"]),)
        names = node.get("sysx:mappingValues", {}).get("targetFeature") or []
        name = one(names, f"{node['@id']} member mapping")
        if not isinstance(name, str):
            raise ValueError(f"{node['@id']}: invalid member mapping")
        base = one(refs(node, "argument"), node["@id"])
        types = self.expression_types(self.element(base))
        if not types:
            raise ValueError(f"{node['@id']}: no resolved receiver type for member {name}")
        return tuple(one(dict(self.fields(typ)).get(name, ()), f"{typ} member {name}") for typ in types)

    def expression_types(self, node):
        kind = node["@type"]
        identity = node["@id"]
        args = refs(node, "argument")
        if kind == "NullExpression":
            return ()
        if kind == "Expression":
            return self.expression_types(self.element(one(refs(node, "sysx:resultExpression"), identity)))
        if kind == "FeatureReferenceExpression":
            target = self.element(one(refs(node, "referent"), identity))
            if target["@type"].endswith("Expression"):
                return self.expression_types(target)
            return (one(refs(target, "definition") or refs(target, "type"), target["@id"]),)
        if kind == "FeatureChainExpression":
            members = (self.element(key) for key in self.target_features(node))
            return tuple(one(refs(member, "definition") or refs(member, "type"), member["@id"])
                         for member in members)
        if kind == "ConstructorExpression":
            return (one(refs(node, "instantiatedType"), identity),)
        if kind == "IndexExpression":
            return self.expression_types(self.element(args[0]))
        if kind in {"InvocationExpression", "OperatorExpression"}:
            function = one(refs(node, "function"), identity)
            if function in self.model.library:
                operation = BUILTINS.get(self.qualified_name(function))
                if operation == "as":
                    return (one(refs(node, "sysx:typeArgument"), identity),)
                if operation in {",", "if"}:
                    operands = args[1:] if operation == "if" else args
                    return tuple(dict.fromkeys(typ for arg in operands
                                               for typ in self.expression_types(self.element(arg))))
                if operation == "select":
                    return self.expression_types(self.element(args[0]))
                if operation == "collect":
                    return self.expression_types(self.element(args[1]))
            else:
                output = self.calculate_members(function, "out")
                member = self.element(one(output, function))
                return (one(refs(member, "definition") or refs(member, "type"), member["@id"]),)
        raise ValueError(f"{identity}: no resolved receiver type for {kind}")

    def accepted_types(self, identity):
        if self.descendants is None:
            self.descendants = {}
            for key, node in self.model.elements.items():
                for parent in self.parents(node):
                    self.descendants.setdefault(parent, []).append(key)
        pending, seen = [identity], set()
        while pending:
            key = pending.pop()
            if key not in seen:
                seen.add(key)
                pending.extend(self.descendants.get(key, ()))
        return [self.qualified_name(key) for key in sorted(seen)]

    def binding(self, name, identity):
        return f"{{Name: {quoted(name)}, Expr: {self.expression(identity)}}}"

    def default_binding(self, identity):
        value = one(refs(self.element(identity), "value"), identity)
        return self.binding(self.declared_name(identity), value)

    def bind_arguments(self, node, names):
        supplied = {}
        for arg in refs(node, "argument"):
            name = self.element(arg).get("sysx:argumentName")
            if name is None:
                name = next((candidate for candidate in names if candidate not in supplied), None)
            if name not in names or name in supplied:
                raise ValueError(f"{node['@id']}: unresolved or repeated argument {name!r}")
            supplied[name] = arg
        return supplied

    def argument_bindings(self, supplied):
        bindings = ", ".join(self.binding(name, key) for name, key in supplied.items())
        return f"[]modelvalue.Binding{{{bindings}}}"

    def construct(self, node):
        identity = node["@id"]
        typ = one(refs(node, "instantiatedType"), identity)
        fields = {name: one(members, f"{typ} member {name}") for name, members in self.fields(typ)}
        supplied = self.bind_arguments(node, fields)
        return self.construct_from(typ, fields, supplied)

    def construct_from(self, typ, fields, supplied):
        defaults = [self.default_binding(member) for name, member in fields.items()
                    if name not in supplied and refs(self.element(member), "value")]
        return apply("Construct", quoted(self.qualified_name(typ)),
                     self.argument_bindings(supplied),
                     "[]modelvalue.Binding{" + ", ".join(defaults) + "}")

    def calculate_members(self, identity, direction):
        return tuple(member for member in self.member_ids(self.element(identity))
                     if self.element(member)["@type"] in FEATURES
                     and self.element(member).get("direction") == direction)

    def calculation(self, identity):
        if identity in self.calculations:
            return self.calculations[identity]
        definition = self.element(identity)
        if definition["@type"] not in {"CalculationDefinition", "CalculationUsage"}:
            raise ValueError(f"{identity}: unsupported called element {definition['@type']}")
        name = f"modelCalc{len(self.calculations)}"
        self.calculations[identity] = name
        outputs = self.calculate_members(identity, "out")
        if outputs:
            result_member = one(outputs, identity)
            result = one(refs(self.element(result_member), "value"), result_member)
        else:
            result = one(refs(definition, "sysx:resultExpression"), identity)
        members = self.calculate_members(identity, "in") + self.calculate_members(identity, None)
        defaults = [self.default_binding(member) for member in members if refs(self.element(member), "value")]
        call = apply("Calculate", "args",
                     "[]modelvalue.Binding{" + ", ".join(defaults) + "}",
                     self.expression(result))
        self.bodies[identity] = (f"func {name}(scope modelvalue.Scope, args []modelvalue.Binding) "
                                 f"(modelvalue.Value, error) {{\n\treturn {call}\n}}")
        return name

    def function_call(self, node):
        identity = node["@id"]
        args = refs(node, "argument")
        function = one(refs(node, "function"), identity)
        if function not in self.model.library:
            parameters = {self.declared_name(key): key for key in self.calculate_members(function, "in")}
            supplied = self.bind_arguments(node, parameters)
            missing = [name for name, param in parameters.items()
                       if name not in supplied and not refs(self.element(param), "value")]
            if missing:
                raise ValueError(f"{identity}: missing calculation arguments {', '.join(missing)}")
            name = self.calculation(function)
            return f"{name}(scope, {self.argument_bindings(supplied)})"

        qualified = self.qualified_name(function)
        operation = BUILTINS.get(qualified)
        if not operation:
            raise ValueError(f"{identity}: unsupported standard function {qualified}")
        if operation in COLLECTIONS:
            if len(args) != 2:
                raise ValueError(f"{identity}: {operation} requires a receiver and an expression body")
            base, wrapper = args
            body = self.element(one(refs(self.element(wrapper), "referent"), wrapper))
            parameter = one(refs(body, "sysx:bodyParameter"), body["@id"])
            return apply("Collect", quoted(operation), quoted(self.declared_name(parameter)),
                         self.expression(base), self.expression(body["@id"]))
        if operation in {"as", "istype"}:
            target = one(refs(node, "sysx:typeArgument"), identity)
            accepted = ", ".join(quoted(typ) for typ in self.accepted_types(target))
            return apply("CheckType", str(operation == "as").lower(), f"[]string{{{accepted}}}",
                         self.expression(one(args, identity)))
        if ((operation == "," and len(args) < 2)
                or (operation in COUNTS and len(args) not in COUNTS[operation])):
            raise ValueError(f"{identity}: invalid argument count for {qualified}")
        return apply("Apply", quoted(operation), *(self.expression(arg) for arg in args))

    def expression(self, identity):
        if identity in self.expressions:
            return self.expressions[identity]
        node = self.element(identity)
        name = f"modelExpr{len(self.expressions)}"
        self.expressions[identity] = name
        body = self.compile_expression(node)
        self.bodies[identity] = (f"func {name}(scope modelvalue.Scope) (modelvalue.Value, error) "
                                 f"{{\n\treturn {body}\n}}")
        return name

    def compile_expression(self, node):
        kind = node["@type"]
        identity = node["@id"]
        if kind == "NullExpression":
            return "nil, nil"
        if kind in LITERALS:
            value = node.get("value")
            if type(value) is not LITERALS[kind]:
                raise ValueError(f"{identity}: invalid typed literal")
            if kind == "LiteralInteger":
                if not -(1 << 63) <= value < (1 << 63):
                    raise ValueError(f"{identity}: Integer literal is outside the Go int64 range")
                return f"int64({value}), nil"
            return f"{quoted(value)}, nil"
        if kind == "Expression":
            result = one(refs(node, "sysx:resultExpression"), identity)
            return f"{self.expression(result)}(scope)"
        if kind == "FeatureReferenceExpression":
            target = one(refs(node, "referent"), identity)
            target_kind = self.element(target)["@type"]
            if target_kind == "EnumerationUsage":
                return f"{quoted(self.declared_name(target))}, nil"
            if target_kind.endswith("Expression"):
                return f"{self.expression(target)}(scope)"
            if target_kind not in FEATURES | {"ActionUsage", "PerformActionUsage"}:
                raise ValueError(f"{identity}: unsupported reference to {target_kind}")
            value, fields = package_values(self.model, target)
            if value or fields is not None:
                if target not in self.constants:
                    constant = f"modelConstant{len(self.constants)}"
                    self.constants[target] = constant
                    if value:
                        source = self.expression(value)
                    else:
                        typ = one(refs(self.element(target), "definition"), target)
                        members = {name: one(ids, f"{typ} member {name}") for name, ids in self.fields(typ)}
                        source = ("func(scope modelvalue.Scope) (modelvalue.Value, error) {\n\treturn "
                                  + self.construct_from(typ, members, fields) + "\n}")
                    self.bodies[target] = f"var {constant} = modelvalue.Constant({source})"
                return f"{self.constants[target]}(scope)"
            return apply("Read", quoted(self.declared_name(target)))
        if kind == "FeatureChainExpression":
            base = one(refs(node, "argument"), identity)
            field = self.declared_name(self.target_features(node)[0])
            return apply("Project", quoted(field), self.expression(base))
        if kind == "ConstructorExpression":
            return self.construct(node)
        if kind == "IndexExpression":
            refs_in = refs(node, "argument")
            if len(refs_in) != 2:
                raise ValueError(f"{identity}: index requires a sequence and position")
            return apply("Apply", quoted("index"), *(self.expression(ref) for ref in refs_in))
        if kind in {"InvocationExpression", "OperatorExpression"}:
            return self.function_call(node)
        raise ValueError(f"{identity}: unsupported expression {kind}")


def expression_declarations(model, executable, roots, table_name="modelExpressions"):
    """Return the root expression table and declarations keyed by modeled identity."""
    compiler = Compiler(model)
    entries = []
    for identity in sorted(set(roots)):
        if identity not in executable.expressions:
            raise ValueError(f"{identity}: requested expression is outside the executable inventory")
        entries.append(f"\t{quoted(identity)}: {compiler.expression(identity)},")
    table = "\n".join((f"var {table_name} = map[string]modelvalue.Expr{{", *entries, "}"))
    return table, compiler.bodies, compiler.expressions


def expression_source(model, executable, roots):
    """Return a single block of Go expression code for verification fixtures."""
    table, bodies, _ = expression_declarations(model, executable, roots)
    return "\n\n".join((table, *bodies.values())) + "\n"
