package SysengUC03Verification {
    private import ControlFunctions::*;
    private import ScalarValues::Boolean;
    private import ScalarValues::String;
    private import SequenceFunctions::*;
    private import VerificationCases::*;
    private import SysengSystem::Syseng;
    private import SysengUC03Requirements::*;

    doc /* Draft UC03 verification cases. Each case returns a verdict for
           one run from independently established expectations and captured
           observations. A case passes only after every prescribed run has
           passed and the prescribed negative checks have rejected the
           incomplete responses. */

    item def MembershipObservation {
        doc /* Records an explicitly established or observed membership.
               A supplied record with no entries represents an empty list. */
        attribute entries : String[*] ordered;
    }

    item def CategoryObservation {
        doc /* Pairs a category's independently expected entries with the
               entries and presence observed in the response. */
        attribute category : String;
        ref expectedMembership : MembershipObservation[0..1] = ();
        ref observedMembership : MembershipObservation[0..1] = ();
        attribute presentInResponse : Boolean[0..1] = ();
    }

    private calc def SameMembership {
        doc /* Checks that each list contains every member of the other. */
        in attribute expected : String[*] ordered;
        in attribute observed : String[*] ordered;
        return attribute matches : Boolean = expected->forAll {
            in expectedEntry : String;
            observed->includes(expectedEntry)
        } and observed->forAll {
            in observedEntry : String;
            expected->includes(observedEntry)
        };
    }

    verification def <'VC-UC03-01'> VerifyReturnedComponentStructure {
        doc /* Before invoking Syseng, derive the expected membership of
               each category independently from a readable model fixture
               that resolves the selected component uniquely. Include two
               distinct entries in one category and at least one category
               established as empty. Run an initial setup request for a
               new component and a comparison request for an implemented
               component whose repository membership differs from the model
               in at least one category. Record whether each category is
               present and capture its returned entries. Supply a membership
               observation even when the list is empty. Re-evaluate with
               one expected entry removed and, for comparison, with the
               repository membership substituted for model membership.
               Both negative checks must fail.

               Run the setup and comparison fixtures in
               `check_uc03_workflow.py`. Before each call set the expected
               folders to src and tests, modules to Core, internal parts to
               Worker, interfaces to empty and dependencies to Base. Include
               Legacy in the comparison repository only. Capture presence and
               members, then evaluate the complete observation, a removed
               folder and the substituted Legacy module. Keep a separate
               incomplete-capture control. */
        subject system : Syseng;

        in attribute captureComplete : Boolean = false;
        in attribute structureReturnedToAgent : Boolean[0..1] = ();
        in ref categories : CategoryObservation[*] ordered = ();

        attribute categoryNames : String[5] ordered =
            ("folders", "modules", "internal parts", "interfaces", "dependencies");

        objective {
            doc /* The caller receives all five categories with exactly the
                   expected membership. A category established as empty
                   appears in the response with zero entries. */
            verify returnModelDerivedComponentStructure;
        }

        return verdict : VerdictKind =
            if not captureComplete or structureReturnedToAgent->isEmpty()
            ? VerdictKind::inconclusive
            else if not structureReturnedToAgent ? VerdictKind::fail
            else if categories->size() != 5 or
               not categoryNames->forAll {
                   in expectedName : String;
                   categories->exists {
                       in observed : CategoryObservation;
                       observed.category == expectedName
                   }
               } or not categories->forAll {
                   in observed : CategoryObservation;
                   not observed.expectedMembership->isEmpty() and
                       (if observed.presentInResponse->isEmpty() ? false
                        else not observed.presentInResponse or not observed.observedMembership->isEmpty())
               }
            ? VerdictKind::inconclusive
            else PassIf(categories->forAll {
                in observed : CategoryObservation;
                if observed.presentInResponse ?
                    SameMembership(observed.expectedMembership.entries, observed.observedMembership.entries)
                else false
            });
    }

    verification def <'VC-UC03-02'> VerifyBlockedGenerationReport {
        doc /* In each mode, submit an unreadable model, a selection with
               zero matches, a selection with multiple matches and a readable
               model with a unique selection and each category unresolved
               in turn. Also use a uniquely selected fixture where two
               categories are unresolved, one of them has partial evidence,
               and another category is confirmed empty. Pair the success
               fixture's confirmed empty category with an otherwise
               comparable fixture that lacks evidence for it.

               For each run specify the expected reason and unresolved
               items before observing the reply. Compare reasons by meaning.
               Record whether the reply contains a failure report and
               whether it contains any structure, including a partial one.
               Supply the expected and observed membership records even
               when no unresolved items apply.
               Re-evaluate the combined capture after omitting one unresolved
               category from the report. Also re-evaluate a response that
               returns structure with an unresolved category marked empty.
               Both negative checks must fail.

               Run both modes in `check_uc03_workflow.py`, using its ordered
               unreadable, unmatched, ambiguous, individual-category and
               combined-category inputs. Derive reasons and exact unresolved
               items from those inputs, then record the failure reply and
               absence of structure. Evaluate the full observation and rerun
               the evaluator with one combined item omitted and with a partial
               structure present. A missing item, misleading empty category or
               unexpected structure fails the applicable check. */
        subject system : Syseng;

        in attribute captureComplete : Boolean = false;
        in attribute expectedReason : String = "";
        in attribute observedReason : String[0..1] = ();
        in ref expectedUnresolvedItems : MembershipObservation[0..1] = ();
        in ref observedUnresolvedItems : MembershipObservation[0..1] = ();
        in attribute failureReportReturned : Boolean[0..1] = ();
        in attribute structureReturned : Boolean[0..1] = ();

        objective {
            doc /* The caller receives only a failure report. Its reason and
                   unresolved items match the fixture, including every
                   unresolved category and excluding confirmed empty ones. */
            verify reportBlockedStructureGeneration;
        }

        return verdict : VerdictKind =
            if not captureComplete or expectedReason == "" or expectedUnresolvedItems->isEmpty() or
               failureReportReturned->isEmpty() or structureReturned->isEmpty()
            ? VerdictKind::inconclusive
            else if not failureReportReturned or structureReturned ? VerdictKind::fail
            else if observedReason->isEmpty() or observedUnresolvedItems->isEmpty() ? VerdictKind::inconclusive
            else PassIf(observedReason == expectedReason and
                SameMembership(expectedUnresolvedItems.entries, observedUnresolvedItems.entries));
    }

    verification def <'VC-UC03-03'> VerifyGenerationIsReadOnly {
        doc /* Use a controlled working model and source repository. Run a
               successful request and a blocked request in each mode. For
               each run, observe writes to both locations from submission
               through completion, including transient writes that are
               undone. Capture creation, modification, renaming and deletion.
               Record whether the expected successful or blocked outcome
               was observed. Record the presence or absence of writes for
               each location and mark an incomplete write capture.

               For the evaluator, exercise clean, working-model write,
               repository write and incomplete capture observations. For the
               product procedure, take the setup and comparison fixtures and
               start independent file-event observation before each permitted
               or blocked call. Correlate creations, renames, modifications and
               deletions against both roots until completion, including
               reverted writes. Check the expected outcome and zero observed
               writes, and treat an incomplete capture as inconclusive. */
        subject system : Syseng;

        in attribute captureComplete : Boolean = false;
        in attribute expectedOutcomeObserved : Boolean[0..1] = ();
        in attribute workingModelWriteObserved : Boolean[0..1] = ();
        in attribute sourceRepositoryWriteObserved : Boolean[0..1] = ();

        objective {
            doc /* Each run returns the expected outcome and produces no
                   write to either location. */
            verify preserveModelAndRepositoryDuringGeneration;
        }

        return verdict : VerdictKind =
            if not captureComplete or expectedOutcomeObserved->isEmpty() or
               workingModelWriteObserved->isEmpty() or sourceRepositoryWriteObserved->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(expectedOutcomeObserved and not workingModelWriteObserved and
                not sourceRepositoryWriteObserved);
    }

    verification def <'VC-UC03-04'> VerifyRetryUsesNewSubmission {
        doc /* In each mode, first send a request with a known blocker and
               record its reply. Issue a new request, changing only the
               selection in one run and only the submitted model in another.
               Choose each fixture so using the prior selection or model
               would produce a distinguishable response. In a third run,
               keep one unresolved category in the new submission and
               make a different category newly unresolved. The retry must
               report both. Substitute the first failure report for the
               retry reply and check that replay fails. Establish the
               expectations for both replies from the fixtures before
               checking the observed replies. Use the full membership check
               from VC-UC03-01 for structure and the failure-only check
               from VC-UC03-02 for a blocker. Use the existing R-UC01-11
               verification for separate agent-proposed model edits.

               Run the two modes in `check_uc03_workflow.py`. Submit the
               unmatched selection and correct only the selection, then submit
               the duplicate model and correct only the model. Follow the
               folders/dependencies blocker with the folders/modules blocker.
               Compare exact responses with the independent current inputs,
               then evaluate a replay of the previous failure and an incomplete
               capture. Apply VC-UC01-11 separately for proposed edits. */
        subject system : Syseng;

        in attribute captureComplete : Boolean = false;
        in attribute firstResponseMatchesExpectedFailure : Boolean = false;
        in attribute retryResponseMatchesCurrentSubmission : Boolean = false;

        objective {
            doc /* The original request fails for the expected reason. The
                   new request returns the exact structure for its submitted
                   model and selection when corrected. If the blocker
                   persists, the new request returns only its own applicable
                   failure report. */
            verify evaluateRetryAsNewRequest;
        }

        return verdict : VerdictKind =
            if not captureComplete ? VerdictKind::inconclusive
            else PassIf(firstResponseMatchesExpectedFailure and
                retryResponseMatchesCurrentSubmission);
    }
}
