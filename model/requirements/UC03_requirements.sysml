package SysengUC03Requirements {
    doc /* UC03 verification plan. The method for each requirement is test.

           R-UC03-01. Derive the expected entries for all
           five categories from the fixture independently of the
           generator, and exercise both modes. Include a category with
           two distinct entries and a model-confirmed empty category.
           Pass if all five categories are present and their membership
           exactly matches the expected membership. Check that a
           response missing one expected entry fails this comparison.

           R-UC03-02. In both modes, exercise an unreadable
           model, zero matches, multiple matches and a uniquely resolved
           component with each category unresolved in turn. Also test
           two unresolved categories together, with partial evidence for
           one and a separate category the model establishes as empty.
           Pair a model-confirmed empty category from the success plan
           with a fixture where that category lacks evidence. Pass if
           the report gives the applicable reason, the reported items
           match those unresolved in the fixture, and the response
           contains no structure artifact. Check that the plan rejects
           a report omitting one unresolved category and a structure
           that presents an unresolved category as empty.

           R-UC03-03. Observe write operations against the
           working model and source repository during successful and
           blocked requests in both modes. Pass if no request creates,
           modifies, renames or deletes any entry in either location.

           R-UC03-04. Exercise retries for setup and comparison.
           In separate cases, change only the selection or only the
           submitted model. Use fixtures whose expected responses expose
           reuse of the previous selection or model. Also retry with a
           blocker that persists. Pass if each corrected request returns
           the structure expected from its submitted model and selection,
           and the still-blocked request returns only its failure report.
           Use the existing R-UC01-11 verification for edit decisions. */

    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC03::GenerateComponentStructure;
    private import SysengUC01Requirements::enforceAgentEditAuthorisation;

    requirement <'R-UC03-01'> returnModelDerivedComponentStructure {
        doc /* When a generation request from the AI agent identifies one
               component in a readable SysML v2 model and that model resolves
               all five structural categories, Syseng shall return the
               component's folders, modules, internal parts, interfaces and
               dependencies to the agent. The result is the initial structure
               for a new component or the expected structure for comparison
               with an implemented component. The result shall show a
               category as empty only when the model establishes its absence. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute componentUniquelyResolved : Boolean;
        in attribute allCategoriesResolved : Boolean {
            doc /* For the selected component, the submitted model
                   establishes the complete membership of every category,
                   including categories with zero entries. Missing or
                   partial evidence leaves a category unresolved. */
        }
        in attribute structureReturnedToAgent : Boolean;
        in attribute returnedCategoriesMatchModel : Boolean {
            doc /* All five categories are present with exactly the entries
                   established by the model for the selected component. */
        }

        assume constraint completeComponentStructureAvailable {
            modelReadable and componentUniquelyResolved and allCategoriesResolved
        }

        require constraint completeStructureReturned {
            structureReturnedToAgent and returnedCategoriesMatchModel
        }
    }

    requirement <'R-UC03-02'> reportBlockedStructureGeneration {
        doc /* If the submitted model is unreadable, the selection matches
               no component or multiple components, or any structural
               category is unresolved, Syseng shall return only a failure
               report to the agent. The report shall identify the reason, any
               unresolved selection and every applicable unresolved category. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute componentUniquelyResolved : Boolean;
        in attribute allCategoriesResolved : Boolean {
            doc /* For the selected component, the submitted model
                   establishes the complete membership of every category,
                   including categories with zero entries. Missing or
                   partial evidence leaves a category unresolved. */
        }
        in attribute failureReportIdentifiesAllApplicableBlockers : Boolean {
            doc /* The report gives the applicable reason, any unresolved
                   selection and every applicable unresolved category. */
        }
        in attribute structureReturnedToAgent : Boolean {
            doc /* The response contains a complete or partial structure. */
        }

        assume constraint completeComponentStructureUnavailable {
            not modelReadable or not componentUniquelyResolved or not allCategoriesResolved
        }

        require constraint onlyFailureReportReturned {
            failureReportIdentifiesAllApplicableBlockers and not structureReturnedToAgent
        }
    }

    requirement <'R-UC03-03'> preserveModelAndRepositoryDuringGeneration {
        doc /* Syseng shall treat the working model and source repository as
               read-only for generation in both modes, including when a
               request fails. */
        subject system : Syseng;

        in attribute workingModelWriteObserved : Boolean;
        in attribute sourceRepositoryWriteObserved : Boolean;

        require constraint generationIsReadOnly {
            not workingModelWriteObserved and not sourceRepositoryWriteObserved
        }
    }

    requirement <'R-UC03-04'> evaluateRetryAsNewRequest {
        doc /* The agent supplies the intended use as context for each
               request. Syseng shall evaluate each request using the model
               and component selection submitted for that request, including
               a new request after a failure. Any agent-proposed correction
               to the working model is a separate action under R-UC01-11. */
        subject system : Syseng;

        in attribute evaluatedUsingSubmittedModelAndSelection : Boolean;

        require constraint retryUsesCurrentSubmission {
            evaluatedUsingSubmittedModelAndSelection
        }
    }

    dependency componentStructureUseCase from returnModelDerivedComponentStructure,
        reportBlockedStructureGeneration, preserveModelAndRepositoryDuringGeneration,
        evaluateRetryAsNewRequest to GenerateComponentStructure;

    dependency modelCorrectionAuthorisation from evaluateRetryAsNewRequest
        to enforceAgentEditAuthorisation;
}
