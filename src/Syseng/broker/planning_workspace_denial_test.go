package broker_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rabii-chaarani/syseng/src/Syseng/broker"
	api "github.com/rabii-chaarani/syseng/src/Syseng/contracts"
)

func checkDeliveryDenials(t *testing.T, d *broker.WorkspaceDelivery, run func() error, writes *int) {
	blocked := func(count int, message string) {
		t.Helper()
		if run() == nil || *writes != count {
			t.Fatal(message)
		}
	}
	permit := d.Authorize
	d.Authorize = func(context.Context, broker.DeliveryReview) error { return errors.New("denied") }
	blocked(1, "selection granted access")
	d.Authorize = permit
	tested, verdict := "other", api.UC01OutcomeAccepted
	d.Verify = func(context.Context, broker.DeliveryReview, string) (string, api.UC01Outcome, error) {
		return tested, verdict, nil
	}
	blocked(2, "wrong revision completed")
	tested, verdict = "delivered", api.UC01OutcomeFailed
	blocked(3, "failed tests completed")
	verdict = api.UC01OutcomeAccepted
	d.Verify = func(context.Context, broker.DeliveryReview, string) (string, api.UC01Outcome, error) {
		changeDeliveryPolicy(t, d)
		return tested, verdict, nil
	}
	blocked(4, "stale validation completed")
}
