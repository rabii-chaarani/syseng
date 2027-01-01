//go:build workspace

package workspace_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestEditApprovalPoints(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	store, err := records.OpenPolicyStore(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	who := api.AuthenticatedCaller{PrincipalId: "reviewer", ProjectId: "timer", Role: api.CallerRoleEngineer}
	var confirmations atomic.Int32
	owner := dc.WorkspaceReviews{Records: store, Enrolled: func(_ context.Context, c api.AuthenticatedCaller) bool { return c == who },
		Confirm: func(_ context.Context, c api.AuthenticatedCaller, cmd api.ReplaceApprovalPoints) error {
			if c != who || cmd.Selection.Points == nil || len(cmd.Selection.Points) != 0 {
				t.Error("wrong engineer or points")
			}
			if confirmations.Add(1) == 1 {
				return errors.New("declined")
			}
			return nil
		}}
	launch := make(chan string)
	done := make(chan error, 1)
	go func() { done <- syseng.ServeWorkspace(ctx, new(gateway.OperationGateway), owner, who, nil, launch) }()
	var u *url.URL
	select {
	case link := <-launch:
		u, err = url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
	case err := <-done:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	token := callLocal(t, ctx, u, "pair", u.Fragment)["session"].(string)
	read := func() api.ApprovalSettings {
		s, err := owner.Current(ctx, who)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	before := read()
	if callLocal(t, ctx, u, "readApprovalPoints", token)["canEdit"] != true {
		t.Fatal("protected confirmation available but editor disabled")
	}
	send := func(body string) int {
		req, err := http.NewRequestWithContext(ctx, "POST", u.JoinPath("api", "replaceApprovalPoints").String(), strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://"+u.Host)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode == 200 {
			var out struct{ Settings api.ApprovalSettings }
			if json.NewDecoder(res.Body).Decode(&out) != nil || out.Settings.PolicyRevision != read().PolicyRevision {
				t.Fatal("missing saved revision")
			}
		}
		return res.StatusCode
	}
	body := `{"expectedRevision":"` + before.PolicyRevision + `","selection":{"preset":"custom","points":[]}}`
	for _, bad := range []string{strings.Replace(body, "[]", "null", 1), strings.Replace(body, "[]", `["unknown"]`, 1), body[:len(body)-1] + `,"confirmed":true}`, body + "{}"} {
		if send(bad) == 200 || confirmations.Load() != 0 {
			t.Fatal("accepted invalid changes")
		}
	}
	if send(body) == 200 || read().PolicyRevision != before.PolicyRevision || confirmations.Load() != 1 {
		t.Fatal("ignored declined confirmation")
	}
	if send(body) != 200 {
		t.Fatal("save failed")
	}
	saved := read()
	if saved.Selection.Preset != "custom" || len(saved.Selection.Points) != 0 || saved.PolicyRevision == before.PolicyRevision {
		t.Fatal("empty selection lost")
	}
	if send(body) == 200 || confirmations.Load() != 2 {
		t.Fatal("accepted stale revision")
	}
}
