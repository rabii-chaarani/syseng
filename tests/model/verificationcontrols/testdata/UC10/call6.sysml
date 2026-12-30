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
                in attribute :>> selectedBehaviour = "behaviour6";
                in attribute :>> selectedCase = "case6";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour6", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case6", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour6", caseId = "case6", target = new VerificationTarget(caseId = "case6", modelRevision = "revision6", criteria = "criteria6", checkId = "check6", functions = ("primary6", "helper6"), buildId = "build6"), cause = (), observations = "resolve 6"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 6", ended = new EndedExecution(actualBuild = "build6", termination = "normal", observations = ("behaviour 6", "output 6")), determination = VerificationVerdict::failed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::failed and call.reply.observations == ("behaviour 6", "output 6") and call.reply.cause == () and call.reply.modelRevision == "revision6" and call.reply.testedBuild == "build6";
            }
            then done;
        }
    }