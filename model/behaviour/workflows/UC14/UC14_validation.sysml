package SysengUC14Validation {
    private import ScalarValues::*;
    item def Submission {
        doc /* Exact submitted contents and observations from the checks on
               those contents. An undetermined verdict includes its blocker. */
        attribute contents : String;
        attribute allChecksSucceeded : Boolean;
        attribute violationEstablished : Boolean;
        attribute findings : String[*];
        attribute blocker : String[0..1];
    }
    item def ValidationReply {
        doc /* Model-check result for one exact submission. */
        attribute contents : String;
        attribute status : String;
        attribute findings : String[*];
        attribute blocker : String[0..1];
    }
    action def ValidateSubmission {
        doc /* Each reply concerns the current submission. Retain every
               applicable finding, including those preceding an interruption. */
        in item submission : Submission;
        out item reply : ValidationReply;
        first start;
        then action checkSubmittedContents;
        then action returnValidationToAgent {
            assign reply := new ValidationReply(contents = submission.contents,
                findings = submission.findings,
                status = if submission.violationEstablished ? "failed" else
                    if submission.allChecksSucceeded ? "passed" else "incomplete",
                blocker = if submission.violationEstablished or submission.allChecksSucceeded ?
                    () else submission.blocker);
        }
        then done;
    }
}
