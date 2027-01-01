//go:build cgo && workspace

package engineerCli

import (
	"strings"
	"testing"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceRequestsAreNotDesignDecisions(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	who := api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}
	open := workspacePayload(who, "design", nil)
	change := api.ReplaceApprovalPoints{ExpectedRevision: "settings-version", Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: []string{"Needs", "Architecture"}}}
	save := workspacePayload(who, "design", &change)
	change.Selection.Points[0] = "Implementation"
	for _, p := range []standaloneReviewPayload{open, save} {
		if err := standaloneValidateFields(p); err != nil {
			t.Fatal(err)
		}
		view := standaloneReviewPresentation(p, "digest")
		for _, want := range []string{"project", "local-engineer", "design"} {
			if !strings.Contains(view, want) {
				t.Fatal(view)
			}
		}
		if strings.Contains(view, "validation passed") || strings.Contains(view, "Implementation") {
			t.Fatal(view)
		}
		if p.Workspace.Change != nil && (!strings.Contains(view, "settings-version") || !strings.Contains(view, "Needs") || !strings.Contains(view, "Architecture")) {
			t.Fatal(view)
		}
		p.Stage = "Final validation"
		if standaloneValidateFields(p) == nil {
			t.Fatal("accepted ambiguous prompt")
		}
	}
}
