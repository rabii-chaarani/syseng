package SysengUC01InitialScheduleSelection {
    private import ScalarValues::*;
    private import SysengUC01InitialScheduleObservations::*;

    item def StartFirstNeedsSchedule {
        doc /* Trusted native owner submission after the generated complete
               interview, while the exact DesignCall remains admitted.
               Carries no authority, disposition or recovery evidence. */
        item interview : FirstNeedsOrderObservations;
    }

    abstract state def FirstNeedsScheduleSelection {
        doc /* Resolve protected current selection once before the fresh gate.
               The request carries only the admitted owner interview. */
        ref item request : StartFirstNeedsSchedule[0..1];
        ref item preflight : FirstNeedsPreflight[0..1];
        attribute selectedDisposition : FirstNeedsSelectionDecision = FirstNeedsSelectionDecision::unavailable;
        attribute originalEffectReference : String[0..1];

        entry; then awaitingSubmission;
        state awaitingSubmission;
        state selected;
        state resolvingSelection {
            entry action resolve {
                first start;
                then action readPreflight : ObserveFirstNeedsPreflight {
                    in item :>> interview = request.interview;
                }
                then action retainSelection {
                    assign selectedDisposition := readPreflight.decision;
                    assign preflight := readPreflight.current;
                    assign originalEffectReference := readPreflight.originalEffectReference;
                }
                then done;
            }
        }

        transition submit first awaitingSubmission accept submission : StartFirstNeedsSchedule
            do action { assign request := submission; }
            then resolvingSelection;
        transition evaluated first resolvingSelection then selected;
    }
}
