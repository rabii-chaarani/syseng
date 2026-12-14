package SysengUC13Requirements {
    doc /* UC13 verification plan. The method for each requirement is test.

           R-UC13-01. Submit an intent and repository state from a caller
           that has yet to open source files. Include two elements with
           the same simple name and an affected element that needs no edit.
           Submit the same intent against a second state where a target's
           definition moved while its qualified name stayed the same. Pass
           if the caller can obtain each response before opening source,
           and it returns exactly the independently expected targets, with
           qualified names, definition locations and a reason for each edit
           tied to the submitted intent. The caller must be able to locate
           each target using that response.

           R-UC13-02. Before opening source files, submit an underspecified
           change and a separate request with evidence for one exact target
           and an unresolved ambiguity for another target. Pass if the
           caller can obtain each response before opening source, the
           response marks the result incomplete and identifies the specific
           gap, and every exact claim matches an independently established
           target, location and reason for the submitted intent and state.
           Clarify the request and check the new result against independently
           expected targets and locations. */

    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC13::LocateCodeElementsToEdit;

    requirement <'R-UC13-01'> returnExactEditTargetsAndLocations {
        doc /* Syseng shall use the intended change and repository state
               submitted for the request. When these establish the exact
               edit targets, Syseng shall return their qualified names,
               definition locations and relevance to the intended change.
               The agent shall be able to obtain that result before it
               opens the source files. */
        subject system : Syseng;

        in attribute editTargetsEstablished : Boolean {
            doc /* The submitted intent and repository evidence establish
                   the complete set of exact edit targets. */
        }
        in attribute exactTargetsLocationsAndReasonsReturned : Boolean {
            doc /* The returned targets match the expected targets by
                   qualified name, with definition locations and reasons
                   that match the submitted intent and repository state. */
        }
        in attribute agentCanObtainResultBeforeOpeningSource : Boolean;

        assume constraint exactTargetsCanBeDetermined {
            editTargetsEstablished
        }

        require constraint editTargetsSupportDirectNavigation {
            exactTargetsLocationsAndReasonsReturned and agentCanObtainResultBeforeOpeningSource
        }
    }

    requirement <'R-UC13-02'> indicateIncompleteEditTargets {
        doc /* When the submitted intent and repository state cannot
               establish the complete set of exact targets, including an
               underspecified change or ambiguous target, Syseng shall mark
               the result incomplete and identify what remains unresolved.
               For any exact target it returns, Syseng shall provide the
               qualified name, definition location and relevance supported
               by those inputs. The agent shall be able to obtain the
               incomplete result before it opens the source files. */
        subject system : Syseng;

        in attribute editTargetsEstablished : Boolean {
            doc /* The submitted intent and repository evidence establish
                   the complete set of exact edit targets. */
        }
        in attribute unresolvedTargetsAndIncompleteResultReported : Boolean;
        in attribute allExactTargetClaimsSupported : Boolean {
            doc /* The qualified name, location and relevance of every
                   exact target match the submitted intent and state. */
        }
        in attribute agentCanObtainResultBeforeOpeningSource : Boolean;

        assume constraint exactTargetsCannotBeFullyDetermined {
            not editTargetsEstablished
        }

        require constraint incompleteTargetsDisclosed {
            unresolvedTargetsAndIncompleteResultReported and allExactTargetClaimsSupported and
                agentCanObtainResultBeforeOpeningSource
        }
    }

    dependency editTargetUseCase from returnExactEditTargetsAndLocations,
        indicateIncompleteEditTargets to LocateCodeElementsToEdit;
}
