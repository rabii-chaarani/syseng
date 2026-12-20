package SysengUC01ScenarioRecords {
    private import ScalarValues::Boolean;
    private import ScalarValues::Integer;
    private import SequenceFunctions::*;
    private import SysengWorkflowContracts::*;
    private import SysengUC01Drafts::HasText;
    private import SysengUC01Drafts::SameRevision;
    private import SysengUC01EarlyObservations::UC01EarlyTarget;
    private import SysengUC01EarlyObservations::IsIdentifiedEarlyTarget;
    private import SysengUC01ScenarioAgreement::UC01AcceptedEarlyScenario;
    private import SysengUC01ScenarioAgreement::SameScenarioReviewer;
    private import SysengUC01ScenarioAgreement::SameScenarioTerms;
    private import SysengUC01ScenarioAgreement::UC01VerifiedEarlyScenario;
    private import SysengUC01ScenarioTerms::UC01EarlyScenarioProposal;
    private import SysengUC01ScenarioAgreementEvidence::*;

    item def UC01CheckedScenarioOffer {
        doc /* An independent Design Control offer witness for the authorized
               reviewer, exact checked draft and ModelAdapter preflight. */
        item scope : UC01ScenarioReviewScope;
        attribute validationSequence : Integer {
            doc /* The owner ledger's accepted validation sequence at this
                   exact offer; it is retained across retirements. */
        }
        item proposal : UC01EarlyScenarioProposal;
        item verified : UC01VerifiedEarlyScenario;
    }

    item def UC01ScenarioAgreementRecord {
        doc /* Project Records holds the exact review scope and any accepted
               evidence or retirement tombstone. The gateway returns the record
               to an early caller's owner only through its live authorized read. */
        item review : UC01ScenarioReviewScope;
        item checkedOffer : UC01CheckedScenarioOffer[0..1] default = ();
        item accepted : UC01AcceptedEarlyScenario[0..1] default = ();
        item retiredBy : UC01ScenarioAgreementRetirement[0..1] default = ();
    }

    item def UC01ScenarioAgreementChange {
        doc /* Compare at the expected review, or against absence for initial
               issue. Supply one issue, acceptance or retirement. The protected review and withdrawal
               workflows provide the authority and never take this item as JSON. */
        item expected : UC01ScenarioReviewScope[0..1] default = ();
        item issueOffer : UC01ScenarioReviewScope[0..1] default = ();
        item acceptAgreement : UC01AcceptedEarlyScenario[0..1] default = ();
        item retireAgreement : UC01ScenarioAgreementRetirement[0..1] default = ();
    }

    item def UC01ScenarioAgreementUpdates {
        doc /* An ordered batch of exact changes in the existing gateway
               record update. A committed design change and every affected
               retirement become visible together. */
        item changes : UC01ScenarioAgreementChange[1..*] ordered;
        item checkedOffers : UC01CheckedScenarioOffer[0..*] {
            doc /* Gateway-attached witnesses from checked protected review
                   preparation, independently of the requested compare keys. */
        }
        item retirementWitnesses : UC01ScenarioAgreementRetirement[0..*] {
            doc /* Gateway reads the owner-ordered invalidation witness from
                   Design Control's lifecycle after the authorized result. */
        }
    }

    calc def IsEngineerInScenarioProject {
        doc /* Trust the engineer principal and project from the broker. */
        in ref caller : AuthenticatedCaller;
        in ref review : UC01ScenarioReviewScope;
        return attribute allowed : Boolean = caller.role == CallerRole::engineer and
            HasText(caller.principalId) and HasText(caller.projectId) and caller.projectId == review.reviewer.projectId;
    }

    calc def MatchesIssuedScenarioAgreement {
        doc /* A scenario acceptance must correspond to the independently
               verified terms actually issued on that exact current offer. */
        in ref live : UC01ScenarioAgreementRecord;
        in ref agreement : UC01AcceptedEarlyScenario;
        return attribute matches : Boolean = live.checkedOffer->notEmpty() and
            IsCurrentScenarioReview(live.review, live.checkedOffer.scope.offer, live.checkedOffer.scope.reviewer) and
            IsCurrentScenarioAgreement(live.review, agreement) and
            SameScenarioTerms(live.checkedOffer.verified.terms, agreement.verified.terms);
    }

    calc def CompareScenarioAgreementChange {
        doc /* An authenticated owner-ordered Project Records compare. A replay
               returns the existing outcome. A conflict keeps existing evidence.
               The store atomically applies only a matching accepted change. */
        in ref caller : AuthenticatedCaller;
        in ref live : UC01ScenarioAgreementRecord[0..1];
        in ref change : UC01ScenarioAgreementChange;
        in ref retirementWitness : UC01ScenarioAgreementRetirement[0..1];
        return attribute outcome : UC01ScenarioAgreementOutcome =
            if live->isEmpty() or change.issueOffer->notEmpty() or change.expected->isEmpty() or
                not IsEngineerInScenarioProject(caller, live.review) or
                not IsCurrentScenarioReview(live.review, change.expected.offer, change.expected.reviewer) or
                change.acceptAgreement->isEmpty() == change.retireAgreement->isEmpty()
            ? UC01ScenarioAgreementOutcome::unavailable else
            if change.retireAgreement->notEmpty() ?
                (if MatchesRetirementWitness(live.review, retirementWitness, change.retireAgreement) and
                    (live.retiredBy->isEmpty() or MatchesRetirementWitness(live.review, live.retiredBy, change.retireAgreement)) ?
                    UC01ScenarioAgreementOutcome::retired else UC01ScenarioAgreementOutcome::unavailable)
            else if live.retiredBy->notEmpty() or
                not SameScenarioReviewer(live.review.reviewer, caller, caller.projectId) or
                not MatchesIssuedScenarioAgreement(live, change.acceptAgreement)
                ? UC01ScenarioAgreementOutcome::unavailable
            else if live.accepted->isEmpty() ? UC01ScenarioAgreementOutcome::recorded
            else if IsRepeatedScenarioAgreement(live.review, live.accepted, change.acceptAgreement) ?
                UC01ScenarioAgreementOutcome::duplicate else UC01ScenarioAgreementOutcome::unavailable;
    }

    calc def ReadScenarioAgreementAuthority {
        doc /* Read only the current project record keyed by the exact early
               attempt's revision and qualified scenario. This result grants
               no permission to launch. */
        in ref caller : AuthenticatedCaller;
        in ref target : UC01EarlyTarget;
        in ref live : UC01ScenarioAgreementRecord[0..1];
        return ref authority : UC01ScenarioAgreementRecord[0..1] =
            if live->notEmpty() and live.retiredBy->isEmpty() and live.accepted->notEmpty() and
                IsEngineerInScenarioProject(caller, live.review) and IsIdentifiedEarlyTarget(target) and
                MatchesIssuedScenarioAgreement(live, live.accepted) and
                SameRevision(target.revision, live.review.offer.draft.revision) and
                target.scenarioId == live.accepted.verified.terms.request.scenarioName
            ? live else ();
    }
}
