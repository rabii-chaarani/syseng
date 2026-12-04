package SysengUC04ScaffoldVerificationExecution {
    private import ScalarValues::Boolean;
    private import ScalarValues::Integer;
    private import ControlFunctions::*;
    private import SequenceFunctions::*;
    private import SysengSystem::Syseng;
    private import SysengUC04Workflow::*;
    private import VerificationCases::VerdictKind;

    item def ScaffoldExample {
        doc /* Scoped ownership evidence and independently expected placements. */
        item submission : ScaffoldSubmission;
        item expected : RepositoryScaffold;
    }

    calc def IncludesPlacements {
        doc /* Compare placement segments independent of directory order. */
        in ref actual : DirectoryPlacement[*];
        in ref expected : DirectoryPlacement[*];
        return attribute matches : Boolean = expected->forAll {
            in placement : DirectoryPlacement;
            actual->exists {
                in directory : DirectoryPlacement;
                directory.segments == placement.segments
            }
        };
    }

    analysis def CheckScaffoldPlacements {
        doc /* Verify the model's derived placement inventory. */
        subject system : Syseng;
        in item example : ScaffoldExample;
        out attribute returned : Boolean;
        out attribute actualCount : Integer;
        out attribute expectedPlacementsPresent : Boolean;
        objective { doc /* Compare the returned placements to the fixture. */ }

        first start;
        then action generate : GenerateRepositoryScaffoldWorkflow {
            in item :>> submitted = example.submission;
        }
        then action observe {
            assign returned := generate.scaffold->notEmpty();
            assign actualCount := if returned ? generate.scaffold.directories->size() else 0;
            assign expectedPlacementsPresent := if returned
                ? IncludesPlacements(generate.scaffold.directories, example.expected.directories)
                else false;
        }
        then done;

        return verdict : VerdictKind =
            if returned and actualCount == example.expected.directories->size()
                and expectedPlacementsPresent and generate.blocker->isEmpty()
            ? VerdictKind::pass else VerdictKind::fail;
    }

    dependency modeledVerification from SysengUC04Verification::VerifyScaffoldDerivedFromModelledComponents
        to CheckScaffoldPlacements;
}
