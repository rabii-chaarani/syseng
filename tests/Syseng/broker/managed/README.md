# Managed first-use candidate

This isolated Darwin arm64 candidate connects four generated Design Control callbacks to Gateway and Project Records. It does not provide a managed installer or an XPC authority. The ordinary host has no managed initializer configured. The only enabled composition here is a controlled test with disposable databases. No acceptance for a live Design, deployment, or subsequent draft follows.

## Run the controls

From the checkout root with Go 1.27.4 and canonical temporary storage, run

```sh
TMPDIR=/private/tmp python3 -B tests/Syseng/broker/managed/verify.py --race --count 3
```

The runner overlays the two fixture files onto the broker test package so they can exercise the private entry point. It never adds a project operation, grants a runtime identity, or opens a deployed store. The fixtures supply a controlled first-state counterpart and simulated deployment verifier. The generated owner, Gateway admission, live policy check, protected reservation SQL, Records transaction and current readback run as Go code. The tests inspect the stored rows independently, including the version, order, empty Design, original receipt and consumed reservation. The selected codebaseGraph commit is a test identifier only.

## Installation boundary

The unexported native route field must remain nil on the ordinary profile. A qualified deployment must independently provide the following inputs before integration.

- An implementation of the private Authority contract. Hold current authorization through the callback, independently verifying each enrolled process and both actual received messages, purpose, session, challenge consumption, exact request, independent first-use proof and canonical immutable base. Corroborate any worker against independent confinement evidence. Check protected currentness outside both restore domains. A revoked, uncertain or restored authority cannot enter the writer.
- A separately protected, provisioned SQLite journal with durable commits and one row per project. The controlled schema is in the fixture. Only an independently provisioned unused slot may be spent. The initializer never creates a journal or creates authority from a missing row.
- The same policy store used by the admitted interview. The approved counterpart must already exist in Project Records, independently bound to the same first-use proof, first-state version, policy and base. No fixture material is an installation input.

Design Control runs the generated default selector and submits one updateProject proposal. The current-policy transaction checks the counterpart and vacancy before spending the journal slot. The journal and project stores do not share a transaction. On a lost acknowledgement or a rollback after reservation, a later authenticated invocation resolves the retained original effect through a read. No writer runs on recovery. Missing corroboration remains unresolved. A historical commit with stale current state cannot make Needs writable.

Production qualification requires actual protected enrollment and fresh process identity, live grant and recovery witnesses, worker isolation, supervised interruption and restore controls on an authorized target. The current local candidate was generated in static output mode only. Do not install it as a native-verified snapshot.
