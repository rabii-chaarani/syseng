package SysengUC01ScenarioProducerVerification {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC01Drafts::UC01Actor;
    private import SysengUC01Drafts::UC01ApprovalReply;
    private import SysengUC01Drafts::UC01Decision;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01EarlyObservations::UC01EarlyStart;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreement::UC01EarlyScenarioReview;
    private import SysengUC01ScenarioAgreementEvidence::*;
    private import SysengUC01ScenarioRecords::*;
    private import VerificationCases::VerdictKind;

    item def ProducerScopedRead {
        doc /* The observation of a completed scoped read. Its result can be empty. */
        item authority : UC01ScenarioAgreementRecord[0..1];
    }

    item def ProducerOmissionObservation {
        doc /* Observe both results of a protected decision that omitted agreement. */
        item ordinaryVote : UC01ApprovalReply[0..1];
        item scenarioAgreement : UC01EarlyScenarioReview[0..1];
    }

    item def ProducerStartObservation {
        doc /* Observe the start boundary after the no-intent invocation settles. */
        item started : UC01EarlyStart[0..1];
    }

    item def ProducerNoIntentObservation {
        doc /* Observe refusal of an invocation with an active agreement and absent intent. */
        item currentAgreement : UC01AcceptedEarlyScenario[0..1];
        attribute outcome : UC01Outcome;
        item startObservation : ProducerStartObservation[0..1];
    }

    item def ScenarioProducerObservations {
        doc /* Separate controlled observations of issuance, decision, commit
               and scoped readback, including the replay and no-intent controls. */
        item before : ProducerScopedRead[0..1];
        item pending : UC01ScenarioAgreementRecord[0..1];
        item accepted : UC01AcceptedEarlyScenario[0..1];
        attribute commit : UC01ScenarioAgreementOutcome;
        item readback : UC01ScenarioAgreementRecord[0..1];
        attribute replay : UC01ScenarioAgreementOutcome;
        item afterReplay : UC01ScenarioAgreementRecord[0..1];
        item omission : ProducerOmissionObservation[0..1];
        item staleReadback : ProducerScopedRead[0..1];
        item foreignReadback : ProducerScopedRead[0..1];
        item retiredReadback : ProducerScopedRead[0..1];
        item withoutIntent : ProducerNoIntentObservation[0..1];
    }

    calc def ProducerReadbacksMatch {
        doc /* Both governed reads preserve the one accepted issued scenario. */
        in ref observations : ScenarioProducerObservations;
        return attribute matches : Boolean =
            observations.readback->notEmpty() and observations.afterReplay->notEmpty() and
            observations.readback.retiredBy->isEmpty() and observations.afterReplay.retiredBy->isEmpty() and
            observations.readback.accepted->notEmpty() and observations.afterReplay.accepted->notEmpty() and
            observations.readback.checkedOffer->notEmpty() and observations.afterReplay.checkedOffer->notEmpty() and
            observations.readback.checkedOffer.validationSequence == observations.pending.checkedOffer.validationSequence and
            observations.afterReplay.checkedOffer.validationSequence == observations.pending.checkedOffer.validationSequence and
            MatchesIssuedScenarioAgreement(observations.readback, observations.accepted) and
            MatchesIssuedScenarioAgreement(observations.afterReplay, observations.accepted) and
            IsRepeatedScenarioAgreement(observations.pending.review, observations.accepted,
                observations.readback.accepted) and
            IsRepeatedScenarioAgreement(observations.pending.review, observations.readback.accepted,
                observations.afterReplay.accepted);
    }

    calc def EmptyScopedReadObserved {
        doc /* A verified empty read requires the read observation itself. */
        in ref observed : ProducerScopedRead[0..1];
        return attribute empty : Boolean = observed->notEmpty() and observed.authority->isEmpty();
    }

    calc def ScenarioProducerVerdict {
        doc /* Assess the producer prerequisite without claiming a native run. */
        in ref observations : ScenarioProducerObservations;
        return attribute verdict : VerdictKind =
            if EmptyScopedReadObserved(observations.before) and observations.pending->notEmpty() and
                observations.pending.checkedOffer->notEmpty() and observations.pending.accepted->isEmpty() and
                observations.pending.retiredBy->isEmpty() and
                observations.accepted->notEmpty() and observations.commit == UC01ScenarioAgreementOutcome::recorded and
                observations.replay == UC01ScenarioAgreementOutcome::duplicate and
                ProducerReadbacksMatch(observations) and
                observations.omission->notEmpty() and observations.omission.ordinaryVote->notEmpty() and
                observations.omission.ordinaryVote.choice == UC01Decision::approve and
                observations.omission.ordinaryVote.responder == UC01Actor::engineer and
                observations.omission.ordinaryVote.offerId == observations.pending.review.offer.offerId and
                observations.omission.ordinaryVote.draftId == observations.pending.review.offer.draft.draftId and
                observations.omission.scenarioAgreement->isEmpty() and
                EmptyScopedReadObserved(observations.staleReadback) and
                EmptyScopedReadObserved(observations.foreignReadback) and
                EmptyScopedReadObserved(observations.retiredReadback) and
                observations.withoutIntent->notEmpty() and
                observations.withoutIntent.currentAgreement->notEmpty() and
                IsRepeatedScenarioAgreement(observations.pending.review, observations.accepted,
                    observations.withoutIntent.currentAgreement) and
                observations.withoutIntent.outcome == UC01Outcome::rejected and
                observations.withoutIntent.startObservation->notEmpty() and
                observations.withoutIntent.startObservation.started->isEmpty()
            ? VerdictKind::pass else VerdictKind::fail;
    }

    analysis def CheckProtectedScenarioAgreementProducer {
        doc /* Complete the modeled producer prerequisite for exact-draft
               approval and a separately authorized early simulation. */
        subject system : Syseng;
        in item observations : ScenarioProducerObservations;
        objective { doc /* Evaluate the exact agreement, receipt and independent scoped readbacks. */ }
        return verdict : VerdictKind = ScenarioProducerVerdict(observations);
    }

    dependency modeledScenarioProducerPrerequisite
        from CheckProtectedScenarioAgreementProducer
        to SysengUC01Verification::VerifyApprovalOfTheExactDraft, SysengUC01Verification::VerifySimulationTiming;
}
