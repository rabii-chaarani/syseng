package workspace_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"

	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

func TestWorkspaceTrace(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	t.Setenv("SYSENG_ENABLE_TRACE", "1")
	t.Setenv("SYSENG_ENABLE_REVIEW_EVIDENCE", "1")
	lookups := 0
	revoked := false
	project := workspace.Project{
		ReadSettings: func(context.Context) (api.ApprovalSettings, error) {
			if revoked {
				return api.ApprovalSettings{}, errors.New("retired")
			}
			return api.ApprovalSettings{PolicyRevision: "one", AvailablePoints: []string{"Needs"}}, nil
		},
		Trace: func(ctx context.Context, request api.TraceCorrespondences) (api.CorrespondenceReply, error) {
			lookups++
			if request.Model.SnapshotKey != "model-4" || request.Repository.SnapshotKey != "repo-8" || request.Model.ModelEntry != "model/main.sysml" {
				t.Fatal("lost selected revisions")
			}
			var result api.CorrespondenceReply
			switch request.Selection {
			case "Timer::Tick":
				if request.EndpointKind != "actionEndpoint" {
					t.Fatal("wrong direction")
				}
				result.Counterparts = []string{"timer.go::Tick"}
			case "timer.go::Tick":
				if request.EndpointKind != "functionEndpoint" {
					t.Fatal("wrong direction")
				}
				result.Counterparts = []string{"Timer::Tick"}
			case "retire":
				revoked = true
				result.Counterparts = []string{"withheld"}
			case "unknown":
				result.TraceGapFor = &request.Selection
			default:
				result.ClarificationFor = &request.Selection
			}
			return result, nil
		},
	}
	handler, link, err := workspace.Open(origin, fstest.MapFS{}, project)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(link)
	var auth struct{ Session string }
	if err := json.Unmarshal(post(handler, "pair", origin, u.Fragment, "{}").Body.Bytes(), &auth); err != nil {
		t.Fatal(err)
	}
	request := api.TraceCorrespondences{
		Model:        api.ModelSelection{SnapshotKey: "model-4", ModelEntry: "model/main.sysml"},
		Repository:   api.SnapshotSelection{SnapshotKey: "repo-8"},
		EndpointKind: "actionEndpoint", Selection: "Timer::Tick",
	}
	call := func(cmd api.TraceCorrespondences) api.CorrespondenceReply {
		b, err := json.Marshal(cmd)
		if err != nil {
			t.Fatal(err)
		}
		r := post(handler, "trace", origin, auth.Session, string(b))
		var result api.CorrespondenceReply
		if r.Code != 200 || json.Unmarshal(r.Body.Bytes(), &result) != nil {
			t.Fatalf("trace status %d", r.Code)
		}
		return result
	}
	if got := call(request).Counterparts; len(got) != 1 || got[0] != "timer.go::Tick" {
		t.Fatal(got)
	}
	request.EndpointKind = "functionEndpoint"
	request.Selection = "timer.go::Tick"
	if got := call(request).Counterparts; len(got) != 1 || got[0] != "Timer::Tick" {
		t.Fatal(got)
	}
	request.Selection = "unknown"
	if got := call(request); got.TraceGapFor == nil || len(got.Counterparts) != 0 {
		t.Fatal(got)
	}
	request.Selection = "ambiguous"
	if got := call(request); got.ClarificationFor == nil || len(got.Counterparts) != 0 {
		t.Fatal(got)
	}
	raw, _ := json.Marshal(request)
	for _, body := range []string{"{}", string(raw) + "{}", string(raw[:len(raw)-1]) + `,"callerId":"forged"}`, string(raw[:len(raw)-1]) + `,"selection":"again"}`} {
		if post(handler, "trace", origin, auth.Session, body).Code == 200 {
			t.Fatal("invalid trace admitted")
		}
	}
	t.Setenv("SYSENG_ENABLE_TRACE", "")
	if post(handler, "trace", origin, auth.Session, string(raw)).Code == 200 || lookups != 4 {
		t.Fatal("disabled or invalid call reached owner")
	}

	t.Setenv("SYSENG_ENABLE_TRACE", "1")
	if post(handler, "trace", origin, "wrong", string(raw)).Code != 403 || lookups != 4 {
		t.Fatal("invalid session")
	}
	request.Selection = "retire"
	raw, _ = json.Marshal(request)
	if r := post(handler, "trace", origin, auth.Session, string(raw)); r.Code == 200 || strings.Contains(r.Body.String(), "withheld") {
		t.Fatal("exposed retired result")
	}
	revoked = false
	if post(handler, "trace", origin, auth.Session, string(raw)).Code != 403 || lookups != 5 {
		t.Fatal("reactivated revoked session")
	}
}
