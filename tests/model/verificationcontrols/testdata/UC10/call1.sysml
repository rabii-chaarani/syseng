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
                in attribute :>> selectedBehaviour = "behaviour1";
                in attribute :>> selectedCase = "case1";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour1", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case1", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour1", caseId = "case1", target = (), cause = "missing case", observations = "resolve 1"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 1", ended = new EndedExecution(actualBuild = "build1", termination = "normal", observations = ("behaviour 1", "output 1")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 1") and call.reply.cause == "missing case" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }