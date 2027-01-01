//go:build cgo

package engineerCli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

type workspaceRequest struct {
	Engineer string
	Design   string
	Change   *api.ReplaceApprovalPoints
}

func workspacePayload(who api.AuthenticatedCaller, design string, change *api.ReplaceApprovalPoints) standaloneReviewPayload {
	w := &workspaceRequest{Engineer: who.PrincipalId, Design: design}
	if change != nil {
		copy := *change
		copy.Selection.Points = slices.Clone(change.Selection.Points)
		w.Change = &copy
	}
	return standaloneReviewPayload{Project: who.ProjectId, Workspace: w}
}

func ConfirmWorkspace(ctx context.Context, who api.AuthenticatedCaller, design string, change *api.ReplaceApprovalPoints) error {
	if who.Role != api.CallerRoleEngineer {
		return errors.New("engineer required")
	}
	decision, err := signedReview(ctx, workspacePayload(who, design, change))
	if err != nil {
		return err
	}
	if decision != "authorized" {
		return errors.New("workspace request cancelled")
	}
	return nil
}

func validateWorkspaceRequest(p standaloneReviewPayload) error {
	w := p.Workspace
	if os.Getenv("SYSENG_ENABLE_WORKSPACE") != "1" || p.Stage != "" || p.Revision != "" || p.Fingerprint != "" || len(p.Files) != 0 {
		return errors.New("invalid workspace request")
	}
	fields := []string{p.Project, w.Engineer, w.Design}
	if c := w.Change; c != nil {
		fields = append(fields, c.ExpectedRevision, string(c.Selection.Preset))
		fields = append(fields, c.Selection.Points...)
	}
	for _, field := range fields {
		if strings.TrimSpace(field) == "" || !standaloneValidText(field) {
			return errors.New("invalid workspace details")
		}
	}
	return nil
}

func workspacePresentation(p standaloneReviewPayload, digest string) string {
	w := p.Workspace
	var text strings.Builder
	fmt.Fprintf(&text, "Project: %q\nEngineer: %q\nDesign: %q\n", p.Project, w.Engineer, w.Design)
	if c := w.Change; c != nil {
		fmt.Fprintf(&text, "Current settings revision: %q\nNew preset: %q\n", c.ExpectedRevision, c.Selection.Preset)
		switch c.Selection.Preset {
		case api.ReviewPresetHuman:
			text.WriteString("Human review at every point.\n")
		case api.ReviewPresetAutonomous:
			text.WriteString("Human review for stakeholder needs and use cases only.\n")
		case api.ReviewPresetCustom:
			fmt.Fprintf(&text, "Human review points (%d): %q\n", len(c.Selection.Points), c.Selection.Points)
		}
	}
	fmt.Fprintf(&text, "\nRequest digest (SHA-256): %s\n", digest)
	return text.String()
}
