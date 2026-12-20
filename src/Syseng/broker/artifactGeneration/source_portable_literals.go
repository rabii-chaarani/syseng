package artifactgeneration

import "fmt"

func sourcePortableLiteral(typeIdentity, value string) (string, error) {
	switch typeIdentity {
	case "ScalarValues::Boolean":
		return sourcePortableBooleanLiteral(value)
	case "ScalarValues::Integer":
		return sourcePortableIntegerLiteral(value)
	case "ScalarValues::Real":
		return sourcePortableRealLiteral(value)
	case "ScalarValues::String":
		return sourcePortableStringLiteral(value)
	default:
		return "", fmt.Errorf("unsupported portable literal type %s", typeIdentity)
	}
}

func sourcePortableBooleanLiteral(value string) (string, error) {
	if value != "true" && value != "false" {
		return "", fmt.Errorf("invalid Boolean literal %q", value)
	}
	return value, nil
}
