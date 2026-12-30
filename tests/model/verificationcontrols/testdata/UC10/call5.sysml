package UC10Trace {
        private import ScalarValues::*;
        private import SequenceFunctions::*;
        private import ControlFunctions::*;
        private import SysengUC10Evidence::*;
        private import SysengUC10Workflow::*;
        private import SysengUC10Attempt::*;
        action exercise {
            out attribute correct : Boolean;
            first start;
            then action call : VerifyLinkedBehaviourWorkflow {
                in attribute :>> selectedBehaviour = "behaviour5";
                in attribute :>> selectedCase = "case5";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour5", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case5", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour5", caseId = "case5", target = new VerificationTarget(caseId = "case5", modelRevision = "revision5", criteria = "criteria5", checkId = "check5", functions = ("primary5", "helper5"), buildId = "build5"), cause = (), observations = "resolve 5"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 5", ended = new EndedExecution(actualBuild = "build5", termination = "normal", observations = ("behaviour 5", "output 5")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::passed and call.reply.observations == ("behaviour 5", "output 5") and call.reply.cause == () and call.reply.modelRevision == "revision5" and call.reply.testedBuild == "build5";
            }
            then done;
        }
    }