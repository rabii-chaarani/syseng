package SysengUC01StandaloneReview {
    private import ScalarValues::*;
    private import SysengWorkflowContracts::AuthenticatedCaller;
    private import SysengWorkflowContracts::CallerRole;

    enum def ReviewDisposition {
        doc /* Result of a protected selection transaction or its readback. */
        enum outstanding;
        enum agreed;
        enum unknown;
        enum rejected;
    }

    item def ReviewEvent {
        doc /* Design Control correlates the authenticated command with a
               current Records offer. Only the owner reports durable results.
               A cancellation or declined selection supplies no agreement. */
        attribute reviewId : String;
        item caller : AuthenticatedCaller;
        attribute disposition : ReviewDisposition;
    }

    state def StandaloneSelection {
        doc /* One instance per immutable selection and assembly. Project Records
               serialises changes. Replacing terms retires the old selection.
               Only a current, reconciled selection can count towards final
               validation. Existing stage decisions are unaffected. */
        attribute currentId : String;
        item reviewer : AuthenticatedCaller;
        entry; then outstanding;
        state outstanding;
        state awaitingDecision;
        state reconciling;
        state agreed;
        state retired;

        transition present first outstanding
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::outstanding
            then awaitingDecision;
        transition settle first awaitingDecision
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::agreed
            then agreed;
        transition reconcile first awaitingDecision
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::unknown
            then reconciling;
        transition refuse first awaitingDecision
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::rejected
            then retired;
        transition recover first reconciling
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::agreed
            then agreed;
        transition noCommit first reconciling
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::rejected
            then retired;
        transition supersede first agreed
            accept signalData : ReviewEvent
            if CurrentEvent(currentId, reviewer, signalData) and
               signalData.disposition == ReviewDisposition::outstanding
            then retired;
    }

    calc def CurrentEvent {
        doc /* Correlate owner observations with the authenticated reviewer. */
        in attribute id : String;
        in ref reviewer : AuthenticatedCaller;
        in ref observed : ReviewEvent;
        return attribute current : Boolean =
            id != "" and id == observed.reviewId and
            reviewer.role == CallerRole::engineer and observed.caller.role == CallerRole::engineer and
            reviewer.projectId != "" and reviewer.principalId != "" and
            reviewer.projectId == observed.caller.projectId and
            reviewer.principalId == observed.caller.principalId;
    }

    dependency reviewOwner from StandaloneSelection to SysengDesignAndPlanning::DesignControl;
    dependency reviewStorage from StandaloneSelection to SysengProjectServices::ProjectRecords;
    dependency reviewChecks from StandaloneSelection::settle, StandaloneSelection::recover
        to SysengUC01StandaloneAgreement::MatchesSelection;
    dependency recoveryChecks from StandaloneSelection to SysengUC01Verification::VerifySimulationTiming;
}
