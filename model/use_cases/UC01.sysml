package SysengUC01 {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;
    private import SysengNeeds::GuideNewSystemDesign;
    private import SysengNeeds::ValidateTheModelAutomatically;

    use case def <UC01> DesignANewSystem {
        doc /* The engineer gives an AI agent a problem in the agent host.
               The host calls syseng_design through the Syseng MCP server.
               The agent interviews the engineer there and drafts needs from
               the answers. The graphical workspace opens an existing model
               for visualisation and review. It cannot initiate UC01.
               The engineer can provide supporting material in the host.

               In the workspace the engineer can select either approval
               preset. Human approval selects all points by default.
               Autonomous selects needs and use cases. The engineer can
               customise either preset, select scenario agreement and final
               acceptance independently, or clear all approval points.
               The agent builds each later draft on the accepted model.
               Syseng checks the exact draft before advancing. Failed,
               incomplete or stale checks block advancement and show the
               findings and affected elements. The engineer can inspect
               traces, revisions and the source of each decision.

               At each selected point the engineer reviews the checked
               revision. Elsewhere Syseng advances automatically within
               the authorised scope. A change to approval points retires
               outstanding offers. Syseng reopens automatic decisions now
               requiring human review and reassesses affected dependants.
               Earlier decisions retain their original attribution.

               If the engineer withholds approval, the agent revises the
               draft or asks a focused question when feedback is unclear.
               The engineer decides whether to reopen a human approval.
               Changes invalidate affected decisions and results. Syseng
               repeats the applicable checks and decisions on revised drafts.
               The engineer can request an early simulation in either mode.

               When scenario approval is selected, after ordinary stages
               Syseng identifies missing selections or agreements. The engineer selects a scenario for separate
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

               Without scenario approval Syseng selects scenarios within the
               approved scope and fixes expected outcomes independently
               before executing them. Changes to the assembly or scenario
               terms require fresh evaluation of affected scenarios.

               All configurations require at least one scenario and successful
               simulation of every selected scenario against current terms.
               The workspace shows expected and observed results. When final
               approval is selected the engineer decides acceptance after
               simulation. Otherwise Syseng assesses the design and results
               and records an automatic final verdict.

               The engineer sees Workflow order and Model workflow state
               machine under Behaviour. The agent can begin the second only
               after the first has a current acceptance. After final validation
               the engineer can continue to Planning Implementation and
               Implementation. Syseng uses UC02 on the validated revision.
               The agent follows the saved plan within project permissions
               and supplies tested changes. Stale validation or a stale plan
               blocks dependent work until refreshed. */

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
                      result. The architecture and interfaces have been
                      checked against the requirements and constraints.
                   4. The simulations demonstrate expected behaviour.
                      The design has been assessed for simplicity.
                   5. All decisions are current for the project. When final
                      review is selected the engineer confirms the design,
                      interfaces, expected behaviour and simplicity. */
        }
    }

    dependency designNewSystemNeed from DesignANewSystem to GuideNewSystemDesign;
    dependency modelValidationNeed from DesignANewSystem to ValidateTheModelAutomatically;
}
