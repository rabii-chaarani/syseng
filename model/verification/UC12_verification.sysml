package SysengUC12Verification {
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
    private import SysengUC12Requirements::*;

    verification def <'VC-UC12-01'> VerifyChangeImpactAndDependencyPaths {
        doc /* Submit proposed and completed changes. Submit the same
               change against two repository states with distinguishable
               expected impacts. In a proposal fixture, add a dependency
               absent from the submitted state and reach a downstream
               impact through that dependency and an existing one. Include
               a direct effect and an unrelated element. Establish the
               expected code and behaviour impacts independently. Capture
               the reported direct and downstream impacts and verify each
               returned path from the change to its reported effect using
               the submitted change and repository state.

               Run `proposal adds dependency`, `same proposal different state`
               and `completed change` in `check_uc12_workflow.py`. Prepare the
               A-to-B-to-C witnesses and the expected direct A impact before
               calling `syseng_assess_impact`. Compare the exact direct and
               downstream sets, scope and every ordered relation chain. Remove
               the existing B-to-C relation in the second state as a
               distinguishable control. */
        subject system : Syseng;

        in attribute coverageComplete : Boolean = false;
        in attribute directImpactsMatchExpected : Boolean[0..1] = ();
        in attribute downstreamImpactsMatchExpected : Boolean[0..1] = ();
        in attribute downstreamPathsSupported : Boolean[0..1] = ();

        objective {
            doc /* The two impact sets match the fixture for every request.
                   Every downstream effect has a path supported by the
                   submitted change and repository state. */
            verify returnEvidenceBasedChangeImpact;
        }

        return verdict : VerdictKind =
            if not coverageComplete or directImpactsMatchExpected->isEmpty() or
               downstreamImpactsMatchExpected->isEmpty() or downstreamPathsSupported->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(directImpactsMatchExpected and downstreamImpactsMatchExpected and downstreamPathsSupported);
    }

    verification def <'VC-UC12-02'> VerifyImpactGapsAndRetention {
        doc /* Submit an unresolved change and, separately, a resolvable
               change with one missing dependency relation and a different
               supported downstream impact. Establish independently which
               input or relation is unresolved and which impacts and paths
               can be established. Capture each reply. Compare the gap,
               the indication of incomplete scope and the full membership
               of asserted impacts to independent expectations. Verify
               the supporting path for every downstream impact. Check that
               the comparisons reject an extra unsupported impact and,
               separately, a supported impact with an unsupported path.
               Supply missing context in a new request with a distinguishable
               expected outcome and check the new assessment and paths.

               Replay `mixed evidence`, `unresolved change` and `clarified
               change` in `check_uc12_workflow.py`. Determine the unresolved
               target or relation and known paths before each request. Capture
               gaps, completeness, exact supported effects and witness paths.
               Feed the captured fields to the evaluator, then substitute an
               unsupported additional effect and an invalid relation chain in
               separate negative controls. */
        subject system : Syseng;

        in attribute coverageComplete : Boolean = false;
        in attribute gapsAndIncompleteScopeMatchExpected : Boolean[0..1] = ();
        in attribute assertedImpactsMatchExpected : Boolean[0..1] = ();
        in attribute assertedDownstreamPathsSupported : Boolean[0..1] = ();
        in attribute clarifiedReplyMatchesCurrentEvidence : Boolean[0..1] = ();

        objective {
            doc /* Each partial reply identifies the specific gap, makes
                   the incomplete scope visible and contains exactly the
                   established impacts with evidence supporting every
                   downstream path. The clarified reply reflects the new
                   scope and evidence. */
            verify reportUnresolvedChangeImpact;
        }

        return verdict : VerdictKind =
            if not coverageComplete or gapsAndIncompleteScopeMatchExpected->isEmpty() or
               assertedImpactsMatchExpected->isEmpty() or assertedDownstreamPathsSupported->isEmpty() or
               clarifiedReplyMatchesCurrentEvidence->isEmpty()
            ? VerdictKind::inconclusive
            else PassIf(gapsAndIncompleteScopeMatchExpected and assertedImpactsMatchExpected and
                assertedDownstreamPathsSupported and clarifiedReplyMatchesCurrentEvidence);
    }
}
