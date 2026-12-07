#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 4 ]]; then
    echo "Usage: $0 OPEN_SYSML_CHECKOUT GOOS GOARCH OUTPUT" >&2
    exit 2
fi
base=df402e904b2d227aef4718b908adcf3630241706
script_dir=$(CDPATH= cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
upstream=$1
case "$2/$3" in
    darwin/arm64|darwin/amd64|windows/amd64) ;;
    *) echo "Unsupported provider build target $2/$3" >&2; exit 2 ;;
esac
go_bin=${GO_BIN:-go}
go_bin=$(command -v -- "$go_bin")
case "$4" in
    /*|?:/*) output=$4 ;;
    *) output=$PWD/$4 ;;
esac

export GOTOOLCHAIN=local GOENV=off GOFLAGS= GOEXPERIMENT=
if [[ $("$go_bin" env GOVERSION) != go1.27.4 ]]; then
    echo "UC08 provider requires Go 1.27.4" >&2
    exit 1
fi

scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
# The child has no dependency on the unrelated client projects or their symlinks.
git -C "$upstream" archive "$base" -- go.mod go.sum api internal | tar -x -C "$scratch"
git -C "$scratch" apply "$script_dir/../src/opensysml/uc08-provider.patch"
(
    cd "$scratch"
    CGO_ENABLED=0 GOOS=$2 GOARCH=$3 GOAMD64=v1 GOARM64=v8.0 \
        "$go_bin" build -mod=readonly -trimpath -buildvcs=false -o "$output" ./cmd/syseng-uc08-provider
)
