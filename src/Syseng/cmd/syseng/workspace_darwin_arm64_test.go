//go:build workspace && cgo

package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	pr "github.com/rabii-chaarani/syseng/src/Syseng/broker/projectRecords"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestWorkspaceRequiresPinnedEnrollment(t *testing.T) {
	t.Setenv("SYSENG_ENABLE_WORKSPACE", "1")
	for _, args := range [][]string{{"workspace"}, {"workspace", "-config", "agent.json"}, {"workspace", "other-design"}} {
		if err := run(args); !errors.Is(err, errEnrollment) {
			t.Fatalf("%v: expected refusal at the enrollment boundary, got %v", args, err)
		}
	}
}

func TestWorkspaceEnrolledLaunch(t *testing.T) {
	for _, flag := range []string{"WORKSPACE", "NATIVE_DESIGN", "STANDALONE_DESIGN", "NATIVE_UC14", "REVIEW_EVIDENCE"} {
		t.Setenv("SYSENG_ENABLE_"+flag, "1")
	}
	t.Setenv("SYSENG_ENABLE_GOVERNED_DRAFT", "0")
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	var d examinationDeployment
	d.Host.Enabled = true
	d.Host.ProfileID = "installed-codex"
	d.Host.SysMLExecutable = "/usr/bin/true"
	d.Host.RecordsPath = filepath.Join(root, "project.sqlite")
	d.Host.Caller = api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "agent", Role: api.CallerRoleAgent}
	d.Index.Standalone = true
	d.Index.Scope.ProjectId = "project"
	d.Index.Scope.SnapshotId = "snapshot"
	for _, tool := range []string{"syseng_design", "syseng_examine_codebase", "syseng_validate_drafts"} {
		p := pr.CurrentAttemptPolicyConfig{Caller: d.Host.Caller, Operation: tool, RequiredTool: tool, PolicyRevision: "r1", StepPermits: true, Workflow: "Codebase", Step: "Model", RequiredStep: "Model"}
		if tool == "syseng_design" {
			p.Workflow, p.Step, p.RequiredStep = "NativeDesign", "Design", "Design"
		}
		d.Host.Policies = append(d.Host.Policies, p)
	}
	pin := func(name string, value any) (string, string) {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return path, fmt.Sprintf("%x", sha256.Sum256(data))
	}
	ep, ed, qp, qd := examinationPath, examinationDigest, qualificationPath, qualificationDigest
	defer func() { examinationPath, examinationDigest, qualificationPath, qualificationDigest = ep, ed, qp, qd }()
	examinationPath, examinationDigest = pin("project.json", d)
	qualificationPath, qualificationDigest = pin("qualification.json", map[string]string{"Design": "selected"})
	cfg, selected, err := workspaceEnrollment()
	if err != nil || selected != "selected" || fmt.Sprintf("%x", sha256.Sum256(cfg.StandaloneQualification)) != qualificationDigest {
		t.Fatal("viewer lost the exact enrolled qualification", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	source, err := pr.OpenPolicyStore(ctx, d.Host.RecordsPath)
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	if err := source.InitializeCurrentPolicies(ctx, d.Host.Policies); err != nil {
		t.Fatal(err)
	}
	engineer := api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}
	initial, err := source.ReadWorkspaceSelection(ctx, engineer)
	if err != nil {
		t.Fatal(err)
	}
	var prompts atomic.Int32
	confirm := func(_ context.Context, who api.AuthenticatedCaller, design string, change *api.ReplaceApprovalPoints) error {
		count := prompts.Add(1)
		if who != engineer || design != "selected" || (count == 1) != (change == nil) {
			return errors.New("wrong prompt")
		}
		if change != nil && (change.ExpectedRevision != initial.PolicyRevision || change.Selection.Preset != api.ReviewPresetAutonomous) {
			return errors.New("wrong settings")
		}
		return nil
	}
	open := func(link string) bool {
		defer cancel()
		u, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		send := func(action, key, body string, status int, out any) {
			t.Helper()
			req, err := http.NewRequestWithContext(ctx, "POST", u.JoinPath("api", action).String(), strings.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Origin", "http://"+u.Host)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+key)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if res.StatusCode != status || out != nil && json.NewDecoder(res.Body).Decode(out) != nil {
				t.Fatalf("%s returned %d", action, res.StatusCode)
			}
		}
		var auth struct{ Session string }
		send("pair", u.Fragment, "{}", 200, &auth)
		var info struct {
			DesignID string
			CanEdit  bool
		}
		send("readApprovalPoints", auth.Session, "{}", 200, &info)
		if info.DesignID != "selected" || !info.CanEdit {
			t.Fatal("wrong project")
		}
		change := api.ReplaceApprovalPoints{ExpectedRevision: initial.PolicyRevision, Selection: api.ApprovalSelection{Preset: api.ReviewPresetAutonomous, Points: []string{}}}
		data, err := json.Marshal(change)
		if err != nil {
			t.Fatal(err)
		}
		send("replaceApprovalPoints", auth.Session, string(data), 200, nil)
		if err := os.WriteFile(qualificationPath, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		send("readApprovalPoints", auth.Session, "{}", 503, nil)
		return true
	}
	if err := launchWorkspace(ctx, confirm, func() bool { return true }, open); err != nil {
		t.Fatal(err)
	}
	after, err := source.ReadWorkspaceSelection(t.Context(), engineer)
	if err != nil || prompts.Load() != 2 || after.Selection.Preset != api.ReviewPresetAutonomous {
		t.Fatal("expected independent settings confirmation", err, prompts.Load())
	}
}
