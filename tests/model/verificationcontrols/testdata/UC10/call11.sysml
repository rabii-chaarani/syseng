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
                in attribute :>> selectedBehaviour = "behaviour11";
                in attribute :>> selectedCase = "case11";
                in item :>> resolutions = (new ResolutionEvidence(behaviour = "behaviour11", caseId = "other-case", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other observations"), new ResolutionEvidence(behaviour = "other-behaviour", caseId = "case11", target = new VerificationTarget(caseId = "other-case", modelRevision = "other-revision", criteria = "other-criteria", checkId = "other-check", functions = "other-function", buildId = "other-build"), cause = (), observations = "other behaviour observations"), new ResolutionEvidence(behaviour = "behaviour11", caseId = "case11", target = new VerificationTarget(caseId = "case11", modelRevision = "revision11", criteria = "criteria11", checkId = "check11", functions = ("primary11", "helper11"), buildId = "build11"), cause = (), observations = "resolve 11"));
                in item :>> runner = new RunnerEvidence(launchCause = (), launchObservations = "launch 11", ended = new EndedExecution(actualBuild = "decoy-build", termination = "normal", observations = ("behaviour 11", "output 11")), determination = VerificationVerdict::passed, reason = ());
            }
            then action inspect {
                assign correct := call.reply.verdict == VerificationVerdict::inconclusive and call.reply.observations == ("resolve 11", "launch 11", "behaviour 11", "output 11") and call.reply.cause == "tested build differs from selected build" and call.reply.modelRevision == () and call.reply.testedBuild == ();
            }
            then done;
        }
    }