package SysengUC01DesignVerificationExecutionFinal {
    private import ScalarValues::*;
    private import SequenceFunctions::*;
    private import SysengUC01Workflow::UC01DesignResult;

    item def FinalExpectation {
        doc /* Independent evidence expected for the final portion of the transcript. */
        attribute checks : String[*];
        attribute finalOfferId : String[0..1];
        attribute simCount : Integer[0..1];
    }

    calc def MatchesFinal {
        doc /* Compare the selected final fields with their actual observations. */
        in item reply : UC01DesignResult;
        in item expected : FinalExpectation;
        attribute actualFinalOfferId : String =
            if reply.finalEvidence->notEmpty() ? (if reply.finalEvidence.offered->notEmpty() ? (reply.finalEvidence.offered.approvalOffer.offerId) else "") else "";
        attribute actualSimCount : Integer =
            if reply.finalEvidence->notEmpty() ? (if reply.finalEvidence.simulationEvidence->notEmpty() ? (reply.finalEvidence.simulationEvidence.results->size()) else 0) else 0;
        return attribute matches : Boolean = (if expected.checks->includes("finalOfferId") ? actualFinalOfferId == expected.finalOfferId else true)
            and (if expected.checks->includes("simCount") ? actualSimCount == expected.simCount else true);
    }
}
