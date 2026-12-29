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
                in attribute :>> selectedBehaviour = "behaviour13";
                in attribute :>> selectedCase = "case13";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour13", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case13", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour13", caseId = "case13", target = new VerificationTarget(caseId = "case13", modelRevision = "revision13", criteria = "criteria13", checkId = "check13", functions = ("primary13", "helper13"), buildId = "build13"), cause = (), observations = "resolve 13"), new ResolutionEvidence(behaviour = "behaviour13", caseId = "case13", target = new VerificationTarget(caseId = "case13", modelRevision = "revision13", criteria = "criteria13", checkId = "check13", functions = ("primary13", "helper13"), buildId = "build13"), cause = (), observations = "resolve 13"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 13", ended = new EndedExecution(actualBuild = "build13", termination = "normal", observations = ("behaviour 13", "output 13")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 13", "resolve 13") and call.reply.cause == "selection does not resolve uniquely" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }