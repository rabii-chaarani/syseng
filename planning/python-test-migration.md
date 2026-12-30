# Python test migration

[SYS-13](https://linear.app/syseng/issue/SYS-13/migrate-python-tests-and-compiler-tooling-to-go) tracks branch `codex/python-tests-to-go` (agent 01a2b55c-ecbb-7bf0-b92b-1cef3385ce9a).
The [source inventory](python-test-migration-inventory.txt) comes from `git ls-tree -r --name-only 89e6c5c7 | rg '\.py$'`.
The first slice was adopted as 28702e00 directly on 89e6c5c7. The restored branch starts there.

## Scope and sequence

The baseline includes 72 model files, 27 Syseng test and support files, one tooling test and 19 Python files outside tests.
Keep the original gates until the corresponding Go checks pass against the same fixtures. Compare rejection diagnostics, exits, timing, ordering and evidence retention as well as success.
Keep the planning library as the compiler under test. The Go suite supplies the models, drives compilation, checks identities and output, and executes generated programs. This preserves the contract-only CLI and independent OpenSysML expression oracle.
Migrate the remaining model workflow, lifecycle, validation and traceability drivers, then native integration harnesses and CI result parsers. Keep unrelated planning, setup and source tooling.
Check embedded Python in Go fixtures, the UC05 protection probe, the UC08 provider checker and all callers before final removal. Preserve historical evidence references.

## Case map

Use Go 1.27.4 and OpenSysML 0.13.0. Run `go test -count=1 ./tests/model/uc01open ./tests/model/verificationcontrols` from the root. Results below are from Darwin arm64.

| Original under tests/model | Go check | Evidence |
| --- | --- | --- |
| check_uc01_workflow.py (stage sequence) | TestUC01UseCaseStageOpenSysML | Default, chosen and misordered sequences, multipleSlicesPerPart and wrongOrder. TestUC01Workflow now covers the full replay. |
| test_stage9_links.py | TestStage9Links | Both runners rejected the same 11 stale links from VC-UC01-02 through E2E and passed all 63 after the anchor corrections. Run the old test via unittest discovery. |
| check_item_typing.py | TestItemTyping | Typed declarations, bare and generic items, unknown type and incompatible binding gave exits 0, 1, 2 and 2 with the original diagnostic checks. |
| check_desktop_qualification.py | TestDesktopQualification | Complete evidence passes, observed failure fails, incomplete, unconfirmed, empty and omitted evidence remain pending. |
| check_verification_verdicts.py | TestVerificationVerdicts and TestRunnerRejections | [Named arguments and expected verdicts](../tests/model/verificationcontrols/testdata/controls.json) preserve the independent Python expectations for all 11 cases. The 52 processes returned 11 pass, 30 fail and 11 inconclusive. All eight malformed controls plus duplicate verdict and missing exit were rejected. |

To compare solver calls, use separate absolute SYSENG_VERIFICATION_EVIDENCE_DIR directories for the old and new runs in the same checkout. For the 52 verdict calls and one desktop invocation, the command, executable, fixture SHA-256, stderr, diagnostics, errors, process and report exits, subjects, statuses and verdicts matched as multisets.

## Earlier baseline observations

The original temporary clone and raw evidence directory were lost. The following are prior observations and require a fresh run for final acceptance.

- Stage 9 after the UC01 addition completed 62 modeled cases and 294 scenarios with expected negative controls. Elevated traceability passed 503/503 implementation bindings, 56/56 requirements and 63/63 verification cases.
- The default MCI path lacked extension 0.62.0. With 0.65.0 and server 0.51.0, 360 files scored below 50 and 152,044 checks had zero violations or unevaluated results. The import audit was interrupted. The separate import fixture expected a name conflict and got two unused imports.
- Model unittest discovery ran 91 tests with the 11 stale anchors above. All 10 compiler tests ran with GO set. Run Syseng unittest discovery in modelvalue, nativeGo and nativeSetup/pilot separately because discovery from their parent found zero tests.
- The elevated Go suite exited 1 with worker configuration and canonical temporary path findings. ProjectRecords passed outside the sandbox. Native enrollment needs cgo, signed roles and controlled fixtures. Mach checks need a GUI session. Linux amd64, Windows worker probes and live platform qualification remain unverified.

## Milestone One event gates

The six embedded Python checks now use `tests/ci/requirepasses`. The results, m5, review, worker, enroll and artifacts gates require 19, 21, 12, 13, 7 and 15 passing events respectively. For each gate, the old and new programs agreed on stdout, stderr and status for the full stream, empty stream and each individual pass replaced by a skip. The results gate also rejected a correct test name from the wrong package. These 100 synthetic comparisons exercise the event checker only. The original branch and platform restrictions still apply to the native jobs.

## Tooling

`tests/tooling/test_ast_metrics_stop.py` maps to the four TestAstMetricsStop tests in `tests/tooling/ast_metrics_stop_test.go`. Both runs passed clean lint, one diagnostic, empty error output and current-turn implementation-only filtering. The hook itself remains the subject under test. Run `go test -count=1 ./tests/tooling`.

## Managed broker overlays

Run the [managed harness](../tests/Syseng/broker/managed/README.md) on Darwin arm64 with cgo from the checkout root. Each Go suite uses the original Go test bodies. The Python and Go runs had identical multisets of test and subtest names and outcomes, with no skips. Counts include parent events.

| Former driver | Suite | Passing events |
| --- | --- | ---: |
| verify.py | owner --race --count 3 | 105 |
| verify_access.py | access | 4 |
| verify_storage.py | storage | 13 |
| verify_renewal.py | renewal | 8 |
| verify_needs.py | needs | 23 |

Both owner executables returned 2 for count zero and a Linux target. Both owner runs with CGO_ENABLED=0 and no race flag passed the same 35 events. Race runs require cgo. Use a built binary to observe usage exits since go run maps nonzero exits to 1.
The original renewal test failed compilation because the lease swap now takes optional N1 metadata. Commit d40b895 passes nil for this fixture's legacy activation table. Both renewal runs used the pinned codebaseGraph Git directory after the fix. These are disposable development controls only.

## Receipt, lifecycle and provider checks

The Go verificationcontrols package also replaces three focused checks. The original and Go runs matched 20 solver invocations and all 234 top-level pins. The TSV rows pair an expected value with the original arguments. Each @ expands to the fixture namespace.

| Former checker | Go test | Assertions |
| --- | --- | --- |
| check_uc02_stage7_save_receipts.py | TestUC02Receipts | 124 ordered controls across 10 receipt and authority procedures |
| check_uc02_trusted_lifecycle.py | TestUC02Receipts/CheckSettlement and TestUC02TrustedLifecycle | 22 settlement results plus 72 state observations, transition multiplicities and ignored events in declared and reverse schedules |
| check_uc05_source_evidence.py | TestUC05SourceEvidence | 16 Boolean checks for exchange, selection, read failures and module identity |

## Compiler contracts and generated programs

Run `go test -count=1 ./tests/model/gocompiler` with OpenSysML 0.13.0 and Go 1.27.4 on PATH. CI includes the suite in `go test -count=1 ./...`. All ten legacy cases and all ten Go cases passed on Darwin arm64 without skips. The production Python planning library remains the subject. The Go tests call its APIs to observe data unavailable through the contracts-only CLI.

| Former test file | Go cases and observations |
| --- | --- |
| test_go_compiler_contractbase.py | TestSharedRootContractClosureBreaksComponentImportCycle checks the dependency graph, shared aliases and marker methods. |
| test_go_compiler_wire_payloads.py | TestVariantBelowConcreteRequestKeepsInheritedFields and TestConcreteRequestAndReplySubtypesAreGenerated check inherited fields, owners, users, factories and emitted types. |
| test_go_compiler_model.py | TestLocalSlotMultiplicity checks all three ranges. TestContractsOnlyCLI checks direction and output scope. TestExportDeadline checks 300 and 120 seconds. TestInheritedOccurrences checks both placements. TestExpressionIdentity checks guard, assignment and trace IDs. TestSelectedOwnerBytesWithoutWrites checks exact bytes and filesystem events. TestMovedComponentExecutable builds and runs the relocated program without a ledger, verifying 41 → 42 and idle → active. |

In a disposable copy, renaming generated subtype markers and reducing the inherited timeout to 120 seconds failed the same four cases in both suites (exit 1).

## Darwin identity checks

Run `go test -count=1 ./tests/Syseng/nativeSetup` on Apple Silicon as an ordinary login. TestInstalledEntryIdentity replaces verify_controller.py and verify_identity.py. The eight caller-controlled launches returned exit 1 with empty stdout and exact role-specific diagnostics. Both original and migrated checks accepted the fixed jobs and rejected both plists when RunAtLoad was changed to true in a separate checkout.

The [role readiness test](../tests/Syseng/nativeSetup/ENROLLMENT.md#verify-launch-identity-before-enrollment) replaces verify_roles.py and build_roles.py. The Python and Go runs both passed the signed identity, denied launch and no-overwrite controls in the approved foreground session. No jobs were installed.

## Edit targets and agreement controls

- check_uc13_workflow.py maps to TestUC13Workflow. [Seven intents](../tests/model/verificationcontrols/testdata/UC13.json) retain the independent location, relevance, gap and action order expectations. check_uc13_lifecycle.py maps to TestUC13Lifecycle, with two orders of five simultaneous instances. All 11 OpenSysML invocation and fixture identities matched. The solver must run from the repository root for the scoped UC13 imports.
- check_uc01_scenario_agreement.py maps to TestUC01Agreements with 30 vote and agreement traces. check_uc01_scenario_agreement_lifecycle.py maps to TestUC01AgreementLifecycle with 34 transitions, 55 retained evidence pins and exact selection, admission and launch counts of 16, 6 and 5.
- check_uc01_scenario_interfaces.py and check_uc01_scenario_producer.py map to TestUC01ScenarioInterfaces. The interfaces and producer name lists preserve 104 and 109 ordered controls. The formal analysis must pass complete evidence and reject all seven missing observations. The no-intent branch must refuse before dispatch. All five UC01 solver runs matched after normalizing the temporary provider directory.

The fixtures contain the original SysML stimuli and predeclared expectations. The current provider definitions are loaded on every lifecycle run and receive six controlled bindings. Set SYSML to select the executable and SYSENG_VERIFICATION_EVIDENCE_DIR for raw reports.

## Native layout and offline qualification

TestNativeLayout replaces verify_layout.py. Both sequences passed with disposable private directories, including capacity and lease refusals, no-overwrite and reopen, link, mode, inode and content checks, scan failures and scoped retirement. The Go run compares the full tree after each refused operation.

The [built enrollmentcheck command](../tests/Syseng/nativeSetup/ENROLLMENT.md#evaluate-a-managed-run) replaces verify_enrollment.py. On 38 synthetic inputs Python and Go agreed on exit, stdout and stderr (one verified, one absence and 36 invalid). OS-specific missing-file wording differs. This comparison does not qualify an installation.

## Replay commands for historical verification procedures

The approved model and generated acceptance catalog quote the original driver names. Run `go test -count=1 ./tests/model/verificationcontrols -run SELECTOR` for the main package. For UC12, UC14 and UC15 use the indicated package instead. For historical evidence, use the corresponding pinned checkout and verifier.

| Original workflow and lifecycle drivers | Selector | Model observations |
| --- | --- | --- |
| check_uc10_workflow.py and check_uc10_lifecycle.py | TestUC10 | 14 linked executions and nine retained replies read twice, then nine simultaneous attempts for each schedule. All 17 calls matched. |
| check_uc14_workflow.py and check_uc14_lifecycle.py | ./tests/model/uc14open -run TestUC14 | Seven examination routes with 43 pins and seven lifecycle traces. All eight calls matched, including inaccessible and ambiguous requests and the v1 through v4 correction sequence. |
| check_uc03_workflow.py and check_uc03_lifecycle.py | TestUC03 | Setup and comparison each exercise 12 workflows, 13 retained invocations and two extra submissions. |
| check_uc04_workflow.py and check_uc04_lifecycle.py | TestUC04 | Five scaffold workflows and six lifecycle traces. Both runs use identical fixtures with two equivalent CLI options in different order for lifecycle. |
| check_uc05_workflow.py and check_uc05_lifecycle.py | TestUC05 | Thirteen generation requests and eleven lifecycle instances, 22 transitions, four extra dispatches and exact artifact order. |
| check_uc09_workflow.py and check_uc09_lifecycle.py | TestUC09 | Ten requests, then eight instances in each of two orders with identity and retention checks. |
| check_uc12_workflow.py and check_uc12_lifecycle.py | ./tests/model/uc12open -run TestUC12 | Eleven impact workflows and six lifecycle instances with ordered dependency paths and retained replies. |
| check_uc15_workflow.py and check_uc15_lifecycle.py | ./tests/model/uc15open -run TestUC15 | Twenty-three gateway attempts, seventeen lifecycles including repeated effects, and exact pass, denial and staleness routes. |
| check_uc01_workflow.py | TestUC01Workflow | 94 named action traces, seven explicit action sequences, standalone and prohibited-path controls, two VC05 and seven R11 verdicts computed from live pins, 16 lifecycle traces and three ignored submissions. |
| check_uc02_workflow.py and check_uc02_lifecycle.py | TestUC02 | 43 calls and 27 lifecycle dispatches, including retries, changed rules, blocked orders and new requests. TestPlanningInterfaceProjection separately checks the four-dispatch interface trace. |
| check_uc06_workflow.py and check_uc06_lifecycle.py | TestUC06 | Nine workflow calls, eight retained replies and two extra dispatches. |
| check_uc07_workflow.py and check_uc07_lifecycle.py | TestUC07 | Eight reviews plus forward and reverse entry order and retained reply checks. |
| check_uc08_workflow.py and check_uc08_lifecycle.py | TestUC08 | Ten workflow traces, eight simultaneous lifecycle instances and the invalid observation guard. The fault must return exit 2 with the receiver still evaluating. |
| check_uc11_workflow.py and check_uc11_lifecycle.py | TestUC11 | Eight test selection requests with an unsupported update control, and eleven lifecycle instances in each order. |

## Independent early simulator entry

Run `go test -count=1 -v ./tests/Syseng/broker -run '^TestEarlyProfileReadiness$' > profile.log` on Darwin arm64. Then run `go run ./tests/Syseng/broker/earlyentry profile.log NEW_DIRECTORY` from the checkout root. This replaces verify_early_entry.py. The old and new commands matched all report fields other than the process IDs, including the trace, graph and closure hashes and the selected, decoy and prior results (3, 8, 2). Both rejected missing, duplicate and changed admissions. These are independent simulator observations, separate from a broker launch.

## TDD plan projection

`go test -count=1 ./tests/model/planprojection` replaces test_generate_tdd_plan.py. Both runs passed all four cases. TestSplitEndpoints checks the same plan before and after default, split and default calls. TestKeepSingleAndAmbiguous preserves broad tasks. TestConflictingContracts keeps unaffected endpoint splits. TestExistingEndpoint requires the duplicate ID diagnostic and the compatibility API's ValueError. Go asserts the project command output and every compatibility result against the same fixtures.

## Stage 7 interface audit

Run the [current interface checks](../README.md#stage-7-interfaces) serially. The original check_interface_contracts.py passed with test_interface_audit.py (seven cases). The Go audit passed with the same 24 modeled connections, catalog checks, missing and duplicate links, crossed hosts, invalid routes, direction and type mutations. It also rejects provider and gateway type changes and missing or malformed graph element types. TestInterfaceBoundaries checks 15 Boolean pins. TestPlanningInterfaceProjection checks four dispatches and 41 observations. The two original ExportFailures cases still exercise the Python exporter used by whole-model validation.

## UC02 and UC08 provider callbacks

Run `go test -count=1 ./tests/model/internal/provider`. The Go traceability command calls provider.Verify separately for each eligible owner with the matched rows. Compare against the reviewed bindings before crediting any operation.

- TestSaveWitness replaces test_uc02_provider_binding.py. The count profile must cover exactly the providerCalls increment once. Missing, doubled, end-exclusive, overlapping, changed callback and unrelated test evidence fail.
- TestScenarioWitness and TestDispatchRows replace test_uc08_provider_bindings.py. Require one pass, one ordered five-site observation and one dispatch per site. Reject partial, reversed, absent, duplicate, foreign and invalid events and missing or doubled bindings.
- TestOwnerCallbacks runs both actual broker tests uncached. The original and Go checkers returned the same save site and five scenario sites. Both rejected empty and doubled bindings with matching diagnostics. The six original unit cases and 15 current-binding and gate cases passed. Both event parsers reject mis-cased event keys.

## Compiler binding and expression evidence

- test_go_action_bindings.py maps to TestUC02StateEntry, TestPinnedExecutionSites and TestMachineEntryOrder in `./tests/model/internal/provider`. Both runs checked the planning call and action body, 26 unique dispatch sites, four early simulation bindings and root-before-initial entry order.
- tests/Syseng/modelvalue/test_compiler.py maps to TestGeneratedExpressionMatchesNativeCalculation in `./tests/Syseng/modelvalue`. The unchanged recursive model evaluated to `notenote` natively. Both tests compiled and executed the generated Go expression against that oracle with an empty PATH and cgo disabled. compiler_observation.py serializes the production planning library's expression ID and Go source. Go checks the result and rejects malformed, absent and multiple native values.

## Generated binding verifier

`go test -count=1 ./tests/model/gocompiler` also runs all eight test_go_binding_verifier.py cases. Both suites passed on Go 1.27.4. The seven binding rows and three unformatted source templates match the Python fixtures exactly. TestRegeneratedSites confirms the six provider sites. TestPublicationRows rejects empty, stale, duplicate and wrong-target rows. TestForgedSource, TestLinkedSource, TestRuntimeAsPublisherOutput and TestRuntimeControlFlow reject changed compiler bytes, symlinks, ownership changes and a changed runtime guard. TestPR1SourceTree rejects added source and TestRuntimeDispatch exercises the Go parser on a changed provider lookup.

## Runtime provenance

`go test -count=1 ./tests/model/runtimeinputs` replaces test_runtime_module_inputs.py. Five original cases and five Go cases with four byte-mutation subtests passed. They check published and UC05 alias maps by content, changed module and runtime bytes, the legacy fallback, the UC08 model/input swap and exact PR1 disposition identity. Rejections require ValueError and the fingerprint diagnostic. TestRuntimeReviewExclusiveToCurrent checks the current pair separately. TestPR1Identity now runs in the traceability package.

## Modeled Stage 9 replay

The [current command](../docs/stage-9-verification.md#revision-b-baseline-evidence) replaces check_modeled_verification.py. On the same 360 sources and OpenSysML 0.13.0 binary both runs returned 0. The two reports were byte-identical at 1,685,477 bytes, SHA-256 `66ac6bf2032a50f42eec312da7bc680a42fb32322af5e6e03a78d44751d39a8d`. They cover 62 bindings, 294 scenarios, ordered trace controls and all 63 canonical IDs. VC-UC03-03 still requires native observation. The intermediate replay stopped during UC01 was superseded by the complete reviewed run.

Run `go test -count=1 ./tests/model/stage9` for malformed references, registry data, pins, trace lines and invocation identity. The Stage 7 and Stage 9 migrations retire the final imports of check_uc01_workflow.py, check_uc02_workflow.py and check_uc02_lifecycle.py. Their direct Go replay cases are listed above. The historical SysML procedure names and generated planning catalog remain unchanged.

## Projection and traceability checks

The staged 300f187 provider integration passed the whole traceability audit. All 56 requirements linked to needs, design and verification. All 63 verification cases linked to requirements. Current evidence covered 503 of 503 actions, including 38 reviewed owner operations and 14 enriched impact groups. Document queries covered ten UC01 requirements and 56 positive satisfactions.

Run `go run ./tests/model/projection GENERATED_DIRECTORY` against the contract generator output. This replaces check_uc01_final_contracts.py. Both commands accepted the fresh model and rejected eight changed declarations and one changed provenance marker with identical diagnostics. The current binding audit passes the rendered catalog to the same Go checker for the UC12 projections and ImpactPath declaration. TestLivePins and TestUC12Projection check the protected files, prior declarations, base scope and graph generation. TestGeneratedPins also changes the installed files directly.

## UC05 materialization

The repositoryAdapter Go test binary replaces uc05_materialization_protection_probe.py and the two inline Python Git barriers. On Darwin arm64, set TMPDIR=/private/tmp and SYSENG_ENABLE_MACOS_WORKER=1 with permission for the nested sandbox. Run `go test -count=1 -v ./tests/Syseng/broker/repositoryAdapter -run '^TestUC05(MaterializeModelInput(RejectsRootReplacementDuringBlobRead|ProductionAcceptance|CancellationCleansPartialRoot)|MaterializedInputCloseWaitsForProviderAndDescendant)$'`. The three parity tests passed without skips, both provider JSON reports matched, and the descendant test passed both cleanup outcomes. The 75-second supervisor covers setup and the 60-second child, including process-group cleanup.

## Operation and callback coverage

Run `go test -count=1 ./tests/model/internal/owner ./tests/model/internal/provider`. The full traceability audit runs the real owner jobs and verifies reviewed source digests before granting coverage. The Python and Go paths passed on Darwin arm64, including 38 handwritten operations, 20 UC01 provider sites and 14 UC12 occurrence groups.

- owner_evidence.py and test_owner_evidence.py map to exact pass, coverage block, overlay, source, condition/return, explicit CLI, callback family, identity and input mutation tests. The shared coverage parser retains half-open block bounds and rejects missing or ambiguous counts. TestInstalledProviderInventory and TestGeneratedPins check the inventory and altered registrations.
- check_owner_actions.py maps to the 13 test selectors and 38 operation statements in the pinned owner catalog. TestReviewedOperations checks the terminal publication and both scenario retirement causes, invalidation and delivery. TestQualifiedOwnerCredit rejects changed selectors and excludes the legacy impact caller.
- check_uc12_execution.py and test_uc12_execution.py map to TestReviewedSelection, TestImpactSignature and the real trace and ten mode-specific runs. The four successful routes check exact dispatch and publication counts, including both partial cases. The current gate still checks exact receipt closure.

## Pilot asset controls

`go test -count=1 ./tests/Syseng/nativeSetup/pilot/verifytests` replaces test_private_assets.py. The eight original cases and 25 Go checks passed on Darwin arm64, including the unrendered script refusing UID 501 with exit 77 before installation. The tests cover exact job permissions, pinned regular files, manifest, duration and build isolation, retirement checks, source pins, shell syntax and bounded transfer controls. Unix-specific assertions need a shell. The transfer requires UID 501, /private/tmp and Perl. Linux and Windows test binaries were cross-compiled only. The source asset builder remains the subject under test. No system job was installed.

## Whole-model traceability

Use the [compiled audit command](../docs/pr1-action-binding-audit.md#run-the-audit) and `go test -count=1 ./tests/model/traceability`. The diagnostic and default audit share the current gate. The historical PR #1 exception still requires both exact hashes. The compiler observer only exposes the production planning API results. Go checks the model revision, inventory, published files, rebuilt projections, runtime pair, callback eligibility, actual execution and receipt identity.

| Former source | Go coverage |
| --- | --- |
| check_traceability.py and test_pr1_baseline_traceability.py | TestPR1Scope builds 389 actions and 320 binding rows. The default gate stays open. The scoped case passes only with approved evidence. Missing, stale, retargeted and changed revision cases fail. |
| test_traceability_input_binding.py | TestCompilerRejectsDifferentSnapshotFirst checks the verifier before export or runtime checks. TestChangedDisposition rejects modified bytes. TestSameSnapshot changes the original source after export. |
| check_current_bindings.py and test_current_bindings.py | TestExactSites covers unexecuted, witnessed, retargeted, moved and duplicate callbacks. TestGeneratedPins and TestParserChangesInputDigest check evidence bytes. TestRuntimeReviewExclusiveToCurrent checks runtime and module mutations. |
| test_current_gate.py | TestNoFallback checks exact selection and forbids retries. TestChangedGuard, TestGeneratedPins, TestOwnerCredit, TestReceiptClosure and TestInstalledProviderInventory retain model, generated-file, credit and receipt controls. |

The integrated Go audit and the original gate produced byte-identical stdout on the 360-file model. For the separate JSON diagnostic, all fields matched except the other_head profile digest. Repeating the same underlying Go test 18 times reproduced both hashes with 18 passes. The five differing coverage blocks are in impact_evidence_owner.go lines 34–45 where shutdown observes cancellation or a closed dispatch channel. The original profile digest was d681f4b85efe9b3aba50099ed532b1f6978a5b041c889f3e93c6fbc781a55433 and the second was 9515452ccd7494c3196f48a7dfa1076d9cc55becdc8ee2cb900f80eb0b25d0f8. Every witness and approval check remains active. Each run reports its own digest.

## UC08 private provider pipes

After building with scripts/build-uc08-provider.sh and verifying the pinned checksum, set SYSENG_UC08_TEST_PROVIDER to the absolute binary path and run `go test -count=1 -tags uc08_native_qualification ./tests/opensysml/uc08provider`. Set SYSENG_UC08_NATIVE_EVIDENCE_DIR to an absolute directory to retain each command, output stream, diagnostic and status. The milestone workflow runs this test after checksum verification.

The Darwin arm64 provider built from df402e904b2d227aef4718b908adcf3630241706 matched SHA-256 fc483f819eeb7f3dff4a498fa8f629f36319b4232d7c388cbcfcb08f447f657b. TestNativeProvider and src/opensysml/check-uc08-provider.py produced identical bytes across all 64 evidence files in the paired run. Cases 01–04 cover definition, usage, sibling and repeated values. Cases 05–09 cover refusal, pre-cancellation, digest drift and foreign cancellation. Cases 10–12 cover cooperative interruption, division by zero and forced termination. Cases 13–16 cover successful and failed state transitions, a closed output pipe and repeated entry with exact UTF-8 span.

## Managed provisioning and Mach transport

Use the [provisioning](../tests/Syseng/broker/managed/README.md) and [Mach](../tests/Syseng/broker/managed/MACH.md) commands on Darwin arm64. The original verify_provision.py and the Go command passed the race-enabled Provision and Deployment tests with temporary stores and a process-local umask of 077. The CLI returns 0 for help and 2 for usage errors when invoked as a built binary.

The original verify_mach.py and the new Go command each passed the duplicate, dual-role, wrong-instance, wrong-code and wrong-secret cases. Both confirmed five job teardowns, two independent store checks with no reservation, spend or Design, two closed gateway denials, one duplicate refusal, one replay/loss refusal and all three negative terminal refusals. Each run used its own temporary ad hoc signatures, service names and process IDs. This is development transport evidence only.

## Examination signing opt-in

`go test -count=1 ./tests/Syseng/nativeGo/provision` replaces test_design_provision.py. It exercises the prepare-codex-examination.py provision function in a temporary destination with the same simulated build and signing commands. Both cases check the command count, the opt-in identity, verification after signing and the recorded image digest.

## Pilot rehearsal command

The historical renderer note in the reviewed qualify.sh template refers to verify.py. To inspect the same template now, run `go run ./tests/Syseng/nativeSetup/pilot/verifycmd`. To prepare a rehearsal without installing it, pass `--build` with a new private stage below /private/tmp as the desktop user. For exact CLI statuses build the command first and invoke the executable directly. No root launch is part of the test.

With both builders on 1b677ae5, all five role binaries and job.plist were byte-identical. The rendered scripts matched after normalizing the two temporary stage paths. Each rejected UID 501 with status 77 before any system effect. The Go unit cases cover argument errors, missing and duplicate template pins, teardown, malformed paths and permission guards. The asset tests for private_assets.py stay in verifytests and the rehearsal checks now live in verifycmd.

## Current owner input transition

Independent proposal review and the engineering decision conditionally cleared proposal 2, SHA-256 `cff99dd70fa29bcb753c5741edd412f75f5a63b90010b783e6ac383fb8f2fcb2`, at 7b4f9668. The reviewed owner hash identifies relative paths and raw file bytes. An archive substituted under an old logical path would misidentify the active test. The original route and owner pins remain authoritative until all of these checks pass.

- Compare the route and its three importers on disposable fixtures. Freeze the binary identity. Require one pass per disabled, discovery, denied, allowed and draft case with no skips. Check nonempty attempt identity, exactly one corresponding observation, missing and conflicting IDs, refusal semantics and the discovery diagnostic.
- Pin the actual Go route and shared test sources. Independently recompute the raw catalog hash and the sorted, deduplicated owner input hash. Reject a separate mutation of each new file before the 13 owner selectors. The three provider callback families run earlier.
- Recheck the final pins independently and run traceability from a clean checkout. Require all 503 bindings, 38 owner operations and 14 enriched impact groups. The source set and hash update do not authorize a model change or native activation.

## Validation candidate and retained gates

The mandatory Python validation gate stays active during comparison. Run the Go candidate from the repository root with Node, the JamieD 0.62.0 extension and server 0.45.0, Go 1.27.4 and OpenSysML 0.13.0. Build a binary for status-sensitive use.

```sh
go test -count=1 ./tests/model/validation
go test -tags syseng_mci -count=1 ./tests/model/validation
validation_dir=$(mktemp -d)
go build -o "$validation_dir/validate" ./tests/model/validation
"$validation_dir/validate"
"$validation_dir/validate" --complexity-only
"$validation_dir/validate" --complexity-only --cyclomatic
```

The Python and Go default reports matched byte for byte, SHA-256 0f36c8bdf0bb052eb5d31169112bcb99696d0c23e84fd46002e91e1bf4c0e4c3. Each checked 360 files, 152,044 self-model checks and 1,947 imports with no violations, unevaluated checks, duplicate or unused imports. The optional cyclomatic command returned 2 in both implementations for unsupported SuccessionAsUsage in SysengUC01ScenarioAgreementOwner::ProcessProtectedScenarioReview. The fixture suite covers threshold and expansion, four unsupported control-flow shapes, stale exports, nonzero, missing, malformed and empty output, timeout and missing Node. The explicit syseng_mci suite checks both MCI entry points at 49 and 50 and the high cyclomatic fixture.

Run `python3 tests/model/check_model_imports.py` separately. Its original name-conflict expectation is still failing. Both validators return two unused-import diagnostics on this input. All 16 import fixtures produced identical exit codes, stdout and stderr when run independently, including the five after the original runner's first failure. The separate Go import diagnostic suite remains pending at that same assertion. Keep all original validation tests and gates until this discrepancy is resolved.

## Native Design Control drivers

Run on Darwin arm64 with Go 1.27.4, the reviewed Git and OpenSysML executables on PATH and permission to use private Unix sockets. Set `SYSENG_NATIVE_GO_BINARY` to an absolute, reviewed Syseng executable for paired acceptance. Set `SYSENG_NATIVE_GO_EVIDENCE_DIR` to a fresh private directory for host logs, RPC responses and binary hashes. Without the binary override the harness identifies its own source build separately.

```sh
TMPDIR=/private/tmp go test -tags syseng_native_go_test -count=1 -json ./tests/Syseng/nativeGo -run '^TestNative(DesignRoute|DesignEffects|CompleteInterview|GoObservationPairingOracleControls|GoRefusalOracleControls)$'
```

The original and Go runs used the same binary SHA-256 `e6e4a66e9a6e6805c0f88125c2d42cdaa49b0a7d0185812224fa9f978ca0a5d6`. All 46 decoded RPC replies matched in order. TestNativeDesignRoute covered disabled, discovery, denied, allowed and draft with 22 replies. Each subtest passed once without skips, including an isolated build of the route and harness alone. TestNativeDesignEffects replaces verify_native_design_effects.py with ten replies and TestNativeCompleteInterview replaces verify_native_complete_interview.py with fourteen. The refusal and observation controls reject empty or false errors and absent, malformed, mismatched and duplicated attempts. The route's Python source remains in the historical pin until the independent transition conditions are met.

## Examination client comparison

`go test -count=1 ./tests/Syseng/nativeGo/examination` runs an offline app-server fixture and checks citations with the real Git executable on a synthetic commit. The Go candidate and verify_codex_examination.py matched stdout, exit status and session counts for ten paired cases. The two discovery formats passed. Missing tools or server, changed citations, RPC errors, null errors, invalid or missing receipts and loss of a tool on restart failed.

Keep the original qualification active. The network-denied local app-server run verified three citations and rediscovered the tools, then the nested macOS validation sandbox refused startup. The first Go integration run failed to parse the tool dictionary. Offline tests now cover that response, but the revised client has no live qualification. No receipt from a synthetic app-server establishes live validation.
