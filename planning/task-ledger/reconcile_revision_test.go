package main

import "testing"

func TestChangedBehaviourRetainsOwnerAndRewiresConsumer(t *testing.T) {
	path, root, _ := replaceClaimedBehavior(t)
	mustReject(t, path, "", "resume", originalBehaviorRed, "--agent", "worker")

	writeBehaviorProcedure(t, root, "original")
	adoptPlanRoot(t, path, root)
	mustManage(t, path, "resume", originalBehaviorRed, "--agent", "worker")
}

func TestReleasedBehaviorOwnerCannotResumeReactivatedVersion(t *testing.T) {
	path, root, successor := replaceClaimedBehavior(t)
	mustManage(t, path, "release", successor, "--agent", "worker")

	writeBehaviorProcedure(t, root, "original")
	adoptPlanRoot(t, path, root)
	mustReject(t, path, "resume requires an active claim by this owner", "resume", originalBehaviorRed, "--agent", "worker")
}

func replaceClaimedBehavior(t *testing.T) (string, string, string) {
	t.Helper()
	path, root := subtaskFixture(t), testPlanRoot(t)
	installBehaviorTasks(t, path)
	writeBehaviorProcedure(t, root, "original")
	migrate(t, path, root)
	mustManage(t, path, "claim", originalBehaviorRed, "--agent", "worker")
	successor := replaceBehaviorProcedure(t, path, root)
	view := showReconciledTask(t, path, successor)
	if view.Agent == nil || *view.Agent != "worker" || view.State != "claimed" || view.Suspended {
		t.Fatalf("lost owner after new manifest adoption: %+v", view)
	}
	return path, root, successor
}
