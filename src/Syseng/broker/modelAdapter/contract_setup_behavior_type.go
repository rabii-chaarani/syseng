package modeladapter

import "strings"

func isImperativeAPIType(elementType string) bool {
	return elementType == "ActionDefinition" || strings.HasSuffix(elementType, "ActionUsage") ||
		elementType == "StateDefinition" || strings.HasSuffix(elementType, "StateUsage") ||
		elementType == "TransitionDefinition" || strings.HasSuffix(elementType, "TransitionUsage")
}
