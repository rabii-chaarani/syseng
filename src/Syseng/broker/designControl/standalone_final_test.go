package designcontrol

import (
	"context"
	"crypto/sha256"
	"fmt"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	st "github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/standalone"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
	"testing"
)

func finalSessionFixture(t *testing.T) StandaloneFinal {
	t.Helper()
	f := StandaloneFinal{Reviewer: api.AuthenticatedCaller{ProjectId: "project", PrincipalId: "local-engineer", Role: api.CallerRoleEngineer}}
	q := &f.Qualification
	q.Design = "design"
	parts := [][]api.UC01ModelPart{{api.UC01ModelPartNeedsAndUseCases}, {api.UC01ModelPartNeedsAndUseCases}, {api.UC01ModelPartRequirements}, {api.UC01ModelPartArchitectureAndInterfaces, api.UC01ModelPartBehaviour}, {api.UC01ModelPartVerificationCases}}
	var inputs []string
	for i, stage := range st.Stages()[:5] {
		file := bc.SourceFile{Path: fmt.Sprintf("stage%d.sysml", i), Contents: "test"}
		r := st.Revision{ID: fmt.Sprintf("r%d", i), Stage: stage, Status: "approved", Reviewer: "local-engineer", Offer: fmt.Sprintf("o%d", i), Files: []bc.SourceFile{file}, Inputs: inputs}
		r.Fingerprint = designDigest([]any{q.Design, stage, inputs, r.Files})
		q.Files = append(q.Files, st.Artifact{Path: file.Path, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(file.Contents))), Parts: parts[i]})
		inputs = append(inputs, r.ID)
		f.History = append(f.History, r)
		q.Revision, q.Fingerprint = r.ID, r.Fingerprint
	}
	expected := map[string]string{"result": "correct"}
	q.Scenarios = []st.Scenario{{Name: "Scenario", Inputs: "test", Schedule: "declared", Expected: expected}}
	return f
}

func TestStandaloneFinalRecovery(t *testing.T) {
	f := finalSessionFixture(t)
	q := &f.Qualification
	expected := q.Scenarios[0].Expected
	runs, votes := 0, 0
	f.Check = func(_ context.Context, files []bc.SourceFile, run bool) ([]map[string]string, error) {
		if len(files) != 5 {
			t.Fatal("partial assembly")
		}
		if run {
			runs++
			return []map[string]string{expected}, nil
		}
		return nil, nil
	}
	var stored st.Checkpoint
	f.Save = func(previous, next st.Checkpoint) error {
		if previous.Key != stored.Key {
			t.Fatal("stale save")
		}
		stored = next
		return nil
	}
	f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
		votes++
		if votes == 1 {
			if stage != "Standalone scenario agreement" {
				t.Fatal(stage)
			}
			return "approved", nil
		}
		if stage != "Final validation" {
			t.Fatal(stage)
		}
		if votes == 2 {
			return "", nil
		}
		if votes == 3 {
			return "approved", nil
		}
		return "confirmed", nil
	}
	if phase, e := f.Review(t.Context()); e != nil || phase != "presented" {
		t.Fatalf("offer %s %v %s", phase, e, stored.Phase)
	}
	f.Current = stored
	if _, e := f.Review(t.Context()); e == nil || stored.Phase != "presented" {
		t.Fatal("ordinary vote closed final")
	}
	if phase, e := f.Review(t.Context()); e != nil || phase != "complete" || stored.Phase != "complete" {
		t.Fatalf("settlement %s %v", phase, e)
	}
	if phase, e := f.Review(t.Context()); e != nil || phase != "complete" || runs != 1 || votes != 4 {
		t.Fatal("replayed decision or simulation")
	}
	reply := statusReply(q.Design, f.History[4], "Final validation")
	if ApplyStandaloneCheckpoint(&reply, stored, "project") != nil || reply.Outcome != api.UC01OutcomeComplete || reply.Standalone.NextStage != "" {
		t.Fatal("lost completion")
	}
	if ApplyStandaloneCheckpoint(&reply, stored, "foreign") == nil {
		t.Fatal("foreign checkpoint accepted")
	}
}

func TestStandaloneFinalRejectsUnboundEvidence(t *testing.T) {
	for _, name := range []string{"empty", "foreign", "stale", "missing file", "duplicate", "agent", "changed expectation", "lost write", "declined"} {
		t.Run(name, func(t *testing.T) {
			f := finalSessionFixture(t)
			q := &f.Qualification
			checks, votes := 0, 0
			switch name {
			case "empty":
				q.Scenarios = nil
			case "foreign":
				q.Design = "foreign"
			case "stale":
				q.Revision = "old"
			case "missing file":
				q.Files = q.Files[1:]
			case "duplicate":
				q.Scenarios = append(q.Scenarios, q.Scenarios[0])
			case "agent":
				f.Reviewer.Role = api.CallerRoleAgent
			case "changed expectation":
				q.Scenarios[0].Expected["result"] = "wrong"
			}
			f.Save = func(previous, next st.Checkpoint) error {
				if name == "lost write" {
					return context.Canceled
				}
				return nil
			}
			f.Check = func(_ context.Context, _ []bc.SourceFile, run bool) ([]map[string]string, error) {
				checks++
				if run {
					return []map[string]string{{"result": "correct"}}, nil
				}
				return nil, nil
			}
			f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
				votes++
				if stage == "Final validation" {
					t.Fatal("invalid evidence reached final review")
				}
				if name == "declined" {
					return "withheld", nil
				}
				return "approved", nil
			}
			result, err := f.Review(t.Context())
			if name == "declined" {
				if result != "declined" || err != nil || votes != 1 || checks != 1 {
					t.Fatal("declined review advanced")
				}
				return
			}
			if err == nil || result == "complete" {
				t.Fatal("invalid evidence accepted")
			}
			if name != "changed expectation" && name != "lost write" && votes != 0 {
				t.Fatal("unsafe offer")
			}
			if name == "lost write" && checks != 1 {
				t.Fatal("simulation ran without committed agreement")
			}
		})
	}
}

func TestStandaloneFinalRequiresCurrentObservations(t *testing.T) {
	f := finalSessionFixture(t)
	f.Check = func(context.Context, []bc.SourceFile, bool) ([]map[string]string, error) {
		return []map[string]string{{"result": "correct"}}, nil
	}
	f.Prompt = func(_ context.Context, _, stage, _, _ string, _ []bc.SourceFile) (string, error) {
		if stage == "Final validation" {
			return "confirmed", nil
		}
		return "approved", nil
	}
	f.Save = func(st.Checkpoint, st.Checkpoint) error { return nil }
	if phase, err := f.Review(t.Context()); err != nil || phase != "complete" {
		t.Fatalf("valid completion failed: %v, %v", phase, err)
	}
	f.Current.Outcomes = nil
	if phase, err := f.Review(t.Context()); err == nil || phase == "complete" {
		t.Fatal("missing simulation observations retained a completed verdict")
	}
}
