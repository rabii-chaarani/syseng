"""Exercise agreement capture through the current UC01 draft review workflow."""

import argparse
from pathlib import Path

from check_uc01_workflow import Fixture, require_order, traces, value


def build_suite():
    fixture = Fixture()
    fixture.blocks.extend(f"private import {package}::*;" for package in (
        "SysengWorkflowContracts", "SysengUC01ScenarioTerms", "SysengUC01ScenarioAgreement"))
    needs = fixture.revision("needsRevision", "Needs")
    design = fixture.revision("designRevision", "Behaviour")
    prior = fixture.revision("olderRevision", "Behaviour")
    stale_input = fixture.revision("staleInput", "Needs")
    need_slice = fixture.artifact("needSlice", "needsAndUseCases")
    design_slice = fixture.artifact("behaviourSlice", "behaviour")
    first_stage = fixture.step("firstStage", needs, "fp-needsRevision", [need_slice], ["needSlice"])

    def caller(name, project="project", principal="engineer-1", role="engineer"):
        fixture.blocks.append(f"""item {name} : AuthenticatedCaller {{
    attribute :>> projectId = {value(project)};
    attribute :>> principalId = {value(principal)};
    attribute :>> role = CallerRole::{role};
}}""")
        return name

    engineer = caller("authenticatedEngineer")
    other_engineer = caller("otherAuthenticatedEngineer", principal="engineer-2")
    other_project = caller("otherAuthenticatedProject", project="other-project")
    unauthorized_role = caller("authenticatedAgent", role="agent")

    def terms(name, project="project", base="base-hash", entry="model/system_model.sysml",
              overlay="overlay-hash", closure="closure-hash", scenario="ScenarioModel::Inspect",
              inputs='{"mode":"review"}', expectation="The inspection records the boundary response."):
        scope = fixture.obj(name + "Scope", "EvidenceScope", {"projectId": project, "snapshotId": base})
        selection = fixture.obj(name + "Model", "BoundModelSelection", {"modelEntry": entry}, {"scope": scope})
        request = fixture.obj(name + "Request", "SimulationRequest", {"scenarioName": scenario})
        return fixture.obj(name, "UC01EarlyScenarioTerms", {
            "overlaySnapshotId": overlay, "closureFingerprint": closure,
            "boundInputs": inputs, "expectedBehaviour": expectation,
        }, {"base": selection, "request": request})

    canonical = terms("canonicalTerms")
    expected = {}

    def review(name, *, proposal=canonical, confirmed=canonical, checked=canonical,
               responding=engineer, explicit=True, review_revision=design, checked_revision=design,
               dependencies=(needs,), offer_id=None, draft_id=None, choice="approve",
               reply_offer=None, validation="passed", retained=False):
        step_name = name + "Stage"
        proposal_item = fixture.obj(name + "Proposal", "UC01EarlyScenarioProposal", items={
            "reviewer": engineer, "terms": proposal}) if proposal else None
        confirmation = fixture.obj(name + "Confirmation", "UC01EarlyScenarioConfirmation", {
            "explicitlyAgreed": explicit, "offerId": offer_id or step_name + "Attempt", "draftId": draft_id or step_name + "Draft",
        }, {"caller": responding, "terms": confirmed, "revision": review_revision}) if confirmed else None
        verified = fixture.obj(name + "Verifier", "UC01VerifiedEarlyScenario", items={
            "revision": checked_revision, "terms": checked, "checkedInputs": dependencies,
        }) if checked else None
        evidence = fixture.obj(name + "Evidence", "UC01EarlyScenarioReview", items={
            "proposal": proposal_item, "confirmation": confirmation, "verified": verified,
        }) if proposal_item or confirmation or verified else "()"
        fixture.step(step_name, design, "fp-designRevision", [design_slice], ["behaviourSlice"],
                     inputs=[needs], choice=choice, reply_offer=reply_offer, status=validation)
        fixture.cases.append(name)
        fixture.blocks.append(f"""action {name} {{
    out attribute vote : UC01Outcome = UC01Outcome::blocked;
    out attribute withheld : Boolean = false;
    out attribute agreementTerms : String[*] ordered = ();
    first start;
    then action reviewNeeds : DesignNewSystemWorkflow {{
        in item :>> request = new UC01DesignRequest(problemInput = problem, needsInput = needs,
            projectOrderInput = {value(["Needs", "Behaviour", "Final validation"])},
            stagePlans = ({first_stage}));
    }}
    then action reviewExactDraft : ReviewCurrentStage {{
        in item :>> reviewCall = new UC01ReviewCall(
            plan = {step_name}Plan, current = reviewNeeds.designResult.stageEvidence.ledger,
            order = ("Needs", "Behaviour"), expectedStage = "Behaviour",
            capturedNeeds = reviewNeeds.designResult.stageEvidence.ledger.working#(1).needsBasis);
        in item :>> earlyScenarioReview = {evidence};
    }}
    then action readReview {{
        assign vote := reviewExactDraft.stageReview.outcome;
        assign withheld := reviewExactDraft.stageReview.withheld;
        if reviewExactDraft.scenarioAgreement->notEmpty() {{
            assign agreementTerms := (
                reviewExactDraft.scenarioAgreement.reviewedOffer.offerId,
                reviewExactDraft.scenarioAgreement.reviewedOffer.draft.revision.fingerprint,
                reviewExactDraft.scenarioAgreement.verified.terms.request.scenarioName,
                reviewExactDraft.scenarioAgreement.verified.terms.base.scope.projectId,
                reviewExactDraft.scenarioAgreement.verified.terms.closureFingerprint,
                reviewExactDraft.scenarioAgreement.verified.terms.boundInputs,
                reviewExactDraft.scenarioAgreement.verified.terms.expectedBehaviour);
        }}
    }}
    then done;
}}""")
        vote = (validation if validation != "passed" else "rejected" if reply_offer else
                "question" if choice in (None, "withhold") else "accepted")
        expected[name] = {
            "vote": f"UC01Outcome::{vote}",
            "withheld": choice == "withhold",
            "agreementTerms": [
                step_name + "Attempt", "fp-designRevision", "ScenarioModel::Inspect", "project", "closure-hash",
                '{"mode":"review"}', "The inspection records the boundary response.",
            ] if retained else [],
        }

    review("ordinaryApproval", proposal=None, confirmed=None, checked=None)
    review("matchingAgreement", retained=True)
    review("withheldWithAgreement", choice="withhold", retained=True)
    review("noAgreement", confirmed=None)
    review("noExplicitDecision", explicit=None)
    review("declinedAgreement", explicit=False)
    review("noProposal", proposal=None)
    review("noImmutableVerification", checked=None)
    review("crossProject", responding=other_project)
    review("wrongEngineer", responding=other_engineer)
    review("wrongRole", responding=unauthorized_role)
    review("supersededOffer", offer_id="older-offer")
    review("differentDraft", draft_id="older-draft")
    review("supersededRevision", review_revision=prior)
    review("verifiedOldRevision", checked_revision=prior)
    review("staleOrdinaryVote", reply_offer="older-offer")
    review("noOrdinaryVote", choice=None)
    review("noValidatedOffer", validation="timedOut")
    review("checkedDifferentInputs", dependencies=(stale_input,))
    review("missingDependency", dependencies=())
    decoy = terms("sameNameOtherModel", scenario="DecoyModel::Inspect")
    review("sameNameReplyDecoy", confirmed=decoy)
    review("sameNameVerificationDecoy", checked=decoy)
    review("changedInputs", confirmed=terms("otherInputs", inputs='{"mode":"other"}'))
    review("changedExpectation", confirmed=terms("otherExpectation", expectation="A different observable result."))
    review("crossProjectSource", checked=terms("foreignSource", project="other-project"))
    review("differentBase", checked=terms("otherBase", base="other-base-hash"))
    review("differentEntry", checked=terms("otherEntry", entry="model/other.sysml"))
    review("differentOverlay", checked=terms("otherOverlay", overlay="other-overlay-hash"))
    review("differentClosure", checked=terms("otherClosure", closure="other-closure-hash"))
    missing = terms("noExpectedBehaviour", expectation="")
    review("omittedExpectation", proposal=missing, confirmed=missing, checked=missing)
    return fixture, expected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sysml", default="sysml")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[2]
    fixture, expected = build_suite()
    observed = traces(args.sysml, [root / "model"], root / "tests/model/UC01_workflow_fixtures.sysml", fixture)
    for case, expected_pins in expected.items():
        values, actions = observed[case]
        pins = {pin: values[pin] for pin in expected_pins}
        if pins != expected_pins:
            raise SystemExit(f"{case} expected {expected_pins!r}, observed {pins!r}")
        recorded = actions.count("recordAgreement")
        if recorded != bool(expected_pins["agreementTerms"]):
            raise SystemExit(f"{case} unexpectedly recorded {recorded} agreements")
        if recorded:
            vote_action = "recordWithholding" if expected_pins["withheld"] else "recordApproval"
            require_order(observed, case, "reviewExactDraft", "runApplicableChecks", "issueOffer", vote_action,
                          "captureScenarioAgreement", "recordAgreement", "recordApprovalResult")
        if "launchScenario" in actions or "admitExecution" in actions:
            raise SystemExit(f"{case} used agreement as execution authority")
    print(f"UC01 scenario agreement: {len(expected)} modeled exact-draft review traces passed.")


if __name__ == "__main__":
    main()
