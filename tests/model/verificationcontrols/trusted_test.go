package verificationcontrols

import (
	"github.com/rabii-chaarani/syseng/tests/model/internal/solver"

	"maps"
	"strings"
	"testing"
)

func TestUC02TrustedLifecycle(t *testing.T) {
	for _, schedule := range []string{"declared", "reverse"} {
		t.Run(schedule, func(t *testing.T) {
			flags := []string{"-trace", "-schedule", schedule}
			for _, receiver := range []string{"receiver", "cold", "wrongScope"} {
				flags = append(flags, "-instantiate", "UC02TrustedLifecycleControl::"+receiver)
			}
			flags = append(flags, "-action", "UC02TrustedLifecycleControl::drive", "-advance", "33")
			inputs := []string{uc02 + "trusted_evidence.sysml", uc02 + "trusted_settlement.sysml"}
			c := checked(t, solver.Read(t, "../"+uc02+"trusted_lifecycle.sysml"), flags, inputs, 1)[0]
			assertTrusted(t, c, `conflictingLiveViewRejected conflictingLivePinRejected confirmedClosure failureKeptCandidate
 mismatchedInitialCandidateRejected forgedRecoveryRejected recoveredClosure retriesHeldBetweenEffects
 remainingRetriesRefusedAfterRecovery queuedRetryWaitsForCurrentEvidence queuedRetryRunsAfterConfirmedFailure
 competingRetryHeld stableOwnerSurvivesRejectedForeignCall stableOpenOwnerQueuesAfterForeignCall
 competingRetriesRefusedAfterClosure substitutedCandidateRejected changedRetryRecordRejected coldReplayRejected
 coldDifferentInvocationRejected coldUncertainEffectRejected inputAbortReported freshUsesVerifiedWork
 replayKeptCandidate retryUsesOnlyRetainedWork staleLeftStateUnbound uncertaintyLeftStateUnbound
 unscopedRecoveryRejected verifiedRecoveryInstalled`, map[string]int{
				"evaluatingTrusted -> awaitingTrustedOutcome": 4, "evaluatingTrusted -> trustedComplete": 12,
				"applyingTrustedOutcome -> reconcilingTrustedEffect": 3, "trustedComplete -> closed": 1, "refuseSettledRetries -> closed": 4,
			})
			ignored := 0
			for _, line := range c.Lines {
				if strings.Contains(line, "consumed by no transition") {
					ignored++
				}
			}
			if ignored != 3 {
				t.Errorf("got %d ignored events, want 3", ignored)
			}
			for _, control := range []struct {
				action, observations string
				restored             int
			}{
				{"driveRecovery", "rejectedUnverified preservedUnresolved acceptedOriginalNonCommit retryUsesOriginalCandidate", 1},
				{"driveQueuedRecovery", "priorAcceptedAndQueueRestored closedWithAttributedRefusal", 1},
				{"driveLiveAbort", "unrelatedNoticesIgnored acceptedAbortKeptState", 0},
			} {
				t.Run(control.action, func(t *testing.T) {
					const scope = "UC02FencedSaveRecoveryControl::"
					flags := []string{"-trace", "-schedule", schedule, "-instantiate", scope + "original", "-instantiate", scope + "cold", "-action", scope + control.action, "-advance", "15"}
					c := checked(t, solver.Read(t, "../"+uc02+"fenced_save_recovery.sysml"), flags, append(inputs, uc02+"trusted_lifecycle.sysml"), 1)[0]
					assertTrusted(t, c, control.observations, map[string]int{
						"awaitingSubmission -> reconcilingTrustedEffect":     control.restored,
						"evaluatingTrusted -> awaitingTrustedOutcome":        1 + control.restored,
						"reconcilingTrustedEffect -> applyingTrustedOutcome": control.restored,
					})
				})
			}
		})
	}
}

func assertTrusted(t *testing.T, c check, names string, wantMoves map[string]int) {
	t.Helper()
	got, want := map[string]string{}, map[string]string{}
	for _, name := range strings.Fields(names) {
		want[name] = "true"
	}
	for _, p := range c.Values {
		if !strings.Contains(p.Name, ".") {
			got[p.Name] = p.Value
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("observations %v want %v", got, want)
	}
	moves := map[string]int{}
	for _, line := range c.Lines {
		if _, transition, ok := strings.Cut(line, "transition: "); ok {
			move, _, _ := strings.Cut(transition, " (event:")
			moves[strings.TrimSpace(move)]++
		}
	}
	for move, n := range wantMoves {
		if moves[move] != n {
			t.Errorf("%s ran %d times, want %d", move, moves[move], n)
		}
	}
}
