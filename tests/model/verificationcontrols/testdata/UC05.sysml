package UC05AuthorityTrace {
        private import ScalarValues::*;
        private import SysengWorkflowContracts::*;
        private import SysengModelEvidenceInterface::*;
        private import SysengRepositoryEvidenceInterface::RepositoryEvidenceResult;
        private import SysengUC05SourceEvidenceInterface::*;
        private import SysengUC05SourceBindingInterface::*;

        action check {
            item sameScope : EvidenceScope = new EvidenceScope(projectId = "project", snapshotId = "ab");
            item otherScope : EvidenceScope = new EvidenceScope(projectId = "project", snapshotId = "cd");
            item selected : BoundModelSelection = new BoundModelSelection(scope = sameScope, modelEntry = "source.sysml");
            item otherEntry : BoundModelSelection = new BoundModelSelection(scope = sameScope, modelEntry = "other.sysml");
            item expected : EvidenceExchange = new EvidenceExchange(invocationId = "ab", requestId = "1");
            item wrongInvocation : EvidenceExchange = new EvidenceExchange(invocationId = "cd", requestId = "1");
            item wrongRequest : EvidenceExchange = new EvidenceExchange(invocationId = "ab", requestId = "2");
            item sameModel : SourceGenerationReceipt = new SourceGenerationReceipt(selection = selected);
            item wrongModel : SourceGenerationReceipt = new SourceGenerationReceipt(selection = otherEntry);
            item readFailure : ModelSelectionReadFailure = new ModelSelectionReadFailure(scope = sameScope, reason = "unreadable");
            item module : GoModuleObservation = new GoModuleObservation(packageDirectory = "modules/core/logic",
                status = GoModuleStatus::resolved, root = "modules/core", modulePath = "example.test/uc05");
            item moduleGap : GoModuleObservation = new GoModuleObservation(packageDirectory = "modules/core/logic",
                status = GoModuleStatus::unavailable, gap = "module missing");
            item badModule : GoModuleObservation = new GoModuleObservation(packageDirectory = "modules/core/logic",
                status = GoModuleStatus::resolved, root = "modules/core", modulePath = "example.test/uc05", gap = "contradictory");
            out attribute validModel : Boolean;
out attribute unrelatedEntry : Boolean;
out attribute unrelatedModelSnapshot : Boolean;
out attribute unrelatedInvocation : Boolean;
out attribute unrelatedRequest : Boolean;
out attribute consumedRequest : Boolean;
out attribute missingModel : Boolean;
out attribute validReadFailure : Boolean;
out attribute unrelatedReadFailure : Boolean;
out attribute contradictoryModel : Boolean;
out attribute validModule : Boolean;
out attribute unrelatedModuleSnapshot : Boolean;
out attribute unrelatedPackageDirectory : Boolean;
out attribute missingModule : Boolean;
out attribute verifiedModuleGap : Boolean;
out attribute contradictoryModule : Boolean;
            first start;
            then action observe {
                assign validModel := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = expected, sourceGeneration = sameModel));
                assign unrelatedEntry := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = expected, sourceGeneration = wrongModel));
                assign unrelatedModelSnapshot := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = otherScope, exchange = expected, sourceGeneration = sameModel));
                assign unrelatedInvocation := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = wrongInvocation, sourceGeneration = sameModel));
                assign unrelatedRequest := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = wrongRequest, sourceGeneration = sameModel));
                assign consumedRequest := AcceptsSourceGenerationFacts(selected, (),
                    new ModelEvidenceResult(scope = sameScope, exchange = expected, sourceGeneration = sameModel));
                assign missingModel := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = expected, blocker = "entry unreadable"));
                assign validReadFailure := AcceptsSourceGenerationReadFailure(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = expected, sourceGenerationReadFailure = readFailure));
                assign unrelatedReadFailure := AcceptsSourceGenerationReadFailure(selected, expected,
                    new ModelEvidenceResult(scope = otherScope, exchange = expected, sourceGenerationReadFailure = readFailure));
                assign contradictoryModel := AcceptsSourceGenerationFacts(selected, expected,
                    new ModelEvidenceResult(scope = sameScope, exchange = expected, sourceGeneration = sameModel,
                        sourceGenerationReadFailure = readFailure));
                assign validModule := AcceptsGoModuleIdentity(selected, expected, "modules/core/logic",
                    new RepositoryEvidenceResult(scope = sameScope, exchange = expected, goModule = module));
                assign unrelatedModuleSnapshot := AcceptsGoModuleIdentity(selected, expected, "modules/core/logic",
                    new RepositoryEvidenceResult(scope = otherScope, exchange = expected, goModule = module));
                assign unrelatedPackageDirectory := AcceptsGoModuleIdentity(selected, expected, "incorrect",
                    new RepositoryEvidenceResult(scope = sameScope, exchange = expected, goModule = module));
                assign missingModule := AcceptsGoModuleIdentity(selected, expected, "modules/core/logic",
                    new RepositoryEvidenceResult(scope = sameScope, exchange = expected, goModule = moduleGap));
                assign verifiedModuleGap := AcceptsGoModuleGap(selected, expected, "modules/core/logic",
                    new RepositoryEvidenceResult(scope = sameScope, exchange = expected, goModule = moduleGap));
                assign contradictoryModule := AcceptsGoModuleIdentity(selected, expected, "modules/core/logic",
                    new RepositoryEvidenceResult(scope = sameScope, exchange = expected, goModule = badModule));
            }
            then done;
        }
    }