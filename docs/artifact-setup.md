# Read-only artifact setup

The broker can enroll an authenticated catalog profile for three operations on
one trusted, immutable model snapshot. The host supplies the project, snapshot
ID, snapshot root, pinned standalone OpenSysML executable, records connection,
tool availability and current policy. It constructs the handler with
`CatalogEndpoint.ArtifactDispatcher(adapter)`. The caller supplies the same
snapshot key and a canonical entry such as `model/system.sysml`.

The broker owner controls `SYSENG_ENABLE_ARTIFACT_SETUP`. It defaults off.
Setting it to `1` allows explicit enrollment in a verification process. The
installed host has no automatic registration. Retire the flag only after host
qualification and rollout approval. The ordinary source route is unchanged.

Each call needs a matching observed attempt and request fingerprint. The
gateway checks current policy separately for computation and publication.
Results are returned in memory. Creating directories or writing files requires
a separate authorized operation.

## Model inputs

- **Component structure (UC03)** accepts setup and comparison requests. Use a
  qualified part definition, or a unique short name. Define both `folders` and
  `modules` as string attributes with literal memberships. An explicit `()`
  establishes an empty list. Missing memberships block the structure. Effective
  part and port usages and qualified suppliers supply the other three lists.
- **Scaffold (UC04)** derives portable directory segments from named part
  usages and nested composite ownership. A valid empty model yields an empty
  layout. Unsafe or ambiguous names block the layout.
- **Interface contracts (UC05)** require explicitly abstract calculations.
  Use a dedicated model directory. Behavior-bearing inputs, including actions
  in sibling sources, disqualify the selection. The broker checks provider
  provenance and binds the reply to the invocation before publication.

For example, save this declaration in its own model directory.

```sysml
package Api {
    abstract calc def Bounds {
        in attribute low : ScalarValues::Real;
        in attribute high : ScalarValues::Real;
        return attribute valid : ScalarValues::Boolean;
    }
}
```

| Target | Returned path | Declaration |
| --- | --- | --- |
| Go | `Api/Bounds.go` | Interface method |
| Rust | `Api/Bounds.rs` | Trait method without a default |
| TypeScript | `Api/Bounds.d.ts` | Ambient function |
| JavaScript | `Api/Bounds.d.mts` | ESM declaration companion |

The supported signature uses required scalar inputs and at most one scalar
output. The scalar types are Boolean, Integer, Real and String. Every returned
path is listed under `RemainingImplementation`. A blocked signature also
blocks its required dependents. Independent files remain available with
`Incomplete` set. If nothing can be delivered, inspect the blockers and
unresolved dependencies. This profile emits no implementations or runtime files.

## Verification

With Go 1.27.4 and standalone OpenSysML 0.13.0 on the path, run

```sh
go test -count=1 -v ./tests/Syseng/broker/modelAdapter ./tests/Syseng/broker/gateway/UC15 \
    -run '^Test(InspectContracts|InspectStructure|ScaffoldSubmission|Artifact)'
```

For compiler coverage, also put `rustc` and `tsc` on the path and check that
all four consumer subtests pass. Linux tests monitor both fixture trees
during dispatch and prove the observer catches reversed mutations. The
macOS verification job also requires the UC03 native write controls.
