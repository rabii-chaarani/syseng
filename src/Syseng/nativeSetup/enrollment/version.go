//go:build syseng_enrollment

package enrollment

import (
	"strings"
)

func parseFields(rows []string) (uint32, error) {
	var result uint32
	for _, row := range rows {
		parts := strings.Split(strings.TrimSpace(row), " = ")
		if len(parts) != 2 || strings.ContainsAny(row, "{}") {
			return 0, ErrRefused
		}
		switch parts[0] {
		case "orig parent version", "id", "parent id", "uuid":
			continue
		case "version":
			if result != 0 {
				return 0, ErrRefused
			}
			v, err := parseVersion(parts[1])
			if err != nil {
				return 0, err
			}
			result = v
		default:
			return 0, ErrRefused
		}
	}
	if result == 0 {
		return 0, ErrRefused
	}
	return result, nil
}
