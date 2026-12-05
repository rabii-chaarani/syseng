# UC02 Stage 10 validation

## Candidate and scope

The approved Stage 9 draft has SHA-256 `1949986a9689108dbc16a8238c804381675ca7cbe08ff810ab9a485e9afa6b2a`.
The assembled model has SHA-256 `09f1a3044350a837a50383f5f679c9e85e800b5d6b24ca91bd15a53211d18c74`.
The generated Go manifest has SHA-256 `b75c09bf3f78b46d127afc231c661368b61c4e2f09333b1f3983b6b23dd160a9`.
The assembled checkout incorporates the independently reviewed typed refusal
change at `584c395d1eb67a42e047bd544f6946521fbbd294`.
[Typed refusal review](https://github.com/rabii-chaarani/syseng/pull/17)

With resolved model and rule inputs, the planner produces the same
prerequisite order for the same selections and preserves independent task
relationships. If the planner cannot determine the complete order or a
task outcome, it returns the blocking gap and request ID and closes without
generating or saving a plan. The closed ID refuses continuation and a fresh
request with corrected inputs can return a plan.

## Results

| Check | Exit | Observed result |
|---|---:|---|
| Whole-model validation | 0 | 236 files, maximum MCI 49, 95,885 self-checks with zero violations or unevaluated checks, and 1,125 imports with zero duplicate or unused imports. |
| Document queries | 0 | 11 UC01 coverage rows and 56 positive satisfaction rows. |
| Scoped executable verification | 0 | The expected verdict matched all 278 OpenSysML scenarios. All 59 executable Go cases passed. VC-UC03-03 retains its product procedure. |
| Integrated Go suite and vet | 0 | Both passed on Darwin arm64 with Go 1.27.4 and local Unix socket access. The SQLite broker tests checked unknown-ID refusal and cancellation on the composed route. |
| Traceability | 1 | All 56 requirements retain design and verification links, and all 60 cases trace to requirements. Four UC01 actions and six provider sites, including the concrete UC02 save callback, lack verified bindings. |
| Source lint | 1 | AST Metrics reported 540 findings on the assembled source and planning scope, compared with 543 on the receipt compatibility base. The generated scope inspection's cyclomatic complexity and logical lines both rose from 68 to 75. |

## Pending product evidence

A probe committed a completed planning record for its authenticated owner
in real SQLite. An authorized continuation for that known ID then returned
`planning continuation is unavailable` before reaching the Planning owner.
The broker route admits unknown continuations. The approved request model
also needs a trusted source for the resolved planning revision and rule
evidence and a handoff to each existing request's accepted lifecycle
state. Ledger task 191 records this blocker and the probe result. The real
save callback, receipt correlation, native delivery and reply-loss
qualification remain open.

The evidence supports the revised ordering and blocking-gap behavior for
draft integration. Product validation and merge still depend on the
remaining bindings and native evidence.
