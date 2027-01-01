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

func TestBoundWorkspaceRead(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	calls := 0
	project := workspace.Project{DesignID: "existing", ReadSettings: func(context.Context) (api.ApprovalSettings, error) {
		return api.ApprovalSettings{PolicyRevision: "one", AvailablePoints: []string{"Needs"}}, nil
	}, ReadDesign: func(ctx context.Context, cmd api.ReadWorkspace) (api.WorkspaceStatus, error) {
		calls++
		id := "existing"
		if cmd.DesignId != id {
			t.Fatal("unexpected selector")
		}
		if calls > 1 {
			id = "foreign"
		}
		body := `[{"@id":"timer","name":"Timer","@type":"PartDefinition"}]`
		return api.WorkspaceStatus{DesignId: &id, StageName: new("Needs"), Revision: &api.UC01RevisionBinding{RevisionKey: "one", StageName: "Needs", Fingerprint: "fp"}, Outcome: api.UC01OutcomeQuestion, ModelApiJson: &body}, nil
	}}
	h, launch, err := workspace.Open(origin, fstest.MapFS{}, project)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(launch)
	var auth struct{ Session string }
	if err = json.Unmarshal(post(h, "pair", origin, u.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	var info struct{ DesignID string }
	if err = json.Unmarshal(post(h, "readApprovalPoints", origin, auth.Session, "{}").Body.Bytes(), &info); err != nil || info.DesignID != "existing" {
		t.Fatal("missing enrolled ID")
	}
	read := func(body string) int { return post(h, "readWorkspace", origin, auth.Session, body).Code }
	const request = `{"designId":"existing"}`
	for _, body := range []string{`{}`, `{"designId":"other"}`, `{"designId":"existing","author":"agent"}`, request + request} {
		if read(body) == 200 {
			t.Fatal("invalid read", body)
		}
	}
	if post(h, "readWorkspace", origin, "wrong", request).Code == 200 || calls != 0 {
		t.Fatal("invalid read reached owner")
	}
	if read(request) != 200 || read(request) == 200 || calls != 2 {
		t.Fatal("did not enforce reply scope")
	}
}

func TestImportDuringRead(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	started, release := make(chan struct{}), make(chan struct{})
	project := workspace.Project{DesignID: "bound",
		ReadSettings: func(context.Context) (api.ApprovalSettings, error) { return api.ApprovalSettings{}, nil },
		ReadDesign: func(ctx context.Context, q api.ReadWorkspace) (api.WorkspaceStatus, error) {
			close(started)
			select {
			case <-ctx.Done():
			case <-release:
			}
			return api.WorkspaceStatus{}, context.Canceled
		}}
	h, launch, err := workspace.Open(origin, fstest.MapFS{}, project)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(launch)
	var auth struct{ Session string }
	if err := json.Unmarshal(post(h, "pair", origin, u.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	done := make(chan int, 1)
	go func() { done <- post(h, "readWorkspace", origin, auth.Session, `{"designId":"bound"}`).Code }()
	select {
	case <-started:
	case code := <-done:
		t.Fatal("unexpected early return", code)
	}
	code := post(h, "importModel", origin, auth.Session, "{}").Code
	close(release)
	<-done
	if code != 409 {
		t.Fatal("concurrent import reached the decoder", code)
	}
	if post(h, "importModel", origin, auth.Session, "{}").Code != 400 {
		t.Fatal("slot was not released")
	}
}
