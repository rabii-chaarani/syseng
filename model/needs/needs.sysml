package SysengNeeds {
    private import SysengSystem::Syseng;
    private import SysengStakeholders::*;

    concern def <N1> UnderstandTheSoftware {
        doc /* Give the engineer enough insight into a failing feature to
               guide the investigation and repair. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;

        require constraint {
            doc /* Engineers need to understand a feature’s inner workings and
                   behaviour quickly enough to investigate failures and guide
                   AI coding agents through fixes. */
        }
    }

    concern def <N2> ReviewTheDesign {
        doc /* Let the engineer review the design in an existing SysML v2
               model as a standalone task and judge whether it fits the
               intended system. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;

        require constraint {
            doc /* Engineers need to check the modelled architecture and
                   interfaces against the system’s needs, requirements and
                   constraints. */
        }
    }

    concern def <N3> TestTheModel {
        doc /* Let the engineer exercise a selected scenario in an existing
               SysML v2 model as a standalone task and observe its behaviour. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;

        require constraint {
            doc /* Engineers need to exercise the specified behaviour
                   independently of design or change approval. */
        }
    }

    concern def <N4> TraceFunctionsToTheModel {
        doc /* Give the engineer bidirectional traces between implemented
               model actions and the functions that realise them. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;

        require constraint {
            doc /* Engineers need to navigate from each function that realises
                   modelled behaviour to its corresponding model actions and
                   from each of those actions to the corresponding functions. */
        }
    }

    concern def <N5> VerifyTheImplementation {
        doc /* Give the engineer evidence that linked functions behave as
               their modelled actions specify. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;

        require constraint {
            doc /* Engineers need to use SysML verification cases to test
                   linked functions and check that their behaviour and outputs
                   match what the linked actions specify. */
        }
    }

    concern def <N6> GuideNewSystemDesign {
        doc /* Guide creation of a new system model from the engineer’s
               answers and stage approvals. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;

        require constraint {
            doc /* When designing a new system, the AI agent starts with a
                   needs interview, guides the engineer through the MBSE
                   stages, and drafts the SysML v2 model from their answers.
                   It advances only after the engineer approves the current
                   stage. */
        }
    }

    concern def <N7> ValidateTheModelAutomatically {
        doc /* Surface model design problems for both the engineer and
               agent through automatic checks. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        stakeholder agent : AIAgent;

        require constraint {
            doc /* Engineers and agents need automatic checks for circular
                   component dependencies and known problematic patterns,
                   such as components without APIs. */
        }
    }

    concern def <N8> EnforceEngineerDefinedAuthorisationRules {
        doc /* Apply the engineer’s permissions and modelling rules when
               an agent proposes an edit. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;

        require constraint {
            doc /* The human engineer defines the authorisation rules. Syseng
                   automatically prevents agents from changing restricted
                   parts of the model or using prohibited modelling patterns. */
        }
    }

    concern def <N10> GenerateImplementationPlansDeterministically {
        doc /* AI agents need a tool that generates implementation plans
               deterministically from the submitted SysML v2 model and
               resolved planning rules. */
        subject system : Syseng;
        stakeholder agent : AIAgent;
        actor engineer : HumanEngineer;
    }

    concern def <N11> GenerateNewRepositoryStructure {
        doc /* The engineer needs Syseng to generate the initial structure of
               a new repository automatically from the SysML v2 model, so
               implementation starts with a layout that reflects the modelled
               components. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;
    }

    concern def <N12> GenerateSourceCodeFromModel {
        doc /* The engineer needs Syseng to generate source code automatically
               from the SysML v2 model. Where the model specifies enough
               behaviour to implement, generate working code. Where more
               detail is needed, generate interfaces and stubs as a starting
               point for implementation. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;
    }

    concern def <N13> GenerateComponentStructureFromModel {
        doc /* The engineer needs Syseng to generate component structure from
               the SysML v2 model, including folders, modules, internal
               parts, interfaces and dependencies. For a new component,
               generate its initial structure. For an implemented component,
               generate the expected structure for comparison only. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;
    }

    concern def <N14> IdentifyTestsToUpdateAndRun {
        doc /* Given the files changed by a code change, the AI agent needs
               to know which tests to update and which tests to run so it
               can keep test expectations current and verify the change. */
        subject system : Syseng;
        stakeholder agent : AIAgent;
    }

    concern def <N15> UnderstandCodeChangeImpact {
        doc /* The AI agent needs to know which code elements and behaviours
               a code change could affect directly or through dependencies
               so it can assess the scope and downstream effects. */
        subject system : Syseng;
        stakeholder agent : AIAgent;
    }

    concern def <N16> IdentifyCodeElementsToChange {
        doc /* Given a proposed change, the AI agent needs to identify the
               exact functions, classes, traits or other code elements to
               edit and where they are defined before opening source files.
               This lets the agent navigate directly to the relevant code
               and understand it faster. */
        subject system : Syseng;
        stakeholder agent : AIAgent;
    }

    concern def <N17> ModelAnExistingCodebase {
        doc /* The engineer needs the AI agent to create a SysML v2 model
               of an existing codebase so the engineer can understand and
               review the software's implemented structure and behaviour. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;
    }

    concern def <N18> EnforceSysengToolAndWorkflowUse {
        doc /* The engineer needs automatic enforcement of the required
               Syseng tools and the applicable approved workflow when an
               AI agent works on the project. This ensures the agent
               follows the required process while carrying out the work. */
        subject system : Syseng;
        stakeholder engineer : HumanEngineer;
        actor agent : AIAgent;
    }
}
