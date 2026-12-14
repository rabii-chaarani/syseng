# Managed first-use development deployment

The private installer verifies an Ed25519-signed project assignment, the exact registered Git commit and canonical entry bytes, and two role enrollments. It creates independent controller, broker journal and Project Records files exclusively. Provisioning supplies an initial authorization counterpart and policy. Only the admitted Design Control interview can create the Design, owner-selected schedule and version.

## Run on a fresh store

Use Go 1.27.4 on Darwin arm64 with the codebaseGraph repository containing commit `9321292cea1465f13df0dedb8ce00f8c04e05b57`. The installed Git path is `/opt/homebrew/bin/git`. Run these commands at the Syseng checkout root.

```sh
python3 -B tests/Syseng/broker/managed/verify_provision.py --git-dir /absolute/path/to/codebaseGraph/.git --race
TMPDIR=/private/tmp python3 -B tests/Syseng/broker/managed/verify.py --race --count 3
```

The first runner starts separate role processes with process-held keys and kernel-checked local sockets. It uses temporary directories with private permissions and removes them on teardown. The development launcher supplies controlled OS role and isolation projections. The joint restore and post-spend interruption controls run the production LaunchSigner implementation in those processes. Other controls exercise the broker with narrowly scoped test signers. No developer credentials are installed. No codebaseGraph checkout is changed.

The second runner isolates the four generated provider callbacks, including the negative cases for lost replies and stale state. Both test runners use Go overlays to exercise private code. The ordinary native route remains off for initialization.

## Observe the transaction

The installer uses a single on-disk SQLite connection with both auxiliary files attached, DELETE rollback journals and EXTRA synchronization. An interrupted installation cannot activate empty files. A second installation cannot replace an existing file. The controller consumes the signed proof and saves the journal's complete original effect key together. A later failure in the separate Records transaction cannot authorize another writer.

Readback requires a new signed admission, fresh exchange, current policy, the same protected reservation and a matching original settlement. Records checks the canonical Design, empty earlier approval and working sets, exact ordered schedule, base and version within one transaction. No initial draft is inferred from a missing Design. The controls close and reopen the stores before comparing the second read to the first.

## Qualification boundary

The local runner implements development qualification. It does not register a daemon, install signed Mach XPC services or confer product enrollment. Installation must provide trusted launch and key handoff, role-specific signed binaries, independent OS endpoint evidence, private directories protected through all ancestors, an isolated broker account, independent controller currentness, confined workers and a restore boundary outside caller control. An installed authority must retire its grant if independent state is lost. The development signers die on teardown. Recreating them does not recreate the original keys.

The candidate model is a static emission. A successful development run does not authorize installation or native rollout.
