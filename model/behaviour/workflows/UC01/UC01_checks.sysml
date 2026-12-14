package SysengUC01Checks {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengApprovalEvidence::*;
    private import SysengUC01Drafts::*;

    enum def UC01ValidationState {
        doc /* Status observed for the actual applicable validation attempt. */
        enum passed;
        enum failed;
        enum unavailable;
        enum timedOut;
    }

    enum def UC01CheckKind {
        doc /* Evidence the workflow requires from applicable model checks. */
        enum modelRules;
        enum componentCycles;
        enum requiredApis;
    }

    item def UC01ValidationAttempt {
        doc /* Correlates one tool attempt and its recorded result to a candidate revision. */
        attribute attemptId : String default = "";
        attribute sequence : Integer default = -1;
        item checked : UC01RevisionBinding;
        item checkedInputs : UC01RevisionBinding[0..*] ordered;
        attribute disposition : UC01ValidationState;
        attribute checksRun : UC01CheckKind[0..*] ordered;
        ref completed : DraftValidationEvent[0..1];
    }

    item def UC01CheckResult {
        doc /* Validation disposition and the findings displayed to both actors. */
        attribute outcome : UC01Outcome;
        attribute reason : String;
        ref findings : ValidationFinding[*];
        attribute recipients : UC01Actor[0..*] ordered;
    }

    calc def HasDetailedFindings {
        doc /* Requires the failed rule and meaningful affected elements on each finding. */
        in ref findings : ValidationFinding[*];
        return attribute completeDetails : Boolean = not findings->isEmpty() and findings->forAll {
            in finding : ValidationFinding;
            HasText(finding.rule) and not finding.affectedElements->isEmpty() and
                finding.affectedElements->forAll { in elementName : String; HasText(elementName) }
        };
    }

    private calc def CheckedInputsMatch {
        doc /* Binds revalidation to the exact current read-set as well as the draft content. */
        in ref actual : UC01RevisionBinding[*] ordered;
        in ref checked : UC01RevisionBinding[*] ordered;
        in attribute position : Integer;
        return attribute matches : Boolean = actual->size() == checked->size() and
            (position > actual->size() or
                (SameRevision(actual#(position), checked#(position)) and
                    CheckedInputsMatch(actual, checked, position + 1)));
    }

    action def ValidateDraftForReview {
        doc /* Checks the exact draft before a review offer, including architecture checks in scope. */
        in item candidate : UC01Draft;
        in item validation : UC01ValidationAttempt;
        out item checkResult : UC01CheckResult = new UC01CheckResult(
            outcome = UC01Outcome::blocked, reason = "validation pending", findings = (), recipients = ());
        attribute eventCurrent : Boolean = false;

        first start;
        then action runApplicableChecks {
            assign eventCurrent := HasText(validation.attemptId) and
                SameRevision(candidate.revision, validation.checked) and
                CheckedInputsMatch(candidate.inputs, validation.checkedInputs, 1) and validation.completed->exists {
                    in observation : DraftValidationEvent;
                    observation.sequence == validation.sequence and
                        observation.draftFingerprint == candidate.revision.fingerprint
                };
        }
        then decide validationRoute;
        if validation.disposition == UC01ValidationState::timedOut then reportTimeout;
        if validation.disposition == UC01ValidationState::passed and eventCurrent and
           validation.completed.checksPassed and validation.completed.findings->isEmpty() and
           validation.checksRun->includes(UC01CheckKind::modelRules) and
           (not candidate.slices->exists {
                in slice : UC01ArtifactSlice;
                slice.modelPart == UC01ModelPart::architectureAndInterfaces
            } or (validation.checksRun->includes(UC01CheckKind::componentCycles) and
                validation.checksRun->includes(UC01CheckKind::requiredApis))) then acceptValidation;
        if validation.disposition == UC01ValidationState::failed and eventCurrent and
           not validation.completed.checksPassed and HasDetailedFindings(validation.completed.findings)
           then reportFailure;
        else reportIncomplete;

        action acceptValidation {
            assign checkResult := new UC01CheckResult(outcome = UC01Outcome::accepted, reason = "", findings = (), recipients = ());
        } then done;
        action reportFailure {
            assign checkResult := new UC01CheckResult(outcome = UC01Outcome::failed,
                reason = "applicable draft checks failed", findings = validation.completed.findings,
                recipients = (UC01Actor::engineer, UC01Actor::agent));
        } then done;
        action reportIncomplete {
            assign checkResult := new UC01CheckResult(outcome = UC01Outcome::unavailable,
                reason = "current validation evidence is incomplete", findings = (),
                recipients = (UC01Actor::engineer, UC01Actor::agent));
        } then done;
        action reportTimeout {
            assign checkResult := new UC01CheckResult(outcome = UC01Outcome::timedOut,
                reason = "draft validation timed out", findings = (),
                recipients = (UC01Actor::engineer, UC01Actor::agent));
        } then done;
    }
}
