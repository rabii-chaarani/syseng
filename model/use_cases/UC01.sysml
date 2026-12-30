package SysengUC01 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::GuideNewSystemDesign;
    private import SysengNeeds::ValidateTheModelAutomatically;

    use case def <UC01> DesignANewSystem {
        doc /* The human engineer starts by giving the AI agent a problem to
               solve.

               1. The agent interviews the engineer about the needs, drafts
                  the needs model from their answers, and asks for approval.
               2. At each later stage, the agent builds on the approved model
                  and asks focused questions about open decisions. The engineer
                  can request a dedicated interview or supply notes, diagrams
                  or examples.
               3. The agent drafts each stage from the engineer's answers.
                  The engineer can ask the agent to revise the draft.
               4. Syseng runs the applicable checks before requesting stage
                  approval. If a check fails, it shows the engineer and
                  agent the failing rule and affected model elements and
                  blocks approval until the failure is resolved.
                  Advancement requires the engineer's approval of the exact
                  draft. Revising an approved draft requires fresh approval.

               If the engineer withholds approval, the agent revises and
               resubmits the draft when feedback is clear. It asks a focused
               question when a decision remains open. If feedback affects an
               earlier approval, the agent identifies the decision and the
               engineer decides whether to reopen it. When an approved
               earlier draft changes, Syseng identifies and revalidates the
               affected later stages and requests fresh approval for them.
               Syseng also runs a simulation before final validation when
               the engineer requests one.

               Once the engineer has approved every ordinary stage in the
               standalone design’s schedule, Syseng tells the engineer if no
               scenario is selected or any selected scenario lacks current
               agreement. The engineer selects a scenario for separate
               protected review. Syseng shows the current approved assembly
               for that design, the scenario, its inputs and the independently
               specified expected behaviour. The authenticated engineer can
               agree, decline or request corrections. The agent can see
               whether agreement is outstanding but cannot decide.

               Syseng records agreement only for that assembly and those
               terms. A declined, cancelled, failed, stale or ambiguous review
               leaves agreement outstanding and the engineer can retry.
               Correcting scenario terms preserves the recorded stage
               decisions and requires fresh agreement. Changes to approved
               model content follow the existing reopening and reapproval
               flow.

               Final validation requires at least one selected scenario and
               current agreement on every selected scenario. The engineer
               decides final acceptance separately after the simulations run. */

        subject system : Syseng;
        actor engineer : HumanEngineer;
        actor agent : AIAgent;

        objective {
            doc /* The engineer receives a complete, validated SysML v2 model
                   with all five parts.

                   - Stakeholders, needs and use cases identify who the system
                     serves, what they need and the scenarios it must support.
                   - Requirements and constraints define what the system must
                     do and link requirements to the needs or use cases they
                     support.
                   - Architecture and interfaces define the system boundary,
                     component responsibilities, dependencies and APIs.
                   - Behaviour covers workflows and actions, with state
                     machines where behaviour depends on state.
                   - Verification cases link to requirements and state the
                     observations and results expected for each check.

                   The completed model meets these checks.

                   1. All SysML v2 files load together, pass validation and
                      resolve their references.
                   2. Automatic checks pass for component dependency cycles,
                      required component APIs and the engineer's applicable
                      modelling rules.
                   3. Every approved need traces to requirements, and each
                      requirement has a verification case with an expected
                      result. The engineer checks the architecture and
                      interfaces against the requirements and constraints.
                   4. The agreed simulations demonstrate expected behaviour.
                      The engineer confirms that the model is the simplest one
                      that captures that behaviour.
                   5. The engineer has approved every stage. */
        }
    }

    dependency designNewSystemNeed from DesignANewSystem to GuideNewSystemDesign;
    dependency modelValidationNeed from DesignANewSystem to ValidateTheModelAutomatically;
}
