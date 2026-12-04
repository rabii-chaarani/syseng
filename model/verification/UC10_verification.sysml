package SysengUC10Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC10Requirements::*;

    verification def <'VC-UC10-01'> VerifyExecutableCheckTargetsLinkedBehaviour {
        doc /* Supply a selected SysML case, corresponding executable check,
               supported function links and available build. Include a different
               case, function or build that can be distinguished from the
               selected targets. Independently observe which check actually runs,
               its linked functions and its build.

               Use a selected verification case with a registered check, an
               approved action-to-function link and named intended build.
               Register a distinguishable control case, check and build.
               Request the first case with `syseng verify`, observe the actual
               launched check, function and build independently, and compare
               all three to the selection. `check_uc10_workflow.py` checks the
               modeled resolution-to-execution path. */
        subject system : Syseng;

        objective {
            doc /* Pass if Syseng runs the executable check corresponding to the
                   selected case against the linked functions in the selected build. */
            verify runExecutableCheckForLinkedBehaviour;
        }
    }

    verification def <'VC-UC10-02'> VerifyConclusiveVerdictAndExecutionProvenance {
        doc /* Exercise linked executions that establish both verdicts,
               with at least one expected pass and one expected fail.
               Stop one execution early after it has produced decisive
               evidence. Include two runs with the same expected verdict
               and distinguishable observations. Record the actual
               observations, case revision and tested build independently
               for each execution.

               Use the conclusive and early-stop controls in
               `check_uc10_workflow.py` for the modeled reply. With the linked
               build and test available, run pass, fail and
               early-stop-after-decision inputs. Give two passing runs distinct
               observations. Independently record the case revision, actual
               build, outcome and observations for each execution and compare
               the complete response against the matching run. */
        subject system : Syseng;

        objective {
            doc /* Pass if each conclusive reply gives the observed execution's
                   correct verdict under the selected criteria, its behaviour and
                   output observations, the selected case's model revision and
                   the build actually tested. Evidence or identifiers from another
                   run fail the comparison. */
            verify returnConclusiveImplementationVerificationEvidence;
        }
    }

    verification def <'VC-UC10-03'> VerifyInconclusiveVerdictAndAvailableEvidence {
        doc /* In separate runs, make each required link, case, executable
               check or build unavailable. Also exercise a check that ends
               normally and one that stops early. Each produces nonempty,
               distinguishable observations insufficient for a verdict.
               Establish the missing prerequisite or cause for each
               attempt and record its available observations independently.

               Use the missing selection, registered check, approved link and
               build cases plus normal and early insufficient executions from
               `check_uc10_workflow.py`. Disable each prerequisite in its own
               product attempt. Supply distinguishable nonempty observations in
               the two insufficient executions. Compare cause, retained
               observation set and verdict against the expected per-attempt
               result, and check that prerequisite failures never reach
               execution. */
        subject system : Syseng;

        objective {
            doc /* Pass if each response is inconclusive, identifies its actual
                   cause and returns all observations available from that attempt.
                   A pass or fail verdict for that attempt or observations attributed
                   from another execution fail the comparison. */
            verify reportInconclusiveImplementationVerification;
        }
    }
}
