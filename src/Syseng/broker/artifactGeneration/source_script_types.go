package artifactgeneration

func sourceScriptType(identity string) (string, bool) {
	switch identity {
	case "ScalarValues::Boolean":
		return "boolean", true
	case "ScalarValues::Integer":
		return "bigint", true
	case "ScalarValues::Real":
		return "number", true
	case "ScalarValues::String":
		return "string", true
	default:
		return "", false
	}
}
