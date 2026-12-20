package main

import (
	"database/sql"
	"slices"
	"strings"

	"github.com/rabii-chaarani/syseng/planning/internal/acceptance"
)

const (
	nativeR2    = "80189ac513f5fab0599f8e478b017895d9f927080e265ca41525f47e5bed22b7"
	nativeMacR1 = "31fd70f742fab6565fdbef1b3968e293f4c46a846664d632ef7dd227cf2bc4dd"
	nativePlan  = "1624095a43f86073e2fe49505bbe95e500faee362cefc377f3408422b53d0057"
)

// The original receipt gate resolves lineage at the parent. Check both
// independently recorded R2 approvals before using that rule.
func nativeApproved(tx *sql.Tx, scope string) bool {
	m, err := metadata(tx)
	if err != nil || m["plan_sha256"] != nativePlan || fingerprint([]byte(m["amendment.DesktopDeployment.UC01.NativeMac.R1"])) != nativeMacR1 {
		return false
	}
	prefix := "amendment." + scope + "."
	for key := range m {
		if strings.HasPrefix(key, prefix) && key != prefix+"R2" && key != prefix+"red.R2" {
			return false
		}
	}
	return fingerprint([]byte(m[prefix+"R2"])) == nativeR2 && fingerprint([]byte(m[prefix+"red.R2"])) == nativeR2
}

func nativePair(tx *sql.Tx, n acceptance.NativeBinding) bool {
	green, err := readTask(tx, n.Task)
	if err != nil || !nativeRow(green, n, "green") || green.ImplementationTask != nil {
		return false
	}
	red, err := readTask(tx, n.Task+".red")
	if err != nil || !nativeRow(red, n, "red") || red.ImplementationTask == nil || *red.ImplementationTask != n.Task {
		return false
	}
	var linked bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM prerequisites WHERE task_id=? AND prerequisite_id=?)", green.ID, red.ID).Scan(&linked)
	return err == nil && linked
}

func nativeRow(t taskView, n acceptance.NativeBinding, phase string) bool {
	return t.Phase != nil && *t.Phase == phase && t.WorkItem == "DesktopDeployment" &&
		t.Outcome == n.Behavior && t.ExpectedBehavior != nil && *t.ExpectedBehavior == n.Behavior &&
		slices.Equal(t.ModelElements, []string{"MacOSManagedFirstNeeds"}) && len(t.VerificationCases) == 0
}
