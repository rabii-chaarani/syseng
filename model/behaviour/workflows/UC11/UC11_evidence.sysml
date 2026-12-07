package SysengUC11Evidence {
    private import ScalarValues::*;

    item def TestLink {
        doc /* One supported test action and the changed file or behaviour that justifies it. */
        attribute testId : String;
        attribute basis : String;
    }

    item def PathTestEvidence {
        doc /* Evidence for one changed path, including a deletion recorded by the change.
               Each gap names the missing evidence for its action. */
        attribute path : String;
        ref updateLinks : TestLink[*];
        ref runLinks : TestLink[*];
        attribute updateGaps : String[*];
        attribute runGaps : String[*];
    }

    item def ResolutionGap {
        doc /* An unresolved submitted path and the reason resolution failed. */
        attribute path : String;
        attribute reason : String;
    }

    item def ChangeEvidence {
        doc /* The identified repository state, with one evidence record per resolvable
               path. Records may also cover paths outside the submitted selection. */
        attribute stateId : String;
        ref paths : PathTestEvidence[*];
        ref pathFailures : ResolutionGap[*];
        attribute unavailableReason : String[0..1];
    }

    item def SelectedTest {
        doc /* A test appears once in its action list with all supporting bases. */
        attribute testId : String;
        attribute bases : String[*];
    }
}
