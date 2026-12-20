package artifactgeneration

func sourceRustValidateUnit(unit *sourcePortableUnit) {
	for _, segment := range unit.pathSegments {
		if !sourceRustIdentifier(segment) {
			sourcePortableBlockUnit(unit, "unsafe Rust module identifier: "+segment)
			return
		}
	}
	for _, declaration := range unit.declarations {
		if !sourceRustIdentifier(declaration.name) {
			sourcePortableBlockUnit(unit, "unsafe Rust declaration identifier: "+declaration.name)
			return
		}
		for _, parameter := range declaration.inputs {
			if !sourceRustIdentifier(parameter.name) {
				sourcePortableBlockUnit(unit, "unsafe Rust parameter identifier: "+parameter.name)
				return
			}
		}
	}
}

func sourceRustIdentifier(value string) bool {
	if !sourcePortableIdentifier(value) {
		return false
	}
	switch value {
	case "as", "async", "await", "abstract", "become", "bool", "box", "break", "char", "const", "continue", "crate", "do", "dyn", "else", "enum", "extern", "false", "f32", "f64", "final", "fn", "for", "gen", "if", "impl", "in", "i8", "i16", "i32", "i64", "i128", "isize", "let", "loop", "macro", "match", "mod", "move", "mut", "override", "priv", "pub", "raw", "ref", "return", "self", "Self", "static", "str", "struct", "super", "trait", "true", "try", "type", "typeof", "u8", "u16", "u32", "u64", "u128", "union", "unsafe", "unsized", "use", "usize", "virtual", "where", "while", "yield":
		return false
	default:
		return true
	}
}
