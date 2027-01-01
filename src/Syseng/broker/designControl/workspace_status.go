package designcontrol

import (
	"encoding/json"
	"slices"

	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func (w WorkspaceReader) projectStatus(snapshot st.DesignSnapshot, who api.AuthenticatedCaller) api.WorkspaceStatus {
	rows := snapshot.History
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
	return result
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
