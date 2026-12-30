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
                in attribute :>> selectedBehaviour = "behaviour8";
                in attribute :>> selectedCase = "case8";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour8", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case8", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour8", caseId = "case8", target = new VerificationTarget(caseId = "case8", modelRevision = "revision8", criteria = "criteria8", checkId = "check8", functions = ("primary8", "helper8"), buildId = "build8"), cause = (), observations = "resolve 8"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 8", ended = new EndedExecution(actualBuild = "build8", termination = "normal", observations = ("behaviour 8", "output 8")), determination = VerificationVerdict::inconclusive, reason = "insufficient normal evidence 8");
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 8", "launch 8", "behaviour 8", "output 8") and call.reply.cause == "insufficient normal evidence 8" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }