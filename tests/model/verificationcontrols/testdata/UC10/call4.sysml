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
                in attribute :>> selectedBehaviour = "behaviour4";
                in attribute :>> selectedCase = "case4";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour4", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case4", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour4", caseId = "case4", target = new VerificationTarget(caseId = "case4", modelRevision = "revision4", criteria = "criteria4", checkId = "check4", functions = ("primary4", "helper4"), buildId = "build4"), cause = (), observations = "resolve 4"));
                in item :>> runner = new RunnerEvidence(launchCause = "build unavailable at start", launchObservations = "launch 4", ended = new EndedExecution(actualBuild = "build4", termination = "normal", observations = ("behaviour 4", "output 4")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 4", "launch 4") and call.reply.cause == "build unavailable at start" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }