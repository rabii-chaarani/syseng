package broker

import "testing"

func TestPlanningRefusesPilotBeforeSidecar(t *testing.T) {
	path := "/private/var/db/syseng-codebasegraph-needs/records/state.sqlite"
	release, err := holdPlanningStoreOwner(t.Context(), path)
	if release != nil {
		release()
	}
	if err == nil || err.Error() != "managed records require the protected opener" {
		t.Fatalf("missing planning preflight: %v", err)
	}
}
