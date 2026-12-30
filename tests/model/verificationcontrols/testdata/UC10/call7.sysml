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
                in attribute :>> selectedBehaviour = "behaviour7";
                in attribute :>> selectedCase = "case7";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour7", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case7", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour7", caseId = "case7", target = new VerificationTarget(caseId = "case7", modelRevision = "revision7", criteria = "criteria7", checkId = "check7", functions = ("primary7", "helper7"), buildId = "build7"), cause = (), observations = "resolve 7"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 7", ended = new EndedExecution(actualBuild = "build7", termination = "early", observations = ("behaviour 7", "output 7")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::passed and call.reply.observations == ("behaviour 7", "output 7") and call.reply.cause == () and call.reply.modelRevision == "revision7" and call.reply.testedBuild == "build7";
            }
            then done;
        }
    }