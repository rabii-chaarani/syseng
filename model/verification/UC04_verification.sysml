package SysengUC04Verification {
    doc /* Use controlled tests with expectations established independently
           from the selected inputs and observations for each request. */

    private import SysengSystem::Syseng;
    private import SysengUC04Requirements::*;

    verification def <'VC-UC04-01'> VerifyScaffoldDerivedFromModelledComponents {
        doc /* Submit two readable SysML v2 models with different component
               structures and enough information to derive layouts. Supply
               models whose component structure establishes the expected
               organisation without predeclared repository paths.

               Run `original` and `empty` and the corrected Service layout in
               `check_uc04_lifecycle.py`. Derive Core and Core/Worker or
               Service and Service/Worker from the two ownership trees before
               executing. Present the two real models to the scaffold operation
               when a build is available and compare the returned placements,
               outcome and immutable input identity. Also check the empty
               layout as a successful scaffold. */
        subject system : Syseng;

        objective {
            doc /* Pass if the agent receives an initial scaffold for each request
                   and its component placement reflects the submitted model.
                   Compare the layouts against independently established component
                   membership and relationships for each model. */
            verify returnModelDerivedRepositoryScaffold;
        }
    }

    verification def <'VC-UC04-02'> VerifyScaffoldGenerationBlockers {
        doc /* Submit an unreadable model and, separately, a readable model
               whose component information is insufficient to derive a layout.
               Then submit corrected input whose expected scaffold is distinct
               from any previously returned scaffold.

               Run `unreadable`, `layout`, `both` and `corrected` in
               `check_uc04_lifecycle.py`. Independently determine the
               readability failure and unresolved owner. Compare each reply
               with its expected blocker and absent scaffold. Correct the
               owning component to Service and compare the new result to
               Service and Service/Worker, together with the lifecycle
               disposition. */
        subject system : Syseng;

        objective {
            doc /* Pass if each blocked reply identifies its specific cause and
                   contains no scaffold for setup. The corrected request returns
                   a scaffold that reflects the corrected model. */
            verify reportBlockedRepositoryScaffold;
        }
    }
}
