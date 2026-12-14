package SysengUC07Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC07::ReviewAnExistingDesign;

    requirement <'R-UC07-01'> presentExistingDesignAndReviewCriteria {
        doc /* For a standalone review of a readable selected SysML v2 model,
               Syseng shall present the available modelled architecture and
               interfaces alongside the applicable needs, requirements and
               constraints and any established links to those criteria. */
        subject system : Syseng;

        in attribute selectedModelReadable : Boolean;
        in attribute reviewAvailableAsStandaloneTask : Boolean;
        in attribute availableDesignCriteriaAndLinksPresented : Boolean {
            doc /* All available architecture and interfaces are presented
                   with applicable criteria and the established links to them. */
        }
        in attribute reviewMaterialMatchesSelectedModel : Boolean {
            doc /* The presented architecture, interfaces, criteria and links
                   are supported by the selected model. */
        }

        assume constraint applicable {
            selectedModelReadable
        }

        require constraint requiredOutcome {
            reviewAvailableAsStandaloneTask and availableDesignCriteriaAndLinksPresented and
                reviewMaterialMatchesSelectedModel
        }
    }

    requirement <'R-UC07-02'> reportDesignReviewBlockersAndGaps {
        doc /* If Syseng cannot read the selected model, it shall report the
               blocker to the engineer. If the model is readable but design
               elements or links to review criteria are missing, Syseng shall
               identify those gaps and present the review material it can
               resolve. Any material presented as established shall be
               supported for the selected model. */
        subject system : Syseng;

        in attribute selectedModelReadable : Boolean;
        in attribute designElementsOrCriteriaLinksMissing : Boolean;
        in attribute unreadableModelBlockerReported : Boolean;
        in attribute reviewGapsAndAvailableMaterialReported : Boolean;
        in attribute unsupportedReviewMaterialAttributedToSelectedModel : Boolean;

        assume constraint applicable {
            not selectedModelReadable or designElementsOrCriteriaLinksMissing
        }

        require constraint requiredOutcome {
            not unsupportedReviewMaterialAttributedToSelectedModel and
                (if selectedModelReadable ? reviewGapsAndAvailableMaterialReported
                 else unreadableModelBlockerReported)
        }
    }

    dependency approvedUseCase from presentExistingDesignAndReviewCriteria,
        reportDesignReviewBlockersAndGaps
        to ReviewAnExistingDesign;
}
