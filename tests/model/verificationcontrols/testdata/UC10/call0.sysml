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
                in attribute :>> selectedBehaviour = "behaviour0";
                in attribute :>> selectedCase = "case0";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour0", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case0", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour0", caseId = "case0", target = (), cause = "missing link", observations = "resolve 0"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 0", ended = new EndedExecution(actualBuild = "build0", termination = "normal", observations = ("behaviour 0", "output 0")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 0") and call.reply.cause == "missing link" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }