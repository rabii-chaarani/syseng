package main

import (
	"fmt"
	"strings"
)

func eligible(t taskSummary) error {
	if t.Superseded {
		return fmt.Errorf("%s has been superseded; inspect the current plan", t.ID)
	}
	if len(t.Waiting) > 0 {
		return fmt.Errorf("%s requires %s; show the prerequisite for required proof", t.ID, strings.Join(t.Waiting, ", "))
	}
	return nil
}

func canResume(r request, t taskView) error {
	if r.command == "resume" && (t.Agent == nil || *t.Agent != r.agent || t.State != "claimed") {
		return fmt.Errorf("resume requires an active claim by this owner")
	}
	return nil
}
