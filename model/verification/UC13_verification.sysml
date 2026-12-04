package SysengUC13Verification {
    doc /* Each case evaluates a prescribed set of requests. Record each
           comparison from captured replies and independently established
           expectations. Mark coverage complete when every prescribed run
           and its required evidence have been captured. A comparison passes
           only when it passes in every applicable run. A captured reply
           with missing required output fails its comparison. */

    private import ScalarValues::Boolean;
    private import SequenceFunctions::*;
    private import VerificationCases::*;
    private import SysengSystem::Syseng;
    private import SysengUC13Requirements::*;

    verification def <'VC-UC13-01'> VerifyExactEditTargetsBeforeSourceAccess {
        doc /* Establish independently the expected targets, qualified
               names, definition locations and reasons for the submitted
               intent. Include one expected target and a distractor with
               the same simple name, plus an affected element needing no
               edit. Submit the same intent against two repository states
               where one target keeps its qualified name and moves to a
               different location. Use a caller with no prior source
               access for each request and observe its access until the
               reply arrives. Compare each reply with expectations for
               that state. Check that substituting the same-name distractor
               fails. Then use the returned locations to find the target
               definitions.

               Use two immutable copies of a fixture containing a qualified
               target, another definition with the same simple name and an
               affected element requiring no edit. Move the target between the
               copies and enumerate its qualified identity, exact location and
               reason in advance. Call `syseng_locate_edit_targets` from a
               fresh session in each copy and independently observe source
               access. Compare the reply, then follow its returned location.
               Evaluate the same-name substitution as a negative control. */
        subject system : Syseng;

        in attribute coverageComplete : Boolean = false;
        in attribute exactTargetsAndDetailsMatchExpected : Boolean[0..1] = ();
        in attribute resultsReceivedBeforeSourceOpened : Boolean[0..1] = ();
        in attribute returnedLocationsLeadToTargetDefinitions : Boolean[0..1] = ();

        objective {
            doc /* The caller receives each exact target set and its
                   qualified names, current locations and reasons before
                   opening source. The locations lead to the definitions. */
            verify returnExactEditTargetsAndLocations;
        }

        return verdict : VerdictKind =
            if not coverageComplete or exactTargetsAndDetailsMatchExpected->isEmpty() or
               resultsReceivedBeforeSourceOpened->isEmpty() or returnedLocationsLeadToTargetDefinitions->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(exactTargetsAndDetailsMatchExpected and resultsReceivedBeforeSourceOpened and
                returnedLocationsLeadToTargetDefinitions);
    }

    verification def <'VC-UC13-02'> VerifyIncompleteEditTargetsBeforeSourceAccess {
        doc /* Submit an underspecified change and a separate change with
               one independently established target and ambiguity about
               another. Observe the caller's source access through each
               reply, starting before it opens source. Capture the reply's
               completeness status and specific gap. Compare every exact
               claim it makes, including qualified name, location and
               relevance, with the independently supported targets. Clarify
               the ambiguous request before opening source so a previously
               unresolved target becomes exact and the result is complete.
               Observe source access through the clarified reply. Compare
               its exact targets, locations, reasons and completeness
               status with the independent expectations. Check that the
               comparison rejects a replay of the earlier incomplete reply.

               Before opening source, submit underspecified and partially
               resolvable intents for a two-target fixture, then clarify the
               ambiguous target in a fresh call. Derive the exact supported
               targets, locations, reasons and expected scope for each request
               in advance. Record source-access timing and compare each reply.
               In the evaluator, replace the clarified reply with the earlier
               incomplete one and require failure. */
        subject system : Syseng;

        in attribute coverageComplete : Boolean = false;
        in attribute gapsAndIncompleteStatusMatchExpected : Boolean[0..1] = ();
        in attribute everyExactTargetClaimSupported : Boolean[0..1] = ();
        in attribute resultsReceivedBeforeSourceOpened : Boolean[0..1] = ();
        in attribute clarifiedReplyMatchesExpectedTargetsAndStatus : Boolean[0..1] = ();

        objective {
            doc /* The caller receives the incomplete and clarified
                   replies before opening source. Each incomplete reply
                   names the applicable gap and supports every exact
                   claim. The clarified reply returns the expected
                   complete result for the new request. */
            verify indicateIncompleteEditTargets;
        }

        return verdict : VerdictKind =
            if not coverageComplete or gapsAndIncompleteStatusMatchExpected->isEmpty() or
               everyExactTargetClaimSupported->isEmpty() or resultsReceivedBeforeSourceOpened->isEmpty() or
               clarifiedReplyMatchesExpectedTargetsAndStatus->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(gapsAndIncompleteStatusMatchExpected and everyExactTargetClaimSupported and
                resultsReceivedBeforeSourceOpened and clarifiedReplyMatchesExpectedTargetsAndStatus);
    }
}
