"""Run the UC05 Stage 7 scope and exchange controls with modeled receipts."""
import json
from pathlib import Path

from check_uc01_workflow import invoke

ROOT = Path(__file__).resolve().parents[2]


def main():
    expectations = {
        "validModel": True,
        "unrelatedEntry": False,
        "unrelatedModelSnapshot": False,
        "unrelatedInvocation": False,
        "unrelatedRequest": False,
        "consumedRequest": False,
        "missingModel": False,
        "validReadFailure": True,
        "unrelatedReadFailure": False,
        "contradictoryModel": False,
        "validModule": True,
        "unrelatedModuleSnapshot": False,
        "unrelatedPackageDirectory": False,
        "missingModule": False,
        "verifiedModuleGap": True,
        "contradictoryModule": False,
    }
    source = """package UC05AuthorityTrace {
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
            """ + "\n".join(f"out attribute {name} : Boolean;" for name in expectations) + """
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
    }"""
    report, = invoke("sysml", [ROOT / "model"], ["-action", "UC05AuthorityTrace::check"], source)
    observed = {p["name"]: json.loads(p["value"]) for p in report["values"] if p["name"] in expectations}
    assert observed == expectations, (observed, expectations)
    print(f"{len(expectations)} UC05 provider binding controls passed")


if __name__ == "__main__":
    main()
