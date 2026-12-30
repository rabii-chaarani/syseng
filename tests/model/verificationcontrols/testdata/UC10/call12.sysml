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
                in attribute :>> selectedBehaviour = "behaviour12";
                in attribute :>> selectedCase = "case12";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour12", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case12", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 12", ended = new EndedExecution(actualBuild = "build12", termination = "normal", observations = ("behaviour 12", "output 12")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == () and call.reply.cause == "selection does not resolve uniquely" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }