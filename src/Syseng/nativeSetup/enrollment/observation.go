//go:build syseng_enrollment

package enrollment

import (
	"strconv"
	"strings"
)

// ProcessVersion parses the dedicated, filtered procinfo block for the
// qualification build. The installer must separately bracket the process.
func ProcessVersion(block string) (uint32, error) {
	rows := strings.Split(strings.TrimSpace(block), "\n")
	if len(rows) < 3 || strings.TrimSpace(rows[0]) != "unique identifier info = {" || strings.TrimSpace(rows[len(rows)-1]) != "}" {
		return 0, ErrRefused
	}
	return parseFields(rows[1 : len(rows)-1])
}
func parseVersion(value string) (uint32, error) {
	v, err := strconv.ParseUint(value, 10, 31)
	if err != nil || v == 0 || strconv.FormatUint(v, 10) != value {
		return 0, ErrRefused
	}
	return uint32(v), nil
}
