package Stage9UC02PlanningFixtures {
    private import ScalarValues::String;
    private import SysengPlanningTypes::*;
    private import SysengUC02Attempt::*;
    private import SysengUC02Dispatch::*;
    private import SysengUC02CorrectionVerificationExecution::PlanningVerificationSubject;
    private import SysengUC02PlanningVerificationObservations::*;
    private import SysengUC02PlanVerificationObservations::PlanObservation;
    private import SysengUC02PlanningVerificationExamples::PlanningExample;

    part system : PlanningVerificationSubject;
    item earlier : PlanningRevision = new PlanningRevision(
            revisionKey = "old",
            scenarioNames = ("Report", "Review", "DeclaredA", "RuleHead", "NoOutcome", "BadOrder"),
            declaredLinks = (
                new PrerequisiteLink(dependent = "Report", prerequisite = "Common"),
                new PrerequisiteLink(dependent = "Review", prerequisite = "Common"),
                new PrerequisiteLink(dependent = "DeclaredA", prerequisite = "DeclaredB"),
                new PrerequisiteLink(dependent = "DeclaredB", prerequisite = "DeclaredA"),
                new PrerequisiteLink(dependent = "RuleHead", prerequisite = "RuleTail"),
                new PrerequisiteLink(dependent = "Common", prerequisite = "Base")),
            indeterminateOrderFor = ("BadOrder"),
            tasksByIdentity = (
                new ImplementationTask(
                    sourceElement = "BadOrder",
                    prerequisites = (),
                    observableOutcome = "old BadOrder ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Base",
                    prerequisites = (),
                    observableOutcome = "old Base ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Common",
                    prerequisites = (),
                    observableOutcome = "old Common ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "DeclaredA",
                    prerequisites = (),
                    observableOutcome = "old DeclaredA ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "DeclaredB",
                    prerequisites = (),
                    observableOutcome = "old DeclaredB ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "NoOutcome",
                    prerequisites = (),
                    observableOutcome = (),
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Option",
                    prerequisites = (),
                    observableOutcome = "old Option ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Report",
                    prerequisites = (),
                    observableOutcome = "old Report ready",
                    actions = ("Compile"),
                    components = ("Worker"),
                    interfaces = ("Shared"),
                    verificationCases = ("Check"),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Review",
                    prerequisites = (),
                    observableOutcome = "old Review ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "RuleHead",
                    prerequisites = (),
                    observableOutcome = "old RuleHead ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "RuleTail",
                    prerequisites = (),
                    observableOutcome = "old RuleTail ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Shared",
                    prerequisites = (),
                    observableOutcome = "old Shared ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ())));
    item newer : PlanningRevision = new PlanningRevision(
            revisionKey = "new",
            scenarioNames = ("Report", "Review", "DeclaredA", "RuleHead", "NoOutcome", "BadOrder"),
            declaredLinks = (
                new PrerequisiteLink(dependent = "Report", prerequisite = "Common"),
                new PrerequisiteLink(dependent = "Review", prerequisite = "Common"),
                new PrerequisiteLink(dependent = "DeclaredA", prerequisite = "DeclaredB"),
                new PrerequisiteLink(dependent = "DeclaredB", prerequisite = "DeclaredA"),
                new PrerequisiteLink(dependent = "RuleHead", prerequisite = "RuleTail"),
                new PrerequisiteLink(dependent = "Common", prerequisite = "Base")),
            indeterminateOrderFor = ("BadOrder"),
            tasksByIdentity = (
                new ImplementationTask(
                    sourceElement = "BadOrder",
                    prerequisites = (),
                    observableOutcome = "new BadOrder ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Base",
                    prerequisites = (),
                    observableOutcome = "new Base ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Common",
                    prerequisites = (),
                    observableOutcome = "new Common ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "DeclaredA",
                    prerequisites = (),
                    observableOutcome = "new DeclaredA ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "DeclaredB",
                    prerequisites = (),
                    observableOutcome = "new DeclaredB ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "NoOutcome",
                    prerequisites = (),
                    observableOutcome = (),
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Option",
                    prerequisites = (),
                    observableOutcome = "new Option ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Report",
                    prerequisites = (),
                    observableOutcome = "new Report ready",
                    actions = ("Compile"),
                    components = ("Worker"),
                    interfaces = ("Shared"),
                    verificationCases = ("Check"),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Review",
                    prerequisites = (),
                    observableOutcome = "new Review ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "RuleHead",
                    prerequisites = (),
                    observableOutcome = "new RuleHead ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "RuleTail",
                    prerequisites = (),
                    observableOutcome = "new RuleTail ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ()),
                new ImplementationTask(
                    sourceElement = "Shared",
                    prerequisites = (),
                    observableOutcome = "new Shared ready",
                    actions = (),
                    components = (),
                    interfaces = (),
                    verificationCases = (),
                    gapNotes = ())));
    item stale : RequestEvidence = new RequestEvidence(
        requestId = "unrelated", callerId = "other", modelRevision = "new",
        scenarioSelections = "Review", unresolvedSelections = (), closed = true, plan = (), rulesUsed = ());

    item agentPlan : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        checksCandidateReuse = false);

    item engineerPlan : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        checksCandidateReuse = false);

    item newRevision : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R8",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "new",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R8",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R8",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Shared", "Report", "Review"),
                outcomes = (
                    "new Base ready",
                    "new Common ready",
                    "new Shared ready",
                    "new Report ready",
                    "new Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R8",
                modelRevision = "new",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R8",
            recipient = "agent",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R8",
                modelRevision = "new",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        checksCandidateReuse = false);

    item changedRules : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Option", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Option ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared",
                    "Review:Option"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        checksCandidateReuse = false);

    item repeatPlan : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R9",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R9",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R9",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R9",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R9",
            recipient = "agent",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R9",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        checksCandidateReuse = false);

    item reverseSelections : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Review", "Report")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Review", "Report"),
                closed = true,
                rules = ("shared interface"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Review", "Report"),
                closed = true,
                rules = ("shared interface"))),
        checksCandidateReuse = false);

    item repeatChangedRules : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R10",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R10",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R10",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Option", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Option ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared",
                    "Review:Option"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R10",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R10",
            recipient = "agent",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R10",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        checksCandidateReuse = false);

    item foreignContinuation : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "X")),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = (
                new ScenarioSelectionCorrection(unresolvedSelection = "X", replacementSelection = "Review"))),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "unresolvedSelections",
            details = ("X"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "X"),
                closed = false,
                rules = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "X"),
                closed = false,
                rules = ())),
        checksCandidateReuse = false);

    item configuredRules : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (),
                resolvedRules = (),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "configureRules",
            details = ("Configure planning rules."),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = false,
                rules = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface"))),
        checksCandidateReuse = false);

    item declaredCycle : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("DeclaredA")),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "blockingModelGap",
            details = ("Cannot determine a valid prerequisite order for the selected tasks"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("DeclaredA"),
                closed = true,
                rules = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("DeclaredA"),
                closed = true,
                rules = ())),
        checksCandidateReuse = false);

    item derivedCycle : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "return edge",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "RuleTail", prerequisite = "RuleHead")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "return edge",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "RuleTail", prerequisite = "RuleHead")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("RuleHead")),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "blockingModelGap",
            details = ("Cannot determine a valid prerequisite order for the selected tasks"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("RuleHead"),
                closed = true,
                rules = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "refused",
            details = (),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("RuleHead"),
                closed = true,
                rules = ())),
        checksCandidateReuse = false);

    calc def MissingEvidenceExample {
        doc /* Exercise a known gap in an otherwise resolved request and
               verify that its closed record is retained after refusal. */
        in attribute selection : String;
        in attribute gap : String;
        item closedRecord : RetainedPlanningObservation = new RetainedPlanningObservation(
            recordId = "R7", modelRevision = "old", selections = (selection),
            closed = true, rules = ());
        return item example : PlanningExample = new PlanningExample(
            initial = new StartPlanning(
                callerId = "engineer", observations = declaredCycle.initial.observations,
                modelRevision = "old", scenarioSelections = (selection)),
            followUp = declaredCycle.followUp,
            expectedInitial = new PlanningObservation(
                requestId = "R7", recipient = "engineer", outcome = "blockingModelGap",
                details = (gap), retained = closedRecord, plan = declaredCycle.expectedInitial.plan),
            expectedFollowUp = new PlanningObservation(
                requestId = "R7", recipient = "engineer", outcome = "refused",
                details = (), retained = closedRecord, plan = declaredCycle.expectedFollowUp.plan));
    }

    item indeterminateOrder : PlanningExample =
        MissingEvidenceExample("BadOrder", "BadOrder has indeterminate prerequisite order");
    item missingOutcome : PlanningExample =
        MissingEvidenceExample("NoOutcome", "NoOutcome lacks an observable outcome");

    item repairedAgentRules : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ConfiguredPlanningRule(content = "broken")),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = "broken rule",
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "ruleBlocker",
            details = ("broken rule"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = false,
                rules = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Option", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Option ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared",
                    "Review:Option"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        checksCandidateReuse = false);

    item retriedAgentSave : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                ruleBlocker = (),
                saveSucceeded = false,
                saveBlocker = "store unavailable"),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "agent",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (),
                resolvedRules = (),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "saveBlocker",
            details = ("store unavailable"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = false,
                rules = ("shared interface", "include option"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "agent",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Option", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Option ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared",
                    "Review:Option"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        checksCandidateReuse = true);

    item repairedEngineerRules : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ConfiguredPlanningRule(content = "broken")),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared")))),
                ruleBlocker = "broken rule",
                saveSucceeded = true,
                saveBlocker = ()),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "ruleBlocker",
            details = ("broken rule"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = false,
                rules = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Option", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Option ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared",
                    "Review:Option"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        checksCandidateReuse = false);

    item retriedEngineerSave : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "R7",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                resolvedRules = (
                    new ResolvedPlanningRule(
                        content = "shared interface",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Report", prerequisite = "Shared"),
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Shared"))),
                    new ResolvedPlanningRule(
                        content = "include option",
                        prerequisiteLinks = (
                            new PrerequisiteLink(dependent = "Review", prerequisite = "Option")))),
                ruleBlocker = (),
                saveSucceeded = false,
                saveBlocker = "store unavailable"),
            modelRevision = "old",
            scenarioSelections = ("Report", "Review")),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            observations = new PlanningAttempt(
                allocatedId = "different",
                record = stale,
                pending = CallRoute::saveRetry,
                revisions = (newer, earlier),
                configuredRules = (),
                resolvedRules = (),
                ruleBlocker = (),
                saveSucceeded = true,
                saveBlocker = ()),
            requestId = "R7",
            corrections = ()),
        expectedInitial = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "saveBlocker",
            details = ("store unavailable"),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ()),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = false,
                rules = ("shared interface", "include option"))),
        expectedFollowUp = new PlanningObservation(
            requestId = "R7",
            recipient = "engineer",
            outcome = "plan",
            details = (),
            plan = new PlanObservation(
                tasks = ("Base", "Common", "Option", "Shared", "Report", "Review"),
                outcomes = (
                    "old Base ready",
                    "old Common ready",
                    "old Option ready",
                    "old Shared ready",
                    "old Report ready",
                    "old Review ready"),
                prerequisites = (
                    "Common:Base",
                    "Report:Common",
                    "Report:Shared",
                    "Review:Common",
                    "Review:Shared",
                    "Review:Option"),
                actions = ("Compile"),
                components = ("Worker"),
                interfaces = ("Shared"),
                cases = ("Check")),
            retained = new RetainedPlanningObservation(
                recordId = "R7",
                modelRevision = "old",
                selections = ("Report", "Review"),
                closed = true,
                rules = ("shared interface", "include option"))),
        checksCandidateReuse = true);
    item repairedRevision : PlanningRevision = new PlanningRevision(
        revisionKey = "repaired", scenarioNames = ("DeclaredA", "RuleHead"),
        declaredLinks = (new PrerequisiteLink(dependent = "DeclaredA", prerequisite = "DeclaredB"),
                         new PrerequisiteLink(dependent = "RuleHead", prerequisite = "RuleTail")),
        tasksByIdentity = (new ImplementationTask(sourceElement = "DeclaredA", observableOutcome = "declared scenario ready"),
                           new ImplementationTask(sourceElement = "DeclaredB", observableOutcome = "declared prerequisite ready"),
                           new ImplementationTask(sourceElement = "RuleHead", observableOutcome = "derived scenario ready"),
                           new ImplementationTask(sourceElement = "RuleTail", observableOutcome = "derived prerequisite ready")));
    item repairedRules : ResolvedPlanningRule = new ResolvedPlanningRule(content = "fixed graph");

    item repairedDeclaredCycle : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            modelRevision = "repaired",
            scenarioSelections = ("DeclaredA"),
            observations = new PlanningAttempt(
                allocatedId = "R8",
                pending = CallRoute::fresh,
                revisions = repairedRevision,
                configuredRules = repairedRules,
                resolvedRules = repairedRules,
                saveSucceeded = true)),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            requestId = "R8",
            observations = new PlanningAttempt(
                allocatedId = "R8",
                pending = CallRoute::fresh,
                revisions = repairedRevision,
                configuredRules = repairedRules,
                resolvedRules = repairedRules,
                saveSucceeded = true)),
        expectedInitial = new PlanningObservation(
            requestId = "R8",
            recipient = "engineer",
            outcome = "plan",
            details = (),
            retained = new RetainedPlanningObservation(
                recordId = "R8",
                modelRevision = "repaired",
                selections = ("DeclaredA"),
                closed = true,
                rules = ("fixed graph")),
            plan = new PlanObservation(
                tasks = ("DeclaredB", "DeclaredA"),
                outcomes = ("declared prerequisite ready", "declared scenario ready"),
                prerequisites = ("DeclaredA:DeclaredB"),
                actions = (),
                components = (),
                interfaces = (),
                cases = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R8",
            recipient = "engineer",
            outcome = "refused",
            details = (),
            retained = new RetainedPlanningObservation(
                recordId = "R8",
                modelRevision = "repaired",
                selections = ("DeclaredA"),
                closed = true,
                rules = ("fixed graph")),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ())));

    item repairedDerivedCycle : PlanningExample = new PlanningExample(
        initial = new StartPlanning(
            callerId = "engineer",
            modelRevision = "repaired",
            scenarioSelections = ("RuleHead"),
            observations = new PlanningAttempt(
                allocatedId = "R9",
                pending = CallRoute::fresh,
                revisions = repairedRevision,
                configuredRules = repairedRules,
                resolvedRules = repairedRules,
                saveSucceeded = true)),
        followUp = new ContinuePlanning(
            callerId = "engineer",
            requestId = "R9",
            observations = new PlanningAttempt(
                allocatedId = "R9",
                pending = CallRoute::fresh,
                revisions = repairedRevision,
                configuredRules = repairedRules,
                resolvedRules = repairedRules,
                saveSucceeded = true)),
        expectedInitial = new PlanningObservation(
            requestId = "R9",
            recipient = "engineer",
            outcome = "plan",
            details = (),
            retained = new RetainedPlanningObservation(
                recordId = "R9",
                modelRevision = "repaired",
                selections = ("RuleHead"),
                closed = true,
                rules = ("fixed graph")),
            plan = new PlanObservation(
                tasks = ("RuleTail", "RuleHead"),
                outcomes = ("derived prerequisite ready", "derived scenario ready"),
                prerequisites = ("RuleHead:RuleTail"),
                actions = (),
                components = (),
                interfaces = (),
                cases = ())),
        expectedFollowUp = new PlanningObservation(
            requestId = "R9",
            recipient = "engineer",
            outcome = "refused",
            details = (),
            retained = new RetainedPlanningObservation(
                recordId = "R9",
                modelRevision = "repaired",
                selections = ("RuleHead"),
                closed = true,
                rules = ("fixed graph")),
            plan = new PlanObservation(
                tasks = (),
                outcomes = (),
                prerequisites = (),
                actions = (),
                components = (),
                interfaces = (),
                cases = ())));
}
