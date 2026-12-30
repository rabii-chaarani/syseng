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
                in attribute :>> selectedBehaviour = "behaviour10";
                in attribute :>> selectedCase = "case10";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour10", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case10", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour10", caseId = "case10", target = new VerificationTarget(caseId = "case10", modelRevision = "revision10", criteria = "criteria10", checkId = "check10", functions = ("primary10", "helper10"), buildId = "build10"), cause = (), observations = "resolve 10"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 10", ended = new EndedExecution(actualBuild = (), termination = "normal", observations = ("behaviour 10", "output 10")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 10", "launch 10", "behaviour 10", "output 10") and call.reply.cause == "tested build unavailable" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }