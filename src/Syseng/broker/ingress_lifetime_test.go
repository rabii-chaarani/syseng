package broker_test

import (
	"context"
	"encoding/json"
	"testing"

	bc "github.com/rabii-chaarani/syseng/src/Syseng/broker/contracts"
	"github.com/rabii-chaarani/syseng/src/Syseng/broker/internal/engineeradmission"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestLinkedCheckAdmissionIsOneShot(t *testing.T) {
	for _, state := range []string{"active", "retired", "canceled"} {
		t.Run(state, func(t *testing.T) { testAdmissionLifetime(t, state) })
	}
}

func testAdmissionLifetime(t *testing.T, state string) {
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
	switch state {
	case "retired":
		retire()
	case "canceled":
		cancel()
	}
	for range 2 {
		a.Execute(t.Context(), c.Target)
	}
	cancel()
	retire()
	if (state != "active" && launched != 0) || (state == "active" && launched != 1) {
		t.Errorf("state=%s launches=%d", state, launched)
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

func TestDetachedInvestigationExpiresWithIngress(t *testing.T) {
	caller := api.AuthenticatedCaller{PrincipalId: "e", ProjectId: "p", Role: api.CallerRoleEngineer}
	payload, err := json.Marshal(api.InvestigateFeature{Model: api.ModelSelection{SnapshotKey: "s", ModelEntry: "model/main.sysml"}})
	if err != nil {
		t.Fatal(err)
	}
	verified, retire := engineeradmission.WithVerifiedIngress(t.Context(), caller, payload)
	detached, cancel := context.WithCancel(context.WithoutCancel(verified))
	defer cancel()
	bound, release, err := engineeradmission.BindInvestigation(detached, caller, payload)
	retire()
	if err != nil {
		return
	}
	defer release()
	if _, _, err := engineeradmission.ConsumeInvestigation(bound, payload); err == nil {
		t.Fatal("retired investigation accepted")
	}
}
