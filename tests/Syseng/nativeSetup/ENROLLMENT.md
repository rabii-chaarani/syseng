# Native launch enrollment qualification

The desktop deployment controller and the three roles run on macOS arm64. Ordinary startup excludes this qualification command. The build tag is `syseng_enrollment`. A fixed build role selects one executable per job. The default tagged executable stops at connection verification. The signed enrollment test also sets `main.mode=enroll` at link time.

## Run the isolated checks

Run from the repository root on the pinned Mac with Go 1.27.4 and cgo. The overlay keeps adapter tests in the test tree.

```sh
overlay=$(mktemp)
printf '{"Replace":{"%s/src/Syseng/nativeSetup/cmd/enroll/adapter_test.go":"%s/tests/Syseng/nativeSetup/adapter_test.go.txt"}}\n' \
  "$PWD" "$PWD" > "$overlay"
go test -count=1 -race -tags syseng_enrollment -overlay "$overlay" \
  ./src/Syseng/nativeSetup/... ./tests/Syseng/nativeSetup
go vet -tags syseng_enrollment -overlay "$overlay" \
  ./src/Syseng/nativeSetup/... ./tests/Syseng/nativeSetup
```

## Evaluate a managed run

The installation administrator controls the jobs, access grants, roster and evidence. Never run the candidates as root. Use the exact reviewed installer for the target. It binds the installation and all four executable hashes, so rebuilding requires new pins and a new run. The three socket names reported by the kernel are opaque. Clients dial only the administrator-protected literal paths. The installer checks file identities through revocation. Each retained connection must match the expected peer, role, live process generation and code, with an independently observed matching kernel address at each end.

The installer rejects an expired assignment, observes one successful generation, then checks wrong-role refusal, loss of the host and rejection of the replacement. A fresh generation completes the sequence. Teardown must finish between generations. Confirmation of a spent grant is separate from the signed acknowledgment. A missing acknowledgment leaves the grant spent.

The offline verifier expects the exact scoped logs of an independently witnessed run, its corresponding test results and their exit records. Verify source, build and launcher manifests and provenance first. The verifier checks consistency and emits the observations for the frozen Red/Green test. It cannot authenticate arbitrary input files.

```sh
set -eu
: "${RUN:?supply a verified run directory}"
P3_RUN=$(mktemp -d)
go run tests/Syseng/nativeSetup/verify_receipts.go "$RUN" > "$P3_RUN/launch.log"
cp "$RUN/launch.exit" "$RUN/postflight.log" "$RUN/postflight.exit" "$P3_RUN/"
go build -o "$P3_RUN/enrollmentcheck" ./tests/Syseng/nativeSetup/enrollmentcheck
"$P3_RUN/enrollmentcheck" "$P3_RUN"
```

The checker exits 0 for verified observations, 1 for witnessed absence of all enrollments and 2 for invalid evidence.

The signed test proves disposable enrollment only. It grants no Design operation, project access or authority to use the business lanes. A live deployment still needs qualified writer arbitration, confined workers, transport, backup and recovery.

## Verify launch identity before enrollment

From the checkout root on Darwin arm64, run `go test -count=1 ./tests/Syseng/nativeSetup` under an ordinary login. The broker and controller checks exercise a temporary build and inspect both job definitions.

For the separate readiness check, sign in as the approved foreground user (UID 501) with an active Aqua session. Run `go test -count=1 -tags syseng_role_readiness ./tests/Syseng/nativeSetup/roles`. It calls `go run ./tests/Syseng/nativeSetup/roles PRIVATE_DIRECTORY` twice, verifying the two hardened probe identities, six denied launches, and refusal to overwrite either binary. The builder requires an empty private directory owned by the current user.
