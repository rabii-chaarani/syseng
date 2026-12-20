# VC-UC03-03 controlled read-only verification

[VerifyGenerationIsReadOnly](../../../../../model/verification/UC03_verification.sysml#L165)
checks R-UC03-03. [Stage 9](../../../../../docs/stage-9-verification.md#L83)
requires native file observation. The [modeled-case runner](../../../../../tests/model/check_modeled_verification.py#L22)
classifies this case as documented. The component check uses the authored
[Darwin test](vc_uc03_03_test.go) and [controlled peer](owner_exchange_test.go).
An empty generated procedure field cannot attest to file events.

From the repository root on macOS arm64, run

```sh
go test -mod=readonly -count=1 -json -run '^TestVCUC0303' ./tests/Syseng/broker/artifactGeneration/UC03
```

Require four completed observations and eight passing mutation controls.
A package exit alone is insufficient on platforms where the build tag excludes
the tests. Preserve the JSON output, Git revision, Go version and input hashes
with the receipt. Reverify if a bound input changes.

The test reads the submitted model evidence from the bound file while the
owner runs in a repository containing a conflicting inventory. It observes
both directories and their files through completion. The typed structure or
blocker identifies the terminal state because the [owner](../../../../../src/Syseng/broker/artifactGeneration/owner.go)
checks that state before staging the reply. Neither outcome may produce
effects or file mutations. Any incomplete observation prevents a pass.
The controls establish detection of transient writes even when final bytes
match. This covers the component port with controlled peers. Native MCP
admission and model adapter qualification remain separate.

## SHA-256 inputs

| Input | Digest |
| --- | --- |
| Approved model | `21bae2722863822691008f25957d8078772561ddc0e279c2d92f73b604f6d22b` |
| UC03_verification.sysml | `9b8530d5cbf55f2d2521825b8b9abb66f12062cd02c4c8fb8e626b683f5084d0` |
| .opensysml-go.json | `09d31a010732abbfb055f1097ef0567c6ceb09632555edd4f7303720876a62b9` |
| vc_uc03_03_test.go | `cb2249cf0fa8ae7e75ffd72248610041465b9bb437ac71aae98735c1e58ecfcf` |
| owner_exchange_test.go | `a0bf119ef7cd11c5289890c7621a4d42c308f9939c839ba27ba4d3cdfb0edabf` |
