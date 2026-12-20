package broker_test

import (
	"context"
	"encoding/json"
	"slices"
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

type deliveryCase struct {
	name, termination, actual, want string
	launch                          bool
}

func TestLinkedCheckDelivery(t *testing.T) {
	for _, tc := range []deliveryCase{
		{"pass", "exit 0", "build", "passed", true}, {"fail", "exit 1", "build", "failed", true},
		{"wrong actual", "exit 0", "other", "inconclusive", true}, {"unknown actual", "exit 0", "", "inconclusive", true},
		{"interrupted", "interrupted", "build", "inconclusive", true},
		{"denied", "", "", "inconclusive", false}, {"unregistered", "", "", "inconclusive", false},
		{"wrong build", "", "", "inconclusive", false}, {"wrong scope", "", "", "inconclusive", false},
		{"disabled", "", "", "", false}, {"canceled", "exit 0", "build", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) { runDelivery(t, tc) })
	}
}

func runDelivery(t *testing.T, tc deliveryCase) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	calls := new(atomic.Int32)
	c, request := deliveryRegistration(t, tc, cancel, calls)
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
	checkDeliveryReply(t, tc, data, err)
	if _, err := handle(verified, c.Caller, payload); err == nil {
		t.Fatal("replayed ingress")
	}
	if (calls.Load() == 1) != tc.launch || calls.Load() > 1 {
		t.Fatalf("launch count %d", calls.Load())
	}
}

func deliveryRegistration(t *testing.T, tc deliveryCase, cancel context.CancelFunc, calls *atomic.Int32) (gateway.LinkedCheck, api.VerifyLinkedBehaviour) {
	c, request := registeredCheck()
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
	return c, request
}

func checkDeliveryReply(t *testing.T, tc deliveryCase, data json.RawMessage, err error) {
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
}
