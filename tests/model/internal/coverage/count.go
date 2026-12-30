// Package coverage reads Go count profiles without conflating overlapping blocks.
package coverage

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func Counts(lines []string, file string, pos []int) ([]int, error) {
	var hits []int
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) != 3 || !strings.Contains(fields[0], ":") {
			return nil, fmt.Errorf("invalid coverage record %q", line)
		}
		bounds, ok := strings.CutPrefix(fields[0], file+":")
		if !ok {
			continue
		}
		var a, b, c, d int
		if _, err := fmt.Sscanf(bounds, "%d.%d,%d.%d", &a, &b, &c, &d); err != nil || bounds != fmt.Sprintf("%d.%d,%d.%d", a, b, c, d) {
			return nil, fmt.Errorf("invalid bounds %s", bounds)
		}
		if slices.Compare([]int{a, b}, pos) <= 0 && slices.Compare(pos, []int{c, d}) < 0 {
			n, err := strconv.Atoi(fields[2])
			if err != nil {
				return nil, err
			}
			hits = append(hits, n)
		}
	}

	return hits, nil
}
