package artifactgeneration

func sourceRustType(identity string) (string, bool) {
	switch identity {
	case "ScalarValues::Boolean":
		return "bool", true
	case "ScalarValues::Integer":
		return "i64", true
	case "ScalarValues::Real":
		return "f64", true
	case "ScalarValues::String":
		return "String", true
	default:
		return "", false
	}
}
