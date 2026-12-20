package main

import (
	"encoding/json"
	"fmt"
	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

func checkAcceptance(b *acceptance.Brief, r request) error {
	if b == nil {
		return nil
	}
	if b.Gap != "" {
		return fmt.Errorf("%s acceptance blocked: %s", r.task, b.Gap)
	}
	if r.command != "complete" {
		return nil
	}
	var receipt struct {
		Red, Green struct {
			ID       string                  `json:"acceptance_id"`
			Artifact struct{ SHA256 string } `json:"acceptance"`
		}
	}
	if err := json.Unmarshal([]byte(r.evidence), &receipt); err != nil {
		return err
	}
	phase := receipt.Red
	if r.task == b.Scope {
		phase = receipt.Green
	}
	if phase.ID != b.ID || phase.Artifact.SHA256 != b.ID {
		return fmt.Errorf("acceptance receipt must bind the generated criteria for %s", r.task)
	}
	return nil
}
