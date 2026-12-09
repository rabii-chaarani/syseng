package artifactgeneration

func sourcePortableOperatorArity(operator string) (int, bool) {
	switch operator {
	case "not":
		return 1, true
	case "and", "or":
		return 2, true
	default:
		return 0, false
	}
}
