# LC-252 verification

The baseline is dev `3440826ae03ae3736ef097208d3ff3b7c4bfbb72`.
The tested checker revision is `fa66bed5a3ad342f206f82dcb0ae38aa5a6cf5c3`.
The unchanged model tree is `8449cd51069760ea2e65d0df2ea4ca1106f16eed`.
See the [approved brief](spec.md), [decision](approval.md) and
[Linear evidence](https://linear.app/loopconnect/issue/LC-252).

## Reproduction

Use the tested checker revision above for this historical reproduction. The [current commands](../../../README.md#stage-7-interfaces) exercise the migrated audit.

Run from the repository root on Linux amd64 with Python 3.12.14 and standalone
OpenSysML 0.13.0 on PATH. The binary SHA-256 was
`5306c9fc65b8491f428daa1a2e0d38c5a276cbe11bb10bdb2169b8b5ef2d8a60`.
Run the large exports serially. The direct cold export took 101 seconds and
produced 526,177,752 bytes on the test machine.

```sh
python3 -m unittest discover -s tests/model -p test_interface_audit.py
python3 tests/model/check_interface_contracts.py
find model -type f -name '*.sysml' -print0 |
  xargs -0 sysml -no-record-cache -warnings-as-errors \
    -run-query 'SysengUC01Queries::RequirementCoverage root=SysengUC01Requirements' \
    -run-query 'SysengUC01Queries::PositiveSatisfactions root=SysengModel' \
    tests/model/UC01_checks.sysml.txt
```

| Criterion | Red on the prior checker | Green on the tested revision |
| --- | --- | --- |
| A1 | The 30-second export expired. A timeout also printed the full input list. | The real export completed within 300 seconds. Timeout, nonzero exit, missing file, malformed JSON and empty-array controls refused unusable output. |
| A2 | The saved full export yielded 23 links. Deleting, duplicating, exposing or redirecting the private link escaped detection. A first repair still accepted changing launch to an output or a cancel payload. | 24 distinct typed links passed. The controls rejected invalid ownership paths, visibility, orientation and native item changes. |
| A3 | The export timeout prevented the complete interface run. | The standalone checker verified four provider exchanges, 19 caller types, 15 boundary checks and four planning dispatches. The document queries returned 11 and 56 rows. |

Independent verification passed the initial six tests and both document
queries at 51396de. PC-13 then found a P2 on bbbd1ba. Both moving the Codex
MCP link to Claude's pair of instances and moving only its target passed
the old checker. Both mutations now fail as required. The seven tests
passed on a fresh full export in 115.726 seconds. Independent replay of
the full interface checker passed in 130.520 seconds. The adversarial reviewer
compared all eight system and fifteen broker paths with the model and
reported no remaining P0–P3 defects. Scoped AST lint passed on all three
Python files. Final review and hosted check results are tracked on LC-252.

## Remaining qualification

The commands above exercise model contracts. They do not qualify installed
macOS or Windows processes. The 44-package baseline Go suite passed. The
48 pre-existing Python model tests reported the same six failures and four
errors before and after the change. Five failures require the excluded MCI
extension. Whole-model validation completed 151,817 checks on 16,542
elements with zero violations or unevaluated checks, then stopped at MCI
with exit 2. The other failure and four errors concern model and reviewed
runtime fingerprints. The default production audit rejects the Darwin
manifest on this Linux host. These observations stay open under
[LC-237](https://linear.app/loopconnect/issue/LC-237). No model, manifest,
runtime or generated artifact was changed.
