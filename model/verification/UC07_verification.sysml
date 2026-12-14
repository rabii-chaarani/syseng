package SysengUC07Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC07Requirements::*;

    verification def <'VC-UC07-01'> VerifyStandaloneDesignReviewMaterial {
        doc /* Start a standalone review of a readable existing model
               without an active design or change approval. Establish its
               architecture, interfaces, applicable needs, requirements and
               constraints, and their links independently. Include another
               model with distinguishable review material.

               Use the `complete` and `otherModel` controls from
               `check_uc07_workflow.py`. Independently inventory both models by
               architecture, interfaces, needs, requirements, constraints and
               links. With no active approval, call `syseng review-design` for
               A and then B and compare the two returned inventories against
               the selected model in each call. Observe that an existing
               approval is unnecessary for standalone review. */
        subject system : Syseng;

        objective {
            doc /* Pass if the engineer receives a standalone review of the
                   selected model with all available architecture, interfaces,
                   applicable criteria and established links. The displayed
                   material and links match the selected model. */
            verify presentExistingDesignAndReviewCriteria;
        }
    }

    verification def <'VC-UC07-02'> VerifyDesignReviewBlockersAndGaps {
        doc /* Select an unreadable model. In separate readable-model
               requests, exercise a missing design element and a missing
               link to review criteria. Include material that can be
               resolved and use material from a different model as a control.

               Run the `unreadable`, `missingElement`, `missingLink` and
               `bothGaps` inputs from `check_uc07_workflow.py`. Predeclare A's
               missing Monitor and Port-to-R2 link where applicable and
               establish the readable material independently. Call `syseng
               review-design` on each input and compare the reply to the
               corresponding inventory and gap. For the unreadable model, check
               the read blocker and absent review material. */
        subject system : Syseng;

        objective {
            doc /* Pass if the engineer receives the specific unreadable-model
                   blocker or the applicable gaps and available material for the
                   readable model. Material presented as established is supported
                   by the selected model. */
            verify reportDesignReviewBlockersAndGaps;
        }
    }
}
