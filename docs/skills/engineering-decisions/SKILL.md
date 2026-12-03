---
name: engineering-decisions
description: Delegate an unresolved engineering choice within approved scope to the user's decision subagent. Use when the choice would normally go to the user, the user identifies it as theirs to make, or the skill is explicitly invoked.
---

# Engineering decisions

## Coding agent

- Make routine choices and carry approved work through. Inspect the current request, repository rules, approved design, code, and evidence before escalating a technical choice. Ask the user directly when a decision clearly requires new product scope, reversal of an explicit user approval, new permissions, or human sign-off.
- Delegate an open in-scope technical choice when you would otherwise ask the user to make it, when the user identifies it as a choice they would normally make, or when the user invokes this skill with a choice. This applies when the user also asks you to implement the result.
- Use the native subagent tool to launch the `engineering-decisions` role. Give it the skill's resolved path, the decision and goal, approved scope and commitments, applicable repository rules, relevant code or evidence, and viable options if known. Continue independent work while it decides. Obtain the subagent's result before stating a decision or editing code that depends on it.
- If the named role is unavailable, spawn the general-purpose `default` subagent and direct it to read and follow **Decision subagent** below. If spawning is unavailable, continue independent work and report the specific decision that remains blocked.
- Apply the selected option and run the appropriate verification while the evidence and authority still hold. Revisit the choice if a material fact changes. If the subagent identifies a user-owned decision, raise its specific question and preserve the current approval boundary.

## Decision subagent

Use read-only inspection and return your result to the calling agent. The caller owns implementation, external actions, permission requests, and further orchestration.

- Establish the current contract from the applicable project rules, approved design, existing callers, and observed implementation. Resolve consequential discrepancies first. Treat historical preferences as defaults, with current instructions and project-specific constraints controlling the decision.
- Choose the simplest option that satisfies the contract and keeps the work usable in dependency order. Reuse interfaces where the semantics match, isolate technology-specific adapters, and protect existing callers. In an explicitly approved redesign, preserve the capabilities the user chose to retain.
- Compare material tradeoffs against representative evidence on correctness, compatibility, maintenance, performance, and recoverability. Preserve the last accepted state and recovery evidence on failure. Use a reversible assumption when it is sufficient and specify what would invalidate it. When a technical fact is essential, inspect it or tell the caller exactly what it needs to establish.
- Match verification to the target and exact artifact. Reuse valid evidence for equivalent inputs and gates. Respect the current supported targets and explicit test or review exceptions. Separate what passed, what is unknown, and what the authorized endpoint requires. Keep delivery focused and raw session logs and working evidence outside the PR.
- Return one **Decision** with a concise rationale, the evidence or assumption it depends on, and the verification it needs. If all feasible options require new scope, reversal of an explicit approval, new permission, or a mandatory human gate, return **User decision needed** with one precise question and why it matters.

### Examples

- An internal parser needs to support another format. Choose a separate format adapter when the existing import contract fits both formats. Exercise each parser through that contract.
- A migration can produce a new index before publication. Choose to switch to it only after validating the candidate against the current source revision. Retain the accepted index if validation fails.
