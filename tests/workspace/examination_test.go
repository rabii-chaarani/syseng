package workspace_test

import (
	"context"
	"encoding/json"
	"net/url"
	"testing"
	"testing/fstest"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

func TestWorkspaceExaminationBridge(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	calls := 0
	project := workspace.Project{SnapshotID: "pin", ReadSettings: func(context.Context) (api.ApprovalSettings, error) {
		return api.ApprovalSettings{PolicyRevision: "one", AvailablePoints: []string{"Needs"}}, nil
	},
		Examine: func(ctx context.Context, q api.EngineerCall) (api.WorkspaceStatus, error) {
			calls++
			rev := "pin"
			if calls > 2 {
				rev = "other"
			}
			return api.WorkspaceStatus{SourceRevision: &rev, Outcome: "question", ExaminationIntake: &api.ExaminationIntake{Id: "request", Scope: "src", Intent: []string{"stop"}}}, nil
		}}
	h, launch, err := workspace.Open(origin, fstest.MapFS{}, project)
	if err != nil {
		t.Fatal(err)
	}
	url, _ := url.Parse(launch)
	var auth struct{ Session string }
	if err = json.Unmarshal(post(h, "pair", origin, url.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	const body = `{"repository":{"snapshotKey":"pin"},"scope":"src","intent":["stop"]}`
	for _, invalid := range []string{`{"repository":{"snapshotKey":"other"},"scope":"src"}`, body[:len(body)-1] + `,"agent":"forged"}`, body + body} {
		if post(h, "startExamination", origin, auth.Session, invalid).Code == 200 {
			t.Fatal("accepted invalid scope")
		}
	}
	if calls != 0 || post(h, "startExamination", origin, auth.Session, body).Code != 200 {
		t.Fatal("cannot register exact selection")
	}
	const read = `{"intakeId":"request"}`
	if post(h, "readExamination", origin, auth.Session, read).Code != 200 || post(h, "readExamination", origin, auth.Session, read).Code == 200 || calls != 3 {
		t.Fatal("unexpected snapshot returned")
	}
}
