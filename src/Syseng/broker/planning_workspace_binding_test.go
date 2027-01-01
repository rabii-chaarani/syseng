package broker_test

import (
	"context"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	dc "github.com/rabii-chaarani/syseng/src/Syseng/broker/designControl"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func TestPlanningRequiresEnrolledQualification(t *testing.T) {
	d := broker.WorkspaceDelivery{
		Engineer: api.AuthenticatedCaller{Role: api.CallerRoleEngineer, PrincipalId: "engineer", ProjectId: "project"},
		Reviews:  dc.WorkspaceReviews{Enrolled: func(context.Context, api.AuthenticatedCaller) bool { return true }},
	}
	if _, err := d.WithQualification([]byte(`{"Design":"D"}`)); err == nil {
		t.Fatal("accepted unbound qualification")
	}
}

func TestPlanningBindingChecksLiveRecords(t *testing.T) {
	d, fixture := planningDeliveryFixture(t)
	ctx := t.Context()
	if _, err := d.WithQualification([]byte(`{"Design":"foreign"}`)); err == nil {
		t.Fatal("untrusted qualification")
	}
	if _, err := fixture.final.Review(ctx); err != nil {
		t.Fatal(err)
	}
	reader := *d.Reviews.Design
	reader.Enrolled = d.Reviews.Enrolled
	settings := fixture.final.Settings
	if _, err := reader.PlanningDesign(ctx, d.Engineer, settings); err != nil {
		t.Fatal(err)
	}
	other := d.Engineer
	other.PrincipalId = "other"
	if _, err := reader.PlanningDesign(ctx, other, settings); err == nil {
		t.Fatal("foreign reviewer")
	}
	settings.PolicyRevision = "retired"
	if _, err := reader.PlanningDesign(ctx, d.Engineer, settings); err == nil {
		t.Fatal("policy changed between reads")
	}

}
