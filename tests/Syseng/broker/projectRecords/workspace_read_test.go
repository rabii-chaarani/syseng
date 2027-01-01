package projectRecords_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	records "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"path/filepath"
	"reflect"
	"testing"
)

func TestWorkspaceRevisionRead(t *testing.T) {
	store, attempt, interview, _ := openStandaloneFixture(t, filepath.Join(t.TempDir(), "live.db"))
	digest := func(values ...any) string {
		data, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%x", sha256.Sum256(data))
	}
	design := digest(attempt.Caller.ProjectId, interview)
	who := api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "reviewer", ProjectId: attempt.Caller.ProjectId}
	head := records.StandaloneRevision{ID: "r1", Stage: "Needs", Status: "validating", Files: []bc.SourceFile{{Path: "model/needs.sysml", Contents: "package Needs { part def Timer; }"}}}
	head.Fingerprint = digest(design, head.Stage, []string(nil), head.Files)
	save := func(previous string) {
		withStandaloneFence(t, store, attempt, func(c context.Context) error {
			return store.SaveStandalone(c, attempt, design, interview, previous, head)
		})
	}
	save("")
	head.Status = "pending"
	head.Offer = "offer-one"
	save(head.ID)
	enrolled := true
	calls := 0
	reader := dc.WorkspaceReader{Records: store, Author: attempt.Caller, Profile: attempt.ProfileId, DesignID: design,
		Enrolled: func(_ context.Context, engineer api.AuthenticatedCaller) bool { return enrolled && engineer == who },
		Resolve: func(ctx context.Context, files []bc.SourceFile) ([]json.RawMessage, error) {
			calls++
			if !reflect.DeepEqual(files, head.Files) {
				t.Fatal("wrong snapshot")
			}
			return []json.RawMessage{json.RawMessage(`{"@id":"Needs__Timer","@type":"PartDefinition","name":"Timer"}`)}, nil
		}}
	g := new(gateway.OperationGateway)
	request := api.ReadWorkspace{DesignId: design}
	read := func(owner dc.WorkspaceReader, engineer api.AuthenticatedCaller, q api.ReadWorkspace) (api.WorkspaceStatus, error) {
		return g.ReadWorkspace(t.Context(), owner, engineer, q)
	}
	deny := func(owner dc.WorkspaceReader, engineer api.AuthenticatedCaller, q api.ReadWorkspace) {
		t.Helper()
		got, err := read(owner, engineer, q)
		if err == nil || got.ModelApiJson != nil || got.DesignId != nil || got.Revision != nil {
			t.Fatal("escaped isolation", got, err)
		}
	}
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "")
	deny(reader, who, request)
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	deny(reader, attempt.Caller, request)
	deny(reader, who, api.ReadWorkspace{DesignId: "other"})
	other := reader
	other.Author.ProjectId = "foreign"
	deny(other, who, request)
	other = reader
	other.Author.PrincipalId = "different"
	deny(other, who, request)
	other = reader
	other.Profile = "unknown"
	deny(other, who, request)
	if calls != 0 {
		t.Fatal("denied request reached converter")
	}
	got, err := read(reader, who, request)
	if err != nil || got.DesignId == nil || *got.DesignId != design || got.Revision == nil || got.Revision.RevisionKey != head.ID || got.Revision.Fingerprint != head.Fingerprint || got.ModelApiJson == nil || !json.Valid([]byte(*got.ModelApiJson)) || got.Outcome != api.UC01OutcomeQuestion {
		t.Fatal(got, err)
	}
	withStandaloneFence(t, store, attempt, func(c context.Context) error {
		rows, e := store.LoadStandalone(c, attempt, design)
		if e != nil || len(rows) != 1 || !reflect.DeepEqual(rows[0], head) {
			t.Fatalf("view changed records: %v %v", rows, e)
		}
		return nil
	})
	unavailable := reader
	unavailable.Resolve = func(context.Context, []bc.SourceFile) ([]json.RawMessage, error) {
		return nil, errors.New("private worker error")
	}
	got, err = read(unavailable, who, request)
	if err != nil || got.Revision == nil || len(got.Findings) == 0 || got.ModelApiJson != nil {
		t.Fatal("lost findings on projection failure", got, err)
	}
	revoked := reader
	revoked.Resolve = func(ctx context.Context, f []bc.SourceFile) ([]json.RawMessage, error) {
		enrolled = false
		return reader.Resolve(ctx, f)
	}
	deny(revoked, who, request)
	enrolled = true
	changed := reader
	changed.Resolve = func(ctx context.Context, f []bc.SourceFile) ([]json.RawMessage, error) {
		head.Offer = "rotated-offer"
		save(head.ID)
		return reader.Resolve(ctx, f)
	}
	deny(changed, who, request)
}
