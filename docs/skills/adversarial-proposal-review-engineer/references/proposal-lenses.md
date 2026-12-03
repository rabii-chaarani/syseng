# Proposal lenses

Use these lenses to generate falsifiable challenges to software engineering and technology strategy proposals. They are prompts for relevant investigation, not mandatory findings or universal business rules. Verify the strongest available mitigation before retaining a concern.

| Lens | Decision-critical question |
| --- | --- |
| Strategic logic | Why should the proposed intervention produce the stated organizational outcome? |
| Technical feasibility | Can the required capabilities operate under the proposed constraints? |
| Architecture and integration | Do interfaces, ownership, migration, and failure semantics support the plan? |
| Economics and affordability | Are costs, benefits, cash timing, capacity, and opportunity costs coherent? |
| Options and vendor choice | Does the preferred path outperform credible alternatives on the user's criteria? |
| Delivery and roadmap | Can available people and dependencies deliver the promised scope and timing? |
| Adoption and operating model | Will the change be used, supported, owned, and sustained? |
| Security, rights, and governance | Can the proposal lawfully and operationally obtain its required authority, data, and protections? |
| Risk and staged commitment | Do safeguards and decision gates control the exposure that matters? |

## Strategic logic

Identify the beneficiary, buyer or sponsor, behavior that must change, and measurement linking the intervention to value. Test whether the proposal addresses a demonstrated problem, a stakeholder preference, or a hypothesis. Technology availability and a compelling demo do not independently establish the business problem or adoption.

Inspect the causal leap from capability to outcome: faster queries to faster decisions, an AI assistant to labor savings, platform reuse to lower delivery costs, or a new product to obtainable revenue. Check whether the benefit also depends on process changes, incentives, training, integration, or additional staffing. Separate revenue, cost avoidance, released capacity, and nonfinancial benefits.

Look for conflicting objectives and constraints. Do not penalize a legitimate strategic investment merely because near-term financial returns are not its stated objective. Assess whether the proposed success measures actually test the user's objective and whether failure could be recognized soon enough to change course.

## Technical feasibility

Trace the required workload, data quality, correctness, latency, reliability, integration, hosting, and resource assumptions. Distinguish demonstrated functionality, supplier promises, prototypes, estimates, and capabilities still to be built. A prototype with favorable data may not establish production limits, but it can support a bounded next experiment.

For consequential capacity or service claims, identify the configuration and dependencies that supply the guarantee. Verify whether the proposal relies on service defaults, optional features, paid tiers, or application behavior. Do not infer guarantees from marketing names such as "exactly once," "secure," or "enterprise ready."

For AI proposals, test the connection between model quality and the actual task. Inspect evaluation relevance, output validation, human review capacity, data and tool permissions, model change handling, recurring inference cost, and the consequences of wrong outputs. Avoid assuming that all errors can reach external actions or that aggregate benchmark performance proves suitability.

## Architecture and integration

Examine ownership of state, public contracts, version compatibility, consistency, idempotency, recovery, and the boundary between local and remote outcomes. Verify both sides of integrations when the strategic benefit depends on them. A timeout can leave a remote result unknown; identify who can reconcile or safely retry it.

Include migration, coexistence, data transformation, decommissioning, support, and fallback in plans that replace existing systems. Challenge a saving that assumes immediate retirement when consumers or contracts require parallel operation. Respect a documented forward-recovery strategy rather than assuming every migration must be reversible.

Keep technical criticism attached to the proposal's consequential claim. A repository may need deeper investigation to test a claim, but this skill does not silently expand into a full code or security audit.

## Economics and affordability

Read [quantitative checks](quantitative-checks.md) when numerical claims matter. Validate cost drivers and the transition period, including implementation, migration, parallel systems, integration, cloud usage, supplier support, training, security work, and decommissioning.

Separate committed revenue or budget from interest, pipeline, targets, and forecasts. Identify which benefits are cash savings, capacity release, or strategic options, and what action realizes them. Do not count the same staff time as both cash reduction and spare capacity without an explicit operational change.

Consider affordability during the transition, rather than only a steady-state run rate. Trace who pays, when cash is needed, and whether a delayed benefit or adoption shortfall could change the requested commitment. External benchmarks cannot supply missing internal costs or financing terms.

## Options and vendor choice

Assess build, buy, partner, extend, delay, and minimum-change options when relevant to the request. Compare equivalent outcomes, time horizons, workloads, and full lifecycle obligations. State material exclusions in a vendor quote or internal estimate; a cheap prototype is not automatically comparable to a supported production service.

Investigate switching cost, data export, portability, service guarantees, contractual dependency, pricing exposure, end-of-life risk, and the available exit path. Existing proprietary technology or open-source licensing is not a defect by itself; connect the restriction to the proposed operating model and evidence.

Use the user's criteria and constraints. If an option loses under one criterion but wins under another, show the trade-off. Do not invent weights, conceal them in an overall score, or treat the status quo as costless and risk-free.

## Delivery and roadmap

Check scope, staffing allocations, skills, effective availability, lead times, dependencies, decision ownership, and the critical path. Distinguish headcount from usable capacity and calendar duration from effort. Trace shared specialist bottlenecks across the roadmap; parallel diagrams do not create parallel capacity.

Look for unresolved prerequisites such as hiring, access approvals, data preparation, procurement, partner integration, or customer acceptance. A budget allocation does not establish staff availability, and a target date does not establish a feasible schedule. Verify whether contingency and an explicit fallback address the specific dependency.

For an experiment, assess whether its effort and success criteria can answer the decision it is intended to enable. For rollout, examine acceptance, observability, support, training, and operational ownership as part of delivery, rather than optional work after launch.

## Adoption and operating model

Determine who will use the capability, how it fits existing work, and what incentive or constraint drives adoption. Distinguish enthusiastic stakeholder feedback from observed behavior and purchasing authority. Identify whether the proposal assumes unplanned workflow changes, manual reviews, or customer integration labor.

Check ownership after delivery: service levels, incident response, ongoing upgrades, data maintenance, model evaluation, vendor management, and recurring funding. Avoid assuming a small pilot needs the same operational structure as a production dependency; connect ownership requirements to the actual commitment.

## Security, rights, and governance

Inspect requirements for sensitive data, access boundaries, identity, tenant isolation, secrets, third-party transmission, retention, and auditability. Establish whose permissions and data rights the proposed use requires. Access for a pilot does not automatically imply permission for redistribution, model training, commercial use, or production deployment.

Verify applicable contractual, procurement, standards, and regulatory claims using authoritative sources for the actual jurisdiction and use. Distinguish a customer requirement from an optional framework. An unknown permission is an unresolved dependency; do not declare a legal breach without evidence.

Treat confidential evidence carefully during research. Review authority does not authorize sharing private proposal text, customer identifiers, bid terms, or security details with external search services or counterparties.

## Risk and staged commitment

Focus on risks whose failure could reverse the decision or create exposure that is hard to recover from. Test mitigations against concrete failure mechanisms and independent dependencies. Do not multiply invented probabilities or pretend correlated assumptions form independent safety layers.

Distinguish a bounded experiment from a commitment that presupposes its results. Consider stage gates, smaller tranches, reversible scope, contractual conditions, reconciliation, or fallback when they address the actual concern. Proposed alternatives remain recommendations for the decision owner.

Check whether thresholds and stop conditions are observable, timely, and connected to a decision. "Monitor performance" or "manage the risk" supplies little assurance without evidence, ownership, and a feasible response. Preserve sound safeguards instead of turning every uncertainty into a demand to stop.
