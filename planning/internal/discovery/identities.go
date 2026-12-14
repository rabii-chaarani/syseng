package discovery

import (
	"encoding/hex"
	"fmt"
	"strings"
)

func behaviorID(caseID string) string { return "Behavior." + escapeIDPart(caseID) }

func aggregateID(parent string) string { return "Behavior.Aggregate." + escapeIDPart(parent) }

func escapeIDPart(value string) string {
	const literalIDCharacters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789.-"
	var builder strings.Builder
	for _, char := range value {
		if strings.ContainsRune(literalIDCharacters, char) {
			builder.WriteRune(char)
		} else {
			builder.WriteString(fmt.Sprintf("_%x_", char))
		}
	}
	return builder.String()
}

func canonicalID(value string) bool {
	trimmed := strings.TrimSpace(value)
	return trimmed != "" && trimmed == value
}

func isSHA256(value string) bool {
	if len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}
