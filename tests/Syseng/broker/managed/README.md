# Managed first-use development deployment

The private installer verifies an Ed25519-signed project assignment, the exact registered Git commit and canonical entry bytes, and two role enrollments. It creates independent controller, broker journal and Project Records files exclusively. Provisioning supplies an initial authorization counterpart and policy. Only the admitted Design Control interview can create the Design, owner-selected schedule and version.

## Run on a fresh store

Use Go 1.27.4 on Darwin arm64 with the codebaseGraph repository containing commit `9321292cea1465f13df0dedb8ce00f8c04e05b57`. The installed Git path is `/opt/homebrew/bin/git`. Run these commands at the Syseng checkout root.

```sh
python3 -B tests/Syseng/broker/managed/verify_provision.py --git-dir /absolute/path/to/codebaseGraph/.git --race
TMPDIR=/private/tmp go run ./tests/Syseng/broker/managed --race --count 3
```

The first runner starts separate role processes with process-held keys and kernel-checked local sockets. It uses temporary directories with private permissions and removes them on teardown. The development launcher supplies controlled OS role and isolation projections. The joint restore and post-spend interruption controls run the production LaunchSigner implementation in those processes. Other controls exercise the broker with narrowly scoped test signers. No developer credentials are installed. No codebaseGraph checkout is changed.

The second runner isolates the four generated provider callbacks, including the negative cases for lost replies and stale state. Both test runners use Go overlays to exercise private code. The ordinary native route remains off for initialization.

## Run the disposable ACL, storage and renewal checks

Use cgo on Darwin arm64. The renewal tests read the pinned Git checkout described above.

```sh
go run ./tests/Syseng/broker/managed --suite access
go run ./tests/Syseng/broker/managed --suite storage
SYSENG_TEST_PROJECT_GIT=/absolute/path/to/codebaseGraph/.git go run ./tests/Syseng/broker/managed --suite renewal
```

## Observe the transaction

The installer uses a single on-disk SQLite connection with both auxiliary files attached, DELETE rollback journals and EXTRA synchronization. An interrupted installation cannot activate empty files. A second installation cannot replace an existing file. The controller consumes the signed proof and saves the journal's complete original effect key together. A later failure in the separate Records transaction cannot authorize another writer.

Readback requires a new signed admission, fresh exchange, current policy, the same protected reservation and a matching original settlement. Records checks the canonical Design, empty earlier approval and working sets, exact ordered schedule, base and version within one transaction. No initial draft is inferred from a missing Design. The controls close and reopen the stores before comparing the second read to the first.

## Check the first Needs draft and engineer handoff

Run `go run ./tests/Syseng/broker/managed --suite needs` on Darwin arm64 with Go 1.27.4 and OpenSysML 0.13.0 on PATH. Use the Git installation above. The runner creates a temporary Git project, independent signed launch roles and a private Records store. It uses the broker test process as the enrolled engineer, and a separate process for the expiry test. It removes the temporary sockets and stores on teardown.

The opening interview and draft have different request fingerprints. Renew both signed roles against the retained first-use receipt. The managed broker compares the session in the admitted attempt with the enrolled session and holds the installation lease through the policy-fenced reply. The launcher supplies a pre-admitted engineer process and a frozen inventory bound to the active signed transition, Git base and proposed overlay. Every record of both pinned exports must match, including unnamed relationships and removed elements. Only the initial Needs head with no previous draft or earlier inputs is eligible.

The expected successful attempt reports one edit and one status reply. Only the enrolled engineer can read the registered offer and approve or withhold it. Reopening and corrective feedback stay on the general review route. Disconnecting during validation preserves an established commit. Losing a reply after validation leaves the offer available in that live session. The harness also exercises simultaneous submissions, process expiry, changed policy and head, mismatched inventory and a prohibiting rule.

The broker-private development composition requires `SYSENG_ENABLE_NATIVE_DESIGN`, `SYSENG_ENABLE_GOVERNED_DRAFT` and `SYSENG_ENABLE_ENGINEER_REVIEW` together. The harness also enables the confined macOS worker. All remain off by default. Ordinary session JSON cannot supply deployment authority. Later drafts, recovery of pending reviews across restart and installed service qualification remain separate checks.

## Check the duplicate-name failure

The negative fixture declares two parts with the same name. OpenSysML 0.13.0 returns a resolved export and two name-conflict warnings. Registered validation treats those diagnostics as a failed check. The independent inventory identifies the two declarations, including the unnamed export record. That ID applies only to the pinned export.

The agent and the enrolled engineer should both see `name-resolution/name-conflict affects Pump__Motor, Pump___401`. The committed source remains available for correction. There is no approval offer. The review socket checks the same registered source, ledger, installation, signer and policy again on every read. Missing mappings or stale authority suppress the details. This case does not establish coverage for other rules or the architecture and correction exercises in VC-UC01-05.

## Qualification boundary

The local runner implements development qualification. It does not register a daemon, install signed Mach XPC services or confer product enrollment. Installation must provide trusted launch and key handoff, role-specific signed binaries, independent OS endpoint evidence, private directories protected through all ancestors, an isolated broker account, independent controller currentness, confined workers and a restore boundary outside caller control. An installed authority must retire its grant if independent state is lost. The development signers die on teardown. Recreating them does not recreate the original keys.

The candidate model is a static emission. A successful development run does not authorize installation or native rollout.

## Check private N1 enrollment on macOS

The `syseng_codebasegraph` tag includes the private engineer connection. The installer owns commissioning. The controller consumes a one-use permit before it issues a challenge and accepts one detached signature for the exact N1 policy. The receipt is an enrollment identifier. It cannot approve a Needs draft.

From the repository root with Go 1.27.4 on Apple Silicon, point `SYSENG_TEST_N1_DIR` at the private reviewed fixture directory containing `expected.json`, `proposal.json` and `N1.patch`. Run the following test command.

```sh
go test -race -count=1 -v -tags syseng_codebasegraph,syseng_enrollment_fixture \
  -overlay tests/Syseng/broker/managed/n1_overlay.json \
  -run '^Test(N1|PinN1Peer)' ./src/Syseng/broker/projectRecords ./src/Syseng/broker ./src/Syseng/engineerCli
```

The overlay makes a test-only commission with disposable keys. The socket pair exercises the actual transport and canonical candidate encoder with controlled peer and persistence observations. It checks cancellation, replay, invalid input, wrong signatures, premature replies, failed publication and readback after a missing receipt. A separate native test checks that an uninstalled process cannot obtain a session. None of these tests authorize live installation or demonstrate a human vote. Never build an installed binary with a test overlay.
