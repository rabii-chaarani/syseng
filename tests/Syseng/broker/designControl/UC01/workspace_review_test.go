package verification_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceApprovalSelection(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "records.sqlite")
	user := api.AuthenticatedCaller{ProjectId: "one", PrincipalId: "engineer", Role: api.CallerRoleEngineer}
	open := func() *records.PolicyStore {
		store, err := records.OpenPolicyStore(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		return store
	}
	store := open()
	defer func() { store.Close() }()
	g := &gateway.OperationGateway{}
	var confirms int
	approve := func(_ context.Context, who api.AuthenticatedCaller, change api.ReplaceApprovalPoints) error {
		confirms++
		if who != user || change.ExpectedRevision == "" || change.Selection.Preset != api.ReviewPresetCustom {
			t.Fatal("wrong protected presentation")
		}
		return nil
	}
	active := true
	owner := dc.WorkspaceReviews{Records: store, Confirm: approve, Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return active }}
	read := func(who api.AuthenticatedCaller) api.ApprovalSettings {
		s, err := g.WorkspaceReview(ctx, owner, who, api.ReadApprovalPoints{})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "")
	if _, err := g.WorkspaceReview(ctx, owner, user, api.ReadApprovalPoints{}); err == nil {
		t.Fatal("workspace enabled by default")
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	first := read(user)
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("select count(*) from project_records").Scan(&count); err != nil || count != 0 {
		t.Errorf("read changed the database: %d %v", count, err)
	}
	if first.PolicyRevision != read(user).PolicyRevision {
		t.Fatal("unstable initial read")
	}
	if first.Selection.Preset != api.ReviewPresetHuman || first.PolicyRevision == "" || len(first.AvailablePoints) != 15 {
		t.Fatal(first)
	}
	if !slices.Equal(first.AvailablePoints[4:6], []string{"Workflow order", "Model workflow state machine"}) {
		t.Fatal(first.AvailablePoints)
	}
	save := api.ReplaceApprovalPoints{ExpectedRevision: first.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetCustom, Points: []string{}}}
	for _, bad := range [][]string{nil, {"Other"}, {"Architecture", "Architecture"}} {
		cmd := save
		cmd.Selection.Points = bad
		if _, err := g.WorkspaceReview(ctx, owner, user, cmd); err == nil {
			t.Fatal("accepted malformed points", bad)
		}
	}
	agent := user
	agent.Role = api.CallerRoleAgent
	if _, err := g.WorkspaceReview(ctx, owner, agent, save); err == nil {
		t.Fatal("agent changed settings")
	}
	disabled := owner
	disabled.Confirm = nil
	if _, err := g.WorkspaceReview(ctx, disabled, user, save); err == nil {
		t.Fatal("missing independent confirmation")
	}
	disabled.Confirm = func(context.Context, api.AuthenticatedCaller, api.ReplaceApprovalPoints) error {
		return errors.New("withheld")
	}
	if _, err := g.WorkspaceReview(ctx, disabled, user, save); err == nil {
		t.Fatal("declined selection committed")
	}
	revoked := owner
	revoked.Confirm = func(context.Context, api.AuthenticatedCaller, api.ReplaceApprovalPoints) error {
		active = false
		return nil
	}
	if _, err := g.WorkspaceReview(ctx, revoked, user, save); err == nil {
		t.Fatal("committed after reviewer lost authority")
	}
	active = true
	if confirms != 0 || read(user).PolicyRevision != first.PolicyRevision {
		t.Fatal("denied proposals affected policy")
	}
	next, err := g.WorkspaceReview(ctx, owner, user, save)
	if err != nil || confirms != 1 || next.PolicyRevision == first.PolicyRevision {
		t.Fatal(next, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = open()
	owner.Records = store
	saved := read(user)
	if saved.PolicyRevision != next.PolicyRevision || saved.Selection.Preset != api.ReviewPresetCustom || saved.Selection.Points == nil || len(saved.Selection.Points) != 0 {
		t.Fatal("empty selection lost on restart", saved)
	}
	if _, err := g.WorkspaceReview(ctx, owner, user, save); err == nil || confirms != 1 {
		t.Fatal("stale attempt reached confirmation")
	}
	other := user
	other.ProjectId = "other"
	if read(other).PolicyRevision == saved.PolicyRevision || read(other).Selection.Preset != api.ReviewPresetHuman {
		t.Fatal("leaked across projects")
	}
	save.ExpectedRevision = next.PolicyRevision
	save.Selection.Points = []string{"Architecture"}
	if _, err := g.WorkspaceReview(ctx, owner, user, save); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(read(user).Selection.Points, []string{"Architecture"}) {
		t.Fatal("custom selection lost")
	}

	// Another window settles its proposal while this one is being reviewed.
	concurrent := owner
	concurrent.Confirm = func(ctx context.Context, who api.AuthenticatedCaller, cmd api.ReplaceApprovalPoints) error {
		cmd.Selection.Points = []string{"Use cases"}
		check, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		_, err := g.WorkspaceReview(check, owner, who, cmd)
		return err
	}
	save.ExpectedRevision = read(user).PolicyRevision
	if _, err := g.WorkspaceReview(ctx, concurrent, user, save); !errors.Is(err, records.ErrStandaloneStale) {
		t.Fatalf("stale save: %v", err)
	}
	if !slices.Equal(read(user).Selection.Points, []string{"Use cases"}) {
		t.Fatal("stale save replaced newer selection")
	}

	current := read(user)
	save.ExpectedRevision = current.PolicyRevision
	for _, kind := range []string{"workspace-pending", "workspace-uncertain"} {
		_, err = db.Exec("INSERT INTO project_records VALUES ('one','engineer','engineer',?,'draft',x'00')", kind)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := g.WorkspaceReview(ctx, owner, user, save); err == nil || read(user).PolicyRevision != current.PolicyRevision {
			t.Fatalf("changed settings during %s", kind)
		}
		if _, err := db.Exec("DELETE FROM project_records WHERE record_type=?", kind); err != nil {
			t.Fatal(err)
		}
	}
}
