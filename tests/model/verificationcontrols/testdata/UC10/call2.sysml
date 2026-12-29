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
                in attribute :>> selectedBehaviour = "behaviour2";
                in attribute :>> selectedCase = "case2";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour2", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case2", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour2", caseId = "case2", target = (), cause = "missing check", observations = "resolve 2"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 2", ended = new EndedExecution(actualBuild = "build2", termination = "normal", observations = ("behaviour 2", "output 2")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 2") and call.reply.cause == "missing check" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }