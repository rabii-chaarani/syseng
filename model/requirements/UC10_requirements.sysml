package SysengUC10Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC10::VerifyLinkedImplementationBehaviour;

    requirement <'R-UC10-01'> runExecutableCheckForLinkedBehaviour {
        doc /* When the required implementation links, selected SysML
               verification case, corresponding executable check and build
               are available, Syseng shall run that check against the linked
               functions in the build selected for the verification. */
        subject system : Syseng;

        in attribute verificationInputsAvailable : Boolean {
            doc /* The required implementation links, verification case,
                   corresponding check and tested build are available. */
        }
        in attribute executionAttemptUsedSelectedCaseFunctionsAndBuild : Boolean {
            doc /* The execution attempt used the executable check for the selected
                   case, the linked functions and the build in scope. */
        }

        assume constraint applicable {
            verificationInputsAvailable
        }

        require constraint requiredOutcome {
            executionAttemptUsedSelectedCaseFunctionsAndBuild
        }
    }

    requirement <'R-UC10-02'> returnConclusiveImplementationVerificationEvidence {
        doc /* When an ended linked execution supports a conclusive verdict
               under the selected case criteria, Syseng shall return the
               corresponding pass or fail verdict. The verdict and
               observations shall refer to that execution, with the model
               revision of the selected case and the actual tested build. */
        subject system : Syseng;

        in attribute verificationInputsAvailable : Boolean;
        in attribute checkExecutionEnded : Boolean;
        in attribute observationsSupportConclusiveVerdict : Boolean {
            doc /* The observations from this linked execution let the
                   selected case criteria determine a pass or fail verdict. */
        }
        in attribute reportedVerdictMatchesCaseCriteriaAndObservations : Boolean;
        in attribute observationsAndTestedIdentityMatchExecutedCheck : Boolean {
            doc /* The returned observations are from this execution and
                   identify the selected case's model revision and the
                   build actually tested by that execution. */
        }

        assume constraint applicable {
            verificationInputsAvailable and checkExecutionEnded and observationsSupportConclusiveVerdict
        }

        require constraint requiredOutcome {
            reportedVerdictMatchesCaseCriteriaAndObservations and observationsAndTestedIdentityMatchExecutedCheck
        }
    }

    requirement <'R-UC10-03'> reportInconclusiveImplementationVerification {
        doc /* When a required link, case, executable check or build is
               unavailable, or the execution ends without evidence for a
               pass or fail under the case criteria, Syseng shall report
               an inconclusive result, its cause and the observations
               available from this attempt. */
        subject system : Syseng;

        in attribute verificationInputsAvailable : Boolean;
        in attribute checkExecutionEnded : Boolean;
        in attribute observationsSupportConclusiveVerdict : Boolean {
            doc /* The observations from this linked execution let the
                   selected case criteria determine a pass or fail verdict. */
        }
        in attribute inconclusiveResultAndCauseReported : Boolean;
        in attribute conclusiveVerdictReportedForThisAttempt : Boolean;
        in attribute availableObservationsFromThisAttemptReturned : Boolean;

        assume constraint applicable {
            not verificationInputsAvailable or (checkExecutionEnded and not observationsSupportConclusiveVerdict)
        }

        require constraint requiredOutcome {
            inconclusiveResultAndCauseReported and not conclusiveVerdictReportedForThisAttempt and
                availableObservationsFromThisAttemptReturned
        }
    }

    dependency approvedUseCase from runExecutableCheckForLinkedBehaviour,
        returnConclusiveImplementationVerificationEvidence,
        reportInconclusiveImplementationVerification
        to VerifyLinkedImplementationBehaviour;
}
