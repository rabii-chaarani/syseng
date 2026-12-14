package SysengUC01NeedsVerificationExecution {
    private import ScalarValues::Boolean;
    private import SequenceFunctions::notEmpty;
    private import SysengSystem::Syseng;
    private import SysengDesignTypes::DesignInput;
    private import SysengUC01Capture::*;
    private import VerificationCases::VerdictKind;

    item def NeedsExample {
        doc /* The engineer's supplied information and expected capture. */
        item problem : DesignInput[0..1];
        item answers : UC01NeedsInformation[0..1];
        attribute startsInterview : Boolean;
        attribute acceptsAnswers : Boolean;
    }

    abstract analysis def ObserveNeeds {
        doc /* Run the approved interview capture step and compare the retained answers. */
        subject system : Syseng;
        in item example : NeedsExample;
        out attribute started : Boolean;
        out attribute answersCaptured : Boolean;
        out attribute answersMatch : Boolean;
        objective { doc /* Verify observable needs admission and capture. */ }

        first start;
        then action interview : CaptureNeeds {
            in item :>> problem = example.problem;
            in item :>> needs = example.answers;
        }
        then action observe {
            assign started := interview.interviewStarted;
            assign answersCaptured := interview.captured->notEmpty();
            assign answersMatch := if answersCaptured ?
                interview.captured.answers == example.answers and interview.captured.statement == example.problem
                else not example.acceptsAnswers;
        }
        then done;
        return verdict : VerdictKind =
            if started == example.startsInterview and answersCaptured == example.acceptsAnswers and answersMatch
            ? VerdictKind::pass else VerdictKind::fail;
    }

    analysis def CheckNeedsInterviewStarts :> ObserveNeeds {
        doc /* Verify interview admission from the stated problem. */
    }
    dependency modeledVerification01 from SysengUC01Verification::VerifyNeedsInterviewStarts
        to CheckNeedsInterviewStarts;

    analysis def CheckNeedsInformationCapture :> ObserveNeeds {
        doc /* Verify required answers and preservation of supplied optional answers. */
    }
    dependency modeledVerification02 from SysengUC01Verification::VerifyNeedsInformationCapture
        to CheckNeedsInformationCapture;
}
