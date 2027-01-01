package workspace_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/workspace"
)

const origin = "http://127.0.0.1:5184"

func post(h http.Handler, path, source, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", origin+"/api/"+path, strings.NewReader(body))
	r.Header.Set("Origin", source)
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestPairing(t *testing.T) {
	store, err := records.OpenPolicyStore(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	owner := dc.WorkspaceReviews{Records: store, Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true }}
	who := api.AuthenticatedCaller{PrincipalId: "operator", ProjectId: "project", Role: api.CallerRoleEngineer}
	g := new(gateway.OperationGateway)
	calls := 0
	read := func(ctx context.Context) (api.ApprovalSettings, error) {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("broker read lacks deadline")
		}
		calls++
		return g.WorkspaceReview(ctx, owner, who, api.ReadApprovalPoints{})
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("Syseng")}}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "")
	if _, _, err := workspace.Open(origin, assets, workspace.Project{ReadSettings: read}); err == nil {
		t.Fatal("enabled by default")
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	if _, _, err := workspace.Open("http://0.0.0.0:5184", assets, workspace.Project{ReadSettings: read}); err == nil {
		t.Fatal("public listener")
	}
	h, link, err := workspace.Open(origin, assets, workspace.Project{ReadSettings: read})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(link)
	if err != nil || u.Fragment == "" || u.RawQuery != "" {
		t.Fatal("invalid local launch link")
	}
	page := httptest.NewRecorder()
	h.ServeHTTP(page, httptest.NewRequest("GET", origin+"/", nil))
	if page.Code != 200 || !bytes.Equal(page.Body.Bytes(), []byte("Syseng")) || page.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("page status %d", page.Code)
	}
	const op = "readApprovalPoints"
	if post(h, op, origin, "", "{}").Code == 200 || post(h, "pair", "http://localhost:5184", u.Fragment, "{}").Code == 200 {
		t.Fatal("unauthenticated or foreign request")
	}
	session := post(h, "pair", origin, u.Fragment, "{}")
	var paired struct{ Session string }
	if session.Code != 200 || json.Unmarshal(session.Body.Bytes(), &paired) != nil || paired.Session == "" {
		t.Fatal("pairing failed")
	}
	if post(h, "pair", origin, u.Fragment, "{}").Code == 200 {
		t.Fatal("pairing replay accepted")
	}
	if post(h, op, origin, paired.Session, `{"role":"engineer"}`).Code == 200 || calls != 0 {
		t.Fatal("caller asserted a role")
	}
	if post(h, "replaceApprovalPoints", origin, paired.Session, "{}").Code == 200 {
		t.Fatal("pairing granted approval authority")
	}
	response := post(h, op, origin, paired.Session, "{}")
	var receipt struct{ Settings api.ApprovalSettings }
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &receipt) != nil || receipt.Settings.PolicyRevision == "" || len(receipt.Settings.AvailablePoints) != 15 || calls != 1 {
		t.Fatal("broker response missing")
	}
	other, _, err := workspace.Open(origin, assets, workspace.Project{ReadSettings: read})
	if err != nil || post(other, op, origin, paired.Session, "{}").Code == 200 {
		t.Fatal("session crossed projects")
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "")
	if post(h, op, origin, paired.Session, "{}").Code == 200 || calls != 1 {
		t.Fatal("disabled workspace reached the broker")
	}
}
