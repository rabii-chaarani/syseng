package broker_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/gateway"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	review "github.com/rabii-chaarani/syseng/src/Syseng/broker/modelReviewAndExecution/contracts"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func registeredCheck() (gateway.LinkedCheck, api.VerifyLinkedBehaviour) {
	c := gateway.LinkedCheck{
		Caller:     api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: "project"},
		Model:      api.ModelSelection{SnapshotKey: "model", ModelEntry: "model/system.sysml"},
		Repository: api.SnapshotSelection{SnapshotKey: "commit"},
		Behaviour:  "Order", Target: bc.VerificationTarget{CaseId: "case", ModelRevision: "rev", Criteria: "exit zero", CheckId: "registered", Functions: []string{"Order.Run"}, BuildId: "build"},
		Authorize: func(context.Context, string, bc.VerificationTarget) bool { return true },
		Assess: func(criteria string, e bc.EndedExecution) (review.VerificationVerdict, string) {
			if criteria == "exit zero" && e.Termination == "exit 0" {
				return review.VerificationVerdictPassed, ""
			}
			if e.Termination == "exit 1" {
				return review.VerificationVerdictFailed, ""
			}
			return review.VerificationVerdictInconclusive, "incomplete evidence"
		},
	}
	return c, api.VerifyLinkedBehaviour{Model: c.Model, Repository: c.Repository, Behaviour: c.Behaviour, CaseId: c.Target.CaseId, RequestedBuild: new("build")}
}

func TestLinkedCheckDelivery(t *testing.T) {
	for _, tc := range []struct {
		name, termination, actual, want string
		launch                          bool
	}{
		{"pass", "exit 0", "build", "passed", true}, {"fail", "exit 1", "build", "failed", true},
		{"wrong actual", "exit 0", "other", "inconclusive", true}, {"unknown actual", "exit 0", "", "inconclusive", true},
		{"interrupted", "interrupted", "build", "inconclusive", true},
		{"denied", "", "", "inconclusive", false}, {"unregistered", "", "", "inconclusive", false},
		{"wrong build", "", "", "inconclusive", false}, {"wrong scope", "", "", "inconclusive", false},
		{"disabled", "", "", "", false}, {"canceled", "exit 0", "build", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, request := registeredCheck()
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			var calls atomic.Int32
			c.Execute = func(ctx context.Context, target bc.VerificationTarget) bc.RunnerObservation {
				calls.Add(1)
				if target.CheckId != "registered" || target.BuildId != "build" || !slices.Equal(target.Functions, []string{"Order.Run"}) {
					t.Error("wrong target")
				}
				if tc.name == "canceled" {
					cancel()
				}
				ended := &bc.EndedExecution{Termination: tc.termination, Observations: []string{"b", "a", "b"}}
				if tc.actual != "" {
					ended.ActualBuild = &tc.actual
				}
				return bc.RunnerObservation{LaunchObservations: []string{"start"}, Ended: ended}
			}
			switch tc.name {
			case "wrong build":
				request.RequestedBuild = new("other")
			case "wrong scope":
				request.Repository.SnapshotKey = "other"
			case "denied":
				c.Authorize = func(context.Context, string, bc.VerificationTarget) bool { return false }
			case "unregistered":
				c.Execute = nil
			}
			handle := broker.NewLinkedCheckHandler(tc.name != "disabled", c)
			c.Target.Functions[0] = "changed"
			payload, _ := json.Marshal(request)
			verified, retire := engineeradmission.WithVerifiedIngress(ctx, c.Caller, payload)
			defer retire()
			if _, err := handle(ctx, c.Caller, payload); err == nil {
				t.Fatal("accepted unverified request")
			}
			if _, err := handle(verified, c.Caller, append(slices.Clone(payload), ' ')); err == nil {
				t.Fatal("accepted changed bytes")
			}
			data, err := handle(verified, c.Caller, payload)
			if tc.want == "" {
				if err == nil || len(data) != 0 {
					t.Fatalf("unexpected publication %s %v", data, err)
				}
			} else {
				var reply api.LinkedVerificationReply
				if err != nil || json.Unmarshal(data, &reply) != nil || string(reply.Verdict) != tc.want {
					t.Fatalf("reply %s, error %v", data, err)
				}
				if tc.want == "inconclusive" {
					if reply.Cause == nil || reply.TestedBuild != nil || reply.ModelRevision != nil {
						t.Fatalf("unattributed reply %+v", reply)
					}
					if tc.launch && !slices.Equal(reply.Observations, []string{"start", "b", "a", "b"}) {
						t.Fatalf("lost observations %v", reply.Observations)
					}
				} else if reply.TestedBuild == nil || *reply.TestedBuild != "build" || reply.ModelRevision == nil || *reply.ModelRevision != "rev" || !slices.Equal(reply.Observations, []string{"b", "a", "b"}) {
					t.Fatal("wrong attribution")
				}
			}
			if _, err := handle(verified, c.Caller, payload); err == nil {
				t.Fatal("replayed ingress")
			}
			if (calls.Load() == 1) != tc.launch || calls.Load() > 1 {
				t.Fatalf("launch count %d", calls.Load())
			}
		})
	}
}

func TestLinkedCheckProcess(t *testing.T) {
	if os.Getenv("SYSENG_TEST_LINKED_CHILD") == "1" {
		os.Exit(0)
	}
	c, request := registeredCheck()
	var calls atomic.Int32
	c.Execute = func(ctx context.Context, target bc.VerificationTarget) bc.RunnerObservation {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLinkedCheckProcess$")
		cmd.Env = append(os.Environ(), "SYSENG_TEST_LINKED_CHILD=1")
		if err := cmd.Run(); err != nil {
			t.Error(err)
			return bc.RunnerObservation{LaunchCause: new("failed")}
		}
		calls.Add(1)
		return bc.RunnerObservation{Ended: &bc.EndedExecution{Termination: "exit 0", ActualBuild: new("build"), Observations: []string{strconv.Itoa(cmd.Process.Pid)}}}
	}
	var seen sync.Map
	c.Authorize = func(_ context.Context, id string, _ bc.VerificationTarget) bool {
		_, dup := seen.LoadOrStore(id, true)
		return id != "" && !dup
	}
	handle := broker.NewLinkedCheckHandler(true, c)
	payload, _ := json.Marshal(request)
	var group sync.WaitGroup
	var processes sync.Map
	for range 2 {
		group.Go(func() {
			ctx, stop := context.WithTimeout(t.Context(), 8*time.Second)
			defer stop()
			verified, retire := engineeradmission.WithVerifiedIngress(ctx, c.Caller, payload)
			defer retire()
			data, err := handle(verified, c.Caller, payload)
			var result api.LinkedVerificationReply
			if err != nil || json.Unmarshal(data, &result) != nil || result.Verdict != "passed" || len(result.Observations) != 1 {
				t.Errorf("result %s %v", data, err)
				return
			}
			if _, dup := processes.LoadOrStore(result.Observations[0], true); dup {
				t.Error(errors.New("reused process evidence"))
			}
		})
	}
	group.Wait()
	if calls.Load() != 2 {
		t.Fatalf("launched %d checks", calls.Load())
	}
}

func TestLinkedCheckAdmissionIsOneShot(t *testing.T) {
	for _, state := range []string{"active", "retired", "canceled"} {
		c, request := registeredCheck()
		var launched int
		c.Execute = func(context.Context, bc.VerificationTarget) bc.RunnerObservation {
			launched++
			return bc.RunnerObservation{}
		}
		payload, _ := json.Marshal(request)
		ctx, cancel := context.WithCancel(t.Context())
		verified, retire := engineeradmission.WithVerifiedIngress(ctx, c.Caller, payload)
		a, err := c.Admit(verified, c.Caller, payload)
		if err != nil {
			t.Fatal(err)
		}
		if state == "retired" {
			retire()
		} else if state == "canceled" {
			cancel()
		}
		a.Execute(t.Context(), c.Target)
		a.Execute(t.Context(), c.Target)
		cancel()
		retire()
		if (state != "active" && launched != 0) || (state == "active" && launched != 1) {
			t.Errorf("state=%s launches=%d", state, launched)
		}
	}
}

func TestLinkedCheckDetachedIngressExpires(t *testing.T) {
	c, request := registeredCheck()
	c.Execute = func(context.Context, bc.VerificationTarget) bc.RunnerObservation {
		t.Error("launched after ingress retirement")
		return bc.RunnerObservation{}
	}
	payload, _ := json.Marshal(request)
	verified, retire := engineeradmission.WithVerifiedIngress(t.Context(), c.Caller, payload)
	admission, err := c.Admit(context.WithoutCancel(verified), c.Caller, payload)
	retire()
	if err == nil {
		admission.Execute(t.Context(), c.Target)
	}
}
