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
                in attribute :>> selectedBehaviour = "behaviour3";
                in attribute :>> selectedCase = "case3";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour3", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case3", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour3", caseId = "case3", target = (), cause = "missing build", observations = "resolve 3"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 3", ended = new EndedExecution(actualBuild = "build3", termination = "normal", observations = ("behaviour 3", "output 3")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 3") and call.reply.cause == "missing build" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }