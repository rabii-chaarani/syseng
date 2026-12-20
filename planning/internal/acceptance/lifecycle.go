package acceptance

// These observations are tied to the state guards in the pinned catalog.
// Review them alongside the model when extending the approval inventory.
var lifecycleOutcomes = map[string]string{
	"UC01": "A question requests input, a retry requests rework, a timeout reports validation timeout, and completion finishes the workflow. Other outcomes halt it. Further submissions cannot start another evaluation in a terminal state.",
	"UC02": "Evaluate each call against the last accepted record. Without one, await submission. Route open records to correction, rule retry or save retry according to the pending route. A closed record remains closed on refusal.",
	"UC03": "Accept the first request only. Return either the structure or the failure, never both.",
	"UC04": "Return either the generated scaffold or the blocker, never both.",
	"UC05": "Report delivered files as complete or incomplete according to the reply. When there are no files and a blocker, report the blocker.",
	"UC06": "Return clarification only when context is absent, or context only when clarification is absent.",
	"UC07": "Present material only without a blocker. A blocked review returns no material or missing-design or missing-link lists.",
	"UC08": "A reason alone blocks the start. Observations alone complete the exercise. A reason with observations reports interruption.",
	"UC09": "On entry to evaluating, run the trace workflow once with the bound selection, endpoints and candidates. Retain its exact reply before entering answered. A corrected submission starts separately and leaves the prior reply available.",
	"UC10": "Enter passed, failed or inconclusive only after retaining a reply with the corresponding verdict.",
	"UC11": "Return a complete selection only when neither updates nor runs are incomplete. Either incomplete flag selects the partial result.",
	"UC12": "Retain the report before selecting completeReported or partialReported according to its incomplete flag.",
	"UC13": "Select completeReply for a complete reply and incompleteReply otherwise.",
	"UC14": "After execution, block if evidence is absent. Evidence alone returns evidence. Evidence with presentations delivers the review.",
	"UC15": "Retain the recipient, decision and effect outcomes. A passed decision completes the attempt. Every other decision blocks it.",
}
