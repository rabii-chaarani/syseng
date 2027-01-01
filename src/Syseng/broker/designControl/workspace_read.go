package designcontrol

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

// WorkspaceReader is bound once by the trusted launcher to a single design.
type WorkspaceReader struct {
	Author            api.AuthenticatedCaller
	Profile, DesignID string
	Qualification     []byte
	Enrolled          func(context.Context, api.AuthenticatedCaller) bool
	Records           interface {
		ReadWorkspaceDesign(context.Context, api.AuthenticatedCaller, api.AuthenticatedCaller, string, string) (st.DesignSnapshot, error)
	}
	Resolve func(context.Context, []bc.SourceFile) ([]json.RawMessage, error)
}

func (w WorkspaceReader) authorized(ctx context.Context, who api.AuthenticatedCaller) bool {
	return ctx.Err() == nil && who.Role == api.CallerRoleEngineer && strings.TrimSpace(who.PrincipalId) != "" &&
		who.ProjectId != "" && who.ProjectId == w.Author.ProjectId && w.Author.Role == api.CallerRoleAgent && w.Enrolled != nil && w.Enrolled(ctx, who)
}

func (w WorkspaceReader) Read(ctx context.Context, who api.AuthenticatedCaller, q api.ReadWorkspace) (api.WorkspaceStatus, error) {
	var none api.WorkspaceStatus
	if q.DesignId == "" || q.DesignId != w.DesignID || w.Records == nil || w.Resolve == nil || !w.authorized(ctx, who) {
		return none, errStandalone
	}
	load := func() (st.DesignSnapshot, error) {
		return w.Records.ReadWorkspaceDesign(ctx, who, w.Author, w.Profile, w.DesignID)
	}
	snapshot, err := load()
	rows := snapshot.History
	if err != nil || len(rows) == 0 {
		return none, errStandalone
	}
	files, err := workspaceFiles(w.DesignID, rows)
	if err != nil {
		return none, err
	}
	result := statusForRevision(w.DesignID, rows[len(rows)-1])
	for _, r := range rows {
		if r.PolicyRevision == "" || (r.Status != "approved" && r.Status != "withheld") {
			continue
		}
		decision := statusForRevision(w.DesignID, r)
		origin := api.DecisionRouteHumanReview
		if r.Reviewer == "automatic" {
			origin = api.DecisionRouteAutomatic
		}
		result.History = append(result.History, api.StageDecision{Revision: *decision.Revision, PolicyRevision: r.PolicyRevision, Origin: origin, Outcome: decision.Outcome})
	}
	if result.Outcome == api.UC01OutcomeAccepted && *result.StageName == "Completed verification cases" {
		w.finalStatus(&result, snapshot, who)
	}
	elements, err := w.Resolve(ctx, files)
	attachProjection(&result, elements, err)
	if !w.authorized(ctx, who) {
		return none, errStandalone
	}
	latest, err := load()
	if err != nil || !reflect.DeepEqual(snapshot, latest) || !w.authorized(ctx, who) {
		return none, errStandalone
	}
	return result, nil
}

func workspaceFiles(design string, rows []st.Revision) ([]bc.SourceFile, error) {
	var files []bc.SourceFile
	var inputs []string
	for i, r := range rows {
		if r.Status != "approved" && i != len(rows)-1 {
			continue
		}
		if !slices.Equal(inputs, r.Inputs) || r.Fingerprint != designDigest([]any{design, r.Stage, inputs, r.Files}) {
			return nil, errStandalone
		}
		files = append(files, r.Files...)
		inputs = append(inputs, r.ID)
	}
	return files, nil
}

func statusForRevision(id string, r st.Revision) api.WorkspaceStatus {
	out := api.WorkspaceStatus{DesignId: &id, StageName: &r.Stage, Revision: &api.UC01RevisionBinding{StageName: r.Stage, RevisionKey: r.ID, Fingerprint: r.Fingerprint}, Findings: slices.Clone(r.Findings), Outcome: api.UC01OutcomeQuestion}
	switch r.Status {
	case "approved":
		out.Outcome = api.UC01OutcomeAccepted
	case "failed":
		out.Outcome = api.UC01OutcomeFailed
	case "withheld":
		out.Outcome = api.UC01OutcomeRejected
	case "validating":
		out.Findings = append(out.Findings, "Validation is in progress.")
	case "pending":
		out.Findings = append(out.Findings, "Awaiting review of this revision.")
	}
	return out
}

func attachProjection(result *api.WorkspaceStatus, rows []json.RawMessage, err error) {
	if err == nil && len(rows) > 0 {
		if body, e := json.Marshal(rows); e == nil && fitsWorkspaceReply(body) {
			text := string(body)
			result.ModelApiJson = &text
			return
		}
	}
	result.Findings = append([]string{"The current revision could not be displayed. Check the model and refresh."}, result.Findings...)
}

// The API array is embedded as a JSON string. Marshal has already escaped
// controls and HTML characters. Each quote or backslash needs one more byte.
func fitsWorkspaceReply(body []byte) bool {
	const limit = 192 << 20
	n := len(body) + 2
	for _, b := range body {
		if b == '"' || b == '\\' {
			n++
		}
	}
	return n <= limit
}

// Read the protected verdict without presenting an offer or starting a run.
func (w WorkspaceReader) finalStatus(result *api.WorkspaceStatus, snapshot st.DesignSnapshot, who api.AuthenticatedCaller) {
	c, settings := snapshot.Current, snapshot.Settings
	workspace := snapshot.History[0].PolicyRevision != ""
	if !workspace && c.Key == "" {
		return
	}
	result.Revision.StageName = "Final validation"
	result.StageName = &result.Revision.StageName
	result.Outcome = api.UC01OutcomeQuestion
	f := StandaloneFinal{History: snapshot.History, Reviewer: who, Current: c, Settings: settings}
	if json.Unmarshal(w.Qualification, &f.Qualification) != nil || f.Qualification.Design != w.DesignID || !f.projectFinal(result, workspace) {
		result.Outcome = api.UC01OutcomeBlocked
		result.Findings = append(result.Findings, "Final checks are unavailable or differ from the enrolled design. Refresh the qualification and validation evidence.")
	}
}

func (f *StandaloneFinal) projectFinal(result *api.WorkspaceStatus, workspace bool) bool {
	q, c := f.Qualification, f.Current
	if _, _, _, err := f.assembly(); err != nil {
		return false
	}
	if c.Key == "" {
		result.Findings = append(result.Findings, "No current scenario agreement is recorded.")
		return true
	}
	if c.Reviewer != f.Reviewer || c.Assembly != q.Fingerprint || c.Qualification != designDigest(q) || workspace != (c.PolicyRevision != "") {
		return false
	}
	decision := func(point, revision string, origin api.DecisionRoute, outcome api.UC01Outcome) {
		if !workspace {
			return
		}
		binding := *result.Revision
		binding.StageName = point
		result.History = append(result.History, api.StageDecision{Revision: binding, PolicyRevision: revision, Origin: origin, Outcome: outcome})
	}
	if workspace && (!reflect.DeepEqual(c.Terms, q.Scenarios) || !f.acceptsOrigin("Scenario agreement", c.ScenarioOrigin, c.ScenarioPolicyRevision)) {
		return false
	}
	if c.Phase == "declined" {
		if workspace && c.ScenarioOrigin != api.DecisionRouteHumanReview {
			return false
		}
		decision("Scenario agreement", c.ScenarioPolicyRevision, c.ScenarioOrigin, api.UC01OutcomeRejected)
		result.Outcome = api.UC01OutcomeRejected
		result.Findings = append(result.Findings, "The engineer declined the scenario terms.")
		return true
	}
	switch c.Phase {
	case "agreed", "running", "presented", "withheld", "complete":
		decision("Scenario agreement", c.ScenarioPolicyRevision, c.ScenarioOrigin, api.UC01OutcomeAccepted)
	default:
		return false
	}
	switch c.Phase {
	case "agreed":
		result.Findings = append(result.Findings, "Scenario agreement recorded. Final checks are pending.")
	case "running":
		result.Findings = append(result.Findings, "Final validation is in progress or needs reconciliation.")
	case "presented", "withheld":
		if !f.reviewEvidence(workspace) {
			return false
		}
		if c.Phase == "presented" {
			result.Findings = append(result.Findings, "Final validation is awaiting a decision.")
			return true
		}
		result.Findings = append(result.Findings, "The engineer withheld final acceptance.")
		result.Outcome = api.UC01OutcomeRejected
		decision("Final validation", c.PolicyRevision, c.FinalOrigin, result.Outcome)
	case "complete":
		if !f.currentObservations() || !completedStandalone(c, q.Design, q.Revision) ||
			workspace && !f.acceptsOrigin("Final validation", c.FinalOrigin, c.PolicyRevision) ||
			c.FinalOrigin == api.DecisionRouteAutomatic && !assessed(q) {
			return false
		}
		result.Outcome = api.UC01OutcomeComplete
		decision("Final validation", c.PolicyRevision, c.FinalOrigin, result.Outcome)
	}
	return true
}

func (f *StandaloneFinal) acceptsOrigin(point string, origin api.DecisionRoute, revision string) bool {
	expected := RouteDecision(f.Settings, WorkspaceCheck{Point: point, PolicyRevision: f.Settings.PolicyRevision, WithinScope: true, Outcome: api.UC01OutcomeAccepted})
	return expected != api.DecisionRouteBlocked && validOrigin(origin, expected, revision, f.Settings.PolicyRevision)
}
