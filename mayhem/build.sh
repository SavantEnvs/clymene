#!/usr/bin/env bash
#
# mayhem/build.sh — build the go-fuzz harnesses as sanitized libFuzzer binaries (go-fuzz-build -libfuzzer +
# clang link) and the functional-oracle test binaries. Runs in the commit image as `mayhem` in /mayhem.
#
# AIR-GAPPED (SPEC §6.5): the PATCH tier re-runs this offline; modules resolve from the file proxy on
# $GOMODCACHE first, the network only fills cache misses on the first online build.
set -euo pipefail

[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH

: "${CC:=clang}" ; : "${CXX:=clang++}" ; : "${LIB_FUZZING_ENGINE:=-fsanitize=fuzzer}"
# OSS-Fuzz Go path is ASan-only for the libFuzzer link.
: "${SANITIZER_FLAGS=-fsanitize=address}"
: "${MAYHEM_JOBS:=$(nproc)}"
export CC CXX LIB_FUZZING_ENGINE SANITIZER_FLAGS MAYHEM_JOBS
: "${GO_DEBUG_FLAGS:=-g -gdwarf-3}"

# Go >= 1.25 emits DWARF 5; the spec needs < 4 (SPEC §6.2 item 10).
export GOEXPERIMENT="${GOEXPERIMENT:+$GOEXPERIMENT,}nodwarf5"
export GOFLAGS="${GOFLAGS:--mod=mod}"
export GOPROXY="${GOPROXY:-file://$(go env GOMODCACHE)/cache/download,https://proxy.golang.org,direct}"

SRC="${SRC:-/mayhem}"
cd "$SRC"
go version

go get github.com/dvyukov/go-fuzz/go-fuzz-dep

mkdir -p "$SRC/mayhem-build"

# No go_runtime_ready.c shim: the pinned go-fuzz-build already exports LLVMFuzzerInitialize (cgo's export
# wrapper waits for the Go runtime init), and linking the shim too is a duplicate symbol.

# One package per target (go-fuzz-build compiles one Fuzz per package). Names = Mayhemfile targets.
# Leak sanitizer off at build time (SPEC §6.2 item 15); ASan/UBSan stay on.
LSAN_O="$SRC/mayhem-build/lsan_off.o"
$CXX $SANITIZER_FLAGS $GO_DEBUG_FLAGS -c "$SRC/mayhem/lsan_off.cc" -o "$LSAN_O"

TARGETS="clymene logql textparse relabel rulefmt kafka_unmarshal stages_config promtail_config gateway_http promtail_gateway_http"
for TARGET in $TARGETS; do
  echo "=== building $TARGET (go-fuzz-build -libfuzzer) ==="
  (
    cd "$SRC/mayhem/harnesses/$TARGET"
    go-fuzz-build -libfuzzer -o "$SRC/mayhem-build/$TARGET.a"
  )
  $CXX $SANITIZER_FLAGS $LIB_FUZZING_ENGINE $GO_DEBUG_FLAGS "$LSAN_O" \
      "$SRC/mayhem-build/$TARGET.a" -o "$SRC/$TARGET"
  # No `grep -q`: under pipefail nm would die of SIGPIPE.
  nm "$SRC/$TARGET" | grep ' T LLVMFuzzerInitialize$' >/dev/null \
    || { echo "build.sh: LLVMFuzzerInitialize init export missing from $SRC/$TARGET" >&2; exit 1; }
  echo "built $SRC/$TARGET"
done

# Test binaries, with the project's NORMAL flags (no sanitizers); mayhem/test.sh only runs them.
go test -c -o "$SRC/mayhem-build/oracle.test" ./mayhem/oracle
go test -c -o "$SRC/mayhem-build/multierror.test" ./pkg/multierror
go test -c -o "$SRC/mayhem-build/status.test" ./cmd/status
go test -c -o "$SRC/mayhem-build/tlscfg.test" ./pkg/config/tlscfg
echo "build.sh complete"
