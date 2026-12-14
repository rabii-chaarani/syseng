package SysengUC01Edit {
    private import ScalarValues::*;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengUC01Drafts::UC01Outcome;
    private import SysengUC01Drafts::HasText;
    private import SysengModelTypes::FileChanges;

    item def UC01EditRules {
        doc /* Applicable authorisation observations for the proposed edit. */
        attribute hasAllowRule : Boolean default = false;
        attribute prohibitions : String[0..*] ordered default = ();
        attribute exceptions : String[0..*] ordered default = ();
    }

    item def UC01EditEvidence {
        doc /* The proposed change, the observed affected slices, and write result. */
        item changes : FileChanges[0..1] default = ();
        attribute touchedSlices : String[1..*] ordered;
        item rules : UC01EditRules;
        attribute writeSucceeded : Boolean default = false;
    }

    item def UC01EditResult {
        doc /* The write disposition and message to the proposing agent. */
        attribute outcome : UC01Outcome;
        attribute committed : Boolean;
        attribute reportedToAgent : Boolean;
        attribute reason : String;
    }

    action def PrepareAgentEdit {
        doc /* Applies only an authorised proposed change and reports a denial. */
        in item proposed : UC01EditEvidence;
        out item editResult : UC01EditResult = new UC01EditResult(
            outcome = UC01Outcome::blocked, committed = false, reportedToAgent = false, reason = "");

        attribute changeAvailable : Boolean = false;

        first start;
        then action inspectChange {
            assign changeAvailable := proposed.changes->exists {
                in patch : FileChanges;
                HasText(patch.changeText) and not patch.paths->isEmpty()
            };
        }
        then decide authorizationRoute;
        if changeAvailable and proposed.rules.hasAllowRule and proposed.rules.prohibitions->forAll {
            in ruleId : String;
            proposed.rules.exceptions->includes(ruleId)
        } then applyEdit;
        else reportDenial;

        action applyEdit {
            assign editResult := if proposed.writeSucceeded ?
                new UC01EditResult(outcome = UC01Outcome::accepted, committed = true,
                    reportedToAgent = false, reason = "") else
                new UC01EditResult(outcome = UC01Outcome::failed, committed = false,
                    reportedToAgent = true, reason = "authorised write failed");
        } then done;
        action reportDenial {
            assign editResult := new UC01EditResult(outcome = UC01Outcome::rejected, committed = false,
                reportedToAgent = true, reason = if not changeAvailable ? "the proposed edit has no change payload" else
                    if proposed.rules.hasAllowRule ?
                    "a matching prohibition has no applicable exception" else "no applicable allow rule");
        } then done;
    }
}
