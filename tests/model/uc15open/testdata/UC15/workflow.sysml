package UC15Trace {
        private import ScalarValues::*;
        private import SysengUC15Workflow::*;
        private import SysengUC15Effect::*;
    action scenario0 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-0");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-0"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario1 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "attempt-1");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "attempt-1"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario2 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-2");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-2"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario3 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "attempt-3");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "attempt-3"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario4 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-4");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-4"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario5 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-5");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-5"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario6 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-6");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "alternate", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-6"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario7 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "draft", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-7");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "draft", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-7"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario8 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "revised", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-8");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "revised", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-8"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario9 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-9");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-9"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario10 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-10");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-10"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario11 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "write", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-11");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "write", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-11"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario12 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "write", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-12");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "write", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-12"), independentRulesPermit = false));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario13 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-13");
                in item :>> effects = ();
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario14 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-14");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-14"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "later", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-14"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-14"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario15 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-15");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-15"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "another"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario16 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-16");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-16"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "write", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-16"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario17 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-17");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-17"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "other", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-17"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario18 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-18");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-18"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "new", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-18"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario19 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-19");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-19"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "draft", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-19"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario20 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-20");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-20"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "replacement", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-20"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario21 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-21");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-21"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = false, attemptId = "attempt-21"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }
action scenario22 {
            out attribute reply : String;
            out attribute verdict : String;
            out attribute observed : String[*] ordered nonunique;
            first start;
            then action run : EnforceOperationWorkflow {
                in item :>> attempt = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-22");
                in item :>> effects = (new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = true, stepPermits = true, attemptId = "attempt-22"), independentRulesPermit = true), new ProposedEffect(current = new AttemptConditions(operation = "read", workflow = "baseline", step = "review", route = "syseng", requiredTool = "syseng", requiredStep = "review", toolAvailable = false, stepPermits = true, attemptId = "attempt-22"), independentRulesPermit = true));
            }
            then action inspect {
                assign reply := run.replyTo;
                assign verdict := run.decision;
                assign observed := run.effectOutcomes;
            }
            then done;
        }}