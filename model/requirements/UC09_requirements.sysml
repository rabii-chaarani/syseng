package SysengUC09Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC09::TraceAFunctionOrModelAction;

    requirement <'R-UC09-01'> returnEstablishedFunctionActionCorrespondences {
        doc /* The graphical workspace shall show architecture (parts, ports,
               connections and interfaces) and behaviour (workflows, actions,
               states and transitions) for the same revision. The engineer
               shall be able to select an element, inspect all its incoming
               and outgoing model links and follow them across views. Show
               unresolved targets explicitly. In both tasks the workspace shall let
               the engineer follow needs through use cases, requirements,
               design and verification cases to observed results. It shall
               identify the model revision and distinguish simulation results
               from code and test evidence at the examined source revision.
               When the engineer's selection of a function or model action
               resolves and qualifying traces are established, Syseng shall present
               the corresponding model actions for a function or the corresponding
               implementation functions for an action. Qualifying traces connect
               functions and actions participating in the realisation of modelled
               behaviour. */
        subject system : Syseng;

        in attribute selectionResolved : Boolean;
        in attribute qualifyingCorrespondenceEstablished : Boolean {
            doc /* Evidence establishes one or more trace links between the selected
                   item and its correspondences within the approved trace scope. */
        }
        in attribute returnedCorrespondencesMatchSelectionAndDirection : Boolean {
            doc /* The result provides the established correspondences for the
                   selected item in the direction implied by its type. */
        }

        assume constraint applicable {
            selectionResolved and qualifyingCorrespondenceEstablished
        }

        require constraint requiredOutcome {
            returnedCorrespondencesMatchSelectionAndDirection
        }
    }

    requirement <'R-UC09-02'> reportUnresolvedTraceSelectionOrMissingLinks {
        doc /* If the selection cannot be resolved, Syseng shall identify which
               selection needs clarification. If the selection resolves but no
               qualifying correspondence is established, Syseng shall report
               the trace gap and identify when the selected item is known to
               fall outside the trace scope. A correspondence presented as
               established shall be supported for the current selection.
               Syseng shall distinguish no implementation yet, missing links
               and evidence from a different revision. */
        subject system : Syseng;

        in attribute selectionResolved : Boolean;
        in attribute qualifyingCorrespondenceEstablished : Boolean;
        in attribute selectionClarificationReported : Boolean;
        in attribute traceGapReported : Boolean;
        in attribute selectedItemKnownOutsideTraceScope : Boolean {
            doc /* Available evidence establishes that the item does not participate
                   in the realisation of modelled behaviour. */
        }
        in attribute outsideTraceScopeReported : Boolean;
        in attribute unsupportedCorrespondenceAttributedToSelection : Boolean;

        assume constraint applicable {
            not selectionResolved or not qualifyingCorrespondenceEstablished
        }

        require constraint requiredOutcome {
            not unsupportedCorrespondenceAttributedToSelection and
                (if selectionResolved ? traceGapReported and (outsideTraceScopeReported == selectedItemKnownOutsideTraceScope)
                 else selectionClarificationReported)
        }
    }

    dependency approvedUseCase from returnEstablishedFunctionActionCorrespondences,
        reportUnresolvedTraceSelectionOrMissingLinks
        to TraceAFunctionOrModelAction;
}
