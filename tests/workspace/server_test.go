//go:build workspace

package workspace_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	syseng "github.com/rabii-chaarani/syseng/src/Syseng"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

func TestPackagedClient(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	launch := make(chan string)
	finished := make(chan error, 1)
	store, err := records.OpenPolicyStore(ctx, filepath.Join(t.TempDir(), "project.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	who := api.AuthenticatedCaller{ProjectId: "countdown", PrincipalId: "owner", Role: api.CallerRoleEngineer}
	var enrolled atomic.Bool
	owner := dc.WorkspaceReviews{Records: store, Enrolled: func(_ context.Context, c api.AuthenticatedCaller) bool { return c == who && enrolled.Load() }}
	g := new(gateway.OperationGateway)
	if err := syseng.ServeWorkspace(ctx, g, owner, who, nil, launch); err == nil {
		t.Fatal("issued a link before engineer enrollment")
	}
	enrolled.Store(true)
	expected, err := g.WorkspaceReview(ctx, owner, who, api.ReadApprovalPoints{})
	if err != nil {
		t.Fatal(err)
	}
	go func() { finished <- syseng.ServeWorkspace(ctx, g, owner, who, nil, launch) }()
	var u *url.URL
	select {
	case link := <-launch:
		var err error
		u, err = url.Parse(link)
		if err != nil || u.Hostname() != "127.0.0.1" || u.Fragment == "" {
			t.Fatal("invalid local address")
		}
	case err := <-finished:
		t.Fatal(err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	key := u.Fragment
	u.Fragment = ""
	request, err := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	page, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	html, err := io.ReadAll(page.Body)
	page.Body.Close()
	if err != nil || !strings.Contains(string(html), "./assets/") || strings.Contains(string(html), key) {
		t.Fatal("wrong bundle")
	}
	session := callLocal(t, ctx, u, "pair", key)["session"].(string)
	result := callLocal(t, ctx, u, "readApprovalPoints", session)
	if result["canEdit"] != false || result["settings"].(map[string]any)["policyRevision"] != expected.PolicyRevision {
		t.Fatal("incorrect project settings")
	}
	enrolled.Store(false)
	req, err := http.NewRequestWithContext(ctx, "POST", u.JoinPath("api", "readApprovalPoints").String(), strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+session)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+u.Host)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatal("continued reading settings after revocation")
	}
	enrolled.Store(true)
	retry := req.Clone(ctx)
	retry.Body = io.NopCloser(strings.NewReader("{}"))
	if response, err := http.DefaultClient.Do(retry); err == nil {
		response.Body.Close()
		if response.StatusCode == http.StatusOK {
			t.Error("re-enrollment restored an expired project session")
		}
	}
	cancel()
	if err := <-finished; err != nil {
		t.Fatal(err)
	}
}

func callLocal(t *testing.T, ctx context.Context, u *url.URL, operation, token string) map[string]any {
	t.Helper()
	req, err := http.NewRequestWithContext(ctx, "POST", u.JoinPath("api", operation).String(), strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+u.Host)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var data map[string]any
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&data) != nil {
		t.Fatalf("%s status %d", operation, res.StatusCode)
	}
	return data
}

func TestLaunchCancellation(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		finished <- workspace.Serve(ctx, workspace.Project{ReadSettings: func(context.Context) (api.ApprovalSettings, error) {
			return api.ApprovalSettings{}, nil
		}}, make(chan string))
	}()
	select {
	case err := <-finished:
		if err != nil || ctx.Err() == nil {
			t.Fatalf("unexpected exit: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the launch handoff blocked cancellation")
	}
}
