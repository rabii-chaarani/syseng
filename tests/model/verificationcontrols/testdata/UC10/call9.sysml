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
                in attribute :>> selectedBehaviour = "behaviour9";
                in attribute :>> selectedCase = "case9";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour9", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case9", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour9", caseId = "case9", target = new VerificationTarget(caseId = "case9", modelRevision = "revision9", criteria = "criteria9", checkId = "check9", functions = ("primary9", "helper9"), buildId = "build9"), cause = (), observations = "resolve 9"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 9", ended = new EndedExecution(actualBuild = "build9", termination = "early", observations = ("behaviour 9", "output 9")), determination = VerificationVerdict::inconclusive, reason = "insufficient early evidence 9");
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 9", "launch 9", "behaviour 9", "output 9") and call.reply.cause == "insufficient early evidence 9" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }