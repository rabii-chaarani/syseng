package discovery

import (
	"testing"
)

func TestDiscoverFlagsIncompleteVerificationRecord(t *testing.T) {
	manifest := discoveryManifest(t, map[string]any{
		"id": "VC-UC02-01", "model": "ModelCaseOne", "owner": []string{"Syseng", "broker", "planning"},
		"path": []string{"tests", "UC02", "case_one_test.go"}, "procedure": "", "requirements": []string{"R-UC02-01"},
		"goTestPassed": true,
	})
	got, err := Discover([]Task{{ID: "Planning.UC02", Phase: "green", Group: "Planning", Cases: []string{"VC-UC02-01"}}}, manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Unresolved == "" || got[0].Owner != "Syseng.broker.planning" {
		t.Fatalf("incomplete verification record = %#v", got)
	}
}
