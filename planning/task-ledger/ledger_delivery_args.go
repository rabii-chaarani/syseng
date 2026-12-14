package main

import (
	"fmt"
	"slices"
)

func (r request) deliveryFlags() error {
	if !slices.Contains([]string{"draft", "merge", "release"}, r.stage) || r.task == "" || r.evidence == "" || len(r.head) != 40 || len(r.base) != 40 {
		return fmt.Errorf("delivery requires stage, --task, --head, --base and --evidence")
	}
	return nil
}
