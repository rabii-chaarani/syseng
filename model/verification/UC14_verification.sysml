package SysengUC14Verification {
    doc /* Each case uses a controlled test of Syseng responses to agent
           requests. Establish expected outcomes from the test inputs
           independently of Syseng's replies. */

    private import SysengSystem::Syseng;
    private import SysengUC14Requirements::*;

    verification def <'VC-UC14-01'> VerifyScopedImplementationEvidence {
        doc /* Use two accessible codebase snapshots with unchanged source
               paths and different implemented behaviour. Request the same
               unambiguous scope in both. In one snapshot, request a second
               scope with different expected evidence. Include code and
               test evidence for implemented structure and behaviour.

               Use v1 and v2 with distinct API source content and an unrelated
               CLI scope. Before calling `syseng_examine_codebase`,
               independently identify the expected structural and behavior
               claims with their supporting source locations. Examine the same
               scope in each revision and capture caller, snapshot and claims.
               Compare each citation to the actual content of that scope and
               revision. Use a valid path at the wrong revision as a negative
               control.

               Compare repository contents and revision before and after each
               examination, including failure. Require no changes. */
        subject system : Syseng;

        objective {
            doc /* Pass if each reply goes to the requesting agent,
                   identifies the examined snapshot, and includes the
                   independently established evidence for the requested
                   scope. Each item has a source reference, and its cited
                   sources substantiate the claim in that snapshot and
                   scope. A reference with a valid path but stale content
                   or a source outside the requested evidence scope fails. */
            verify returnScopedImplementationEvidence;
        }
    }

    verification def <'VC-UC14-02'> VerifyBlockedCodebaseExamination {
        doc /* Request a known but inaccessible snapshot while a different
               snapshot is available. Separately, use an accessible snapshot
               and a scope that can refer to more than one code element.
               Establish the specific blocker and what information would
               allow each request to proceed.

               Run inaccessible and ambiguous inputs from
               `check_uc14_workflow.py`. Request v1 while only v2 is
               accessible, then request a scope matching two elements in the
               accessible revision. Predeclare the distinct access and
               clarification requirements. Check each reply's caller, blocker
               and required next information. Compare any retained evidence to
               the requested revision and scope. */
        subject system : Syseng;

        objective {
            doc /* Pass if each reply identifies the examination as blocked
                   to the requesting agent, states the specific blocker
                   and identifies the information needed to proceed. Any
                   evidence attributed to the request is established for
                   its requested version and scope. */
            verify reportBlockedCodebaseExamination;
        }
    }

    verification def <'VC-UC14-03'> VerifyPartialImplementationEvidence {
        doc /* Use an accessible snapshot and an unambiguous scope containing
               both supported implementation claims and an unresolved
               behaviour. For example, the code delegates a decision to
               runtime configuration and the examined sources omit that
               configuration and any conclusive observation. Establish the
               supported claims, the unresolved element and the additional
               evidence needed from the fixture. Check an otherwise correct
               reply with one established claim's citation replaced by a
               reference that does not substantiate it.

               Use the v1 API fixture with supported claims and a behavior that
               depends on absent runtime configuration. Independently list the
               confirmed items, citations and missing configuration before the
               examination. Compare all established and unresolved items, then
               evaluate a copy of the reply containing an unrelated citation
               for one confirmed claim. Also evaluate a reply that labels the
               configuration-dependent claim established. */
        subject system : Syseng;

        objective {
            doc /* Pass if the requesting agent receives all supported
                   evidence, each gap is marked unresolved with the
                   evidence needed, and each established claim is supported
                   by its own cited sources in the requested snapshot and
                   scope. The changed citation and any unsupported claim
                   marked established fail the comparison. */
            verify reportIncompleteImplementationEvidence;
        }
    }

    verification def <'VC-UC14-04'> VerifySubmittedDraftValidationResult {
        doc /* Submit an initial SysML v2 draft with a conclusive model
               error and a corrected draft with the same name whose
               applicable checks pass. Include a same-name pair whose
               contents differ but whose expected status and findings
               agree. Separately, exercise an attempt that produces an
               applicable finding before a blocker leaves the validation
               verdict undetermined. For each attempt, independently
               observe the exact draft content used by the checks and
               whether all applicable checks completed successfully before
               any pass reply. Establish the expected status and findings
               for each submitted draft.

               Use model v1 through v4 from `check_uc14_workflow.py` as
               response controls. For the product run submit the faulty and
               corrected drafts under the same name, two distinct passing
               contents and an interrupted check with one prior finding.
               Observe the exact submitted and checked fingerprints and actual
               check completion. Compare each status, finding and blocker,
               including a same-status but different-content control.

               Carry a cited draft with a known discrepancy and a gap through
               both presets of VC-UC01-E2E. Confirm intent at needs and use
               cases. Repeat without approvals. Require explicit gaps for
               unknown intent. Check that citations, scope, revision and gaps
               survive. A passing model check cannot establish an unsupported
               implementation claim or clear a dependent blocker. */
        subject system : Syseng;

        objective {
            doc /* Pass if the observed draft matches the exact submission
                   and the requesting agent receives its SysML v2 status
                   and all applicable findings. The original result is
                   failed, the corrected result passes, and the interrupted
                   result is incomplete with its blocker and finding.
                   A different draft fails even when its status and
                   findings match. A pass requires observed successful
                   completion of all applicable checks before the reply. */
            verify validateSubmittedCodebaseModelDraft;
        }
    }
}
