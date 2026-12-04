package SysengUC04Requirements {
    private import ScalarValues::Boolean;
    private import SysengSystem::Syseng;
    private import SysengUC04::GenerateStructureForNewRepository;

    requirement <'R-UC04-01'> returnModelDerivedRepositoryScaffold {
        doc /* When the submitted SysML v2 model is readable and its
               component structure provides enough information to derive
               an initial repository layout, Syseng shall derive the
               scaffold from those components and return it to the agent. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute layoutDerivableFromModelledComponents : Boolean {
            doc /* The submitted model gives enough component information
                   to derive the repository layout. */
        }
        in attribute scaffoldReturnedToAgent : Boolean;
        in attribute scaffoldReflectsSubmittedModelComponents : Boolean;

        assume constraint applicable {
            modelReadable and layoutDerivableFromModelledComponents
        }

        require constraint requiredOutcome {
            scaffoldReturnedToAgent and scaffoldReflectsSubmittedModelComponents
        }
    }

    requirement <'R-UC04-02'> reportBlockedRepositoryScaffold {
        doc /* If Syseng cannot read the submitted model or determine the
               repository layout from its modelled components, Syseng shall
               report what prevented generation to the agent. The agent can
               submit a new request with corrected input. */
        subject system : Syseng;

        in attribute modelReadable : Boolean;
        in attribute layoutDerivableFromModelledComponents : Boolean {
            doc /* The submitted model gives enough component information
                   to derive the repository layout. */
        }
        in attribute scaffoldReturnedToAgent : Boolean;
        in attribute generationBlockerReported : Boolean;

        assume constraint applicable {
            not modelReadable or not layoutDerivableFromModelledComponents
        }

        require constraint requiredOutcome {
            not scaffoldReturnedToAgent and generationBlockerReported
        }
    }

    dependency approvedUseCase from returnModelDerivedRepositoryScaffold,
        reportBlockedRepositoryScaffold
        to GenerateStructureForNewRepository;
}
