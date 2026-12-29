#!/usr/bin/env bash
#
# mayhem/test.sh — RUNS the test binaries mayhem/build.sh produced and maps the results to CTRF.
#  * mayhem/oracle: known-answer tests (LogQL matchers, Prometheus/OpenMetrics text parsing, relabeling,
#    rule files, Kafka JSON decoding).  * pkg/multierror: upstream's own unit tests.
#  * cmd/status and pkg/config/tlscfg: upstream's own unit tests (4 and 9 tests, all offline).
#    TestReload, TestReload_err_cert_update and TestOptionsToConfig are skipped: upstream's checked-in test
#    certificates (testdata/) carry a duplicate SAN extension, which Go >= 1.23 refuses to parse (x509:
#    "certificate contains duplicate extension"); that is stale test data, not a code defect.
# The expected number of passing tests is pinned below, so a neutered program (no output) FAILS.
set -uo pipefail
[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH
SRC="${SRC:-/mayhem}"
cd "$SRC"

emit_ctrf() {
  local tool="$1" passed="$2" failed="$3" skipped="${4:-0}" pending="${5:-0}" other="${6:-0}"
  local tests=$(( passed + failed + skipped + pending + other ))
  cat > "${CTRF_REPORT:-$SRC/ctrf-report.json}" <<JSON
{
  "results": {
    "tool": { "name": "$tool" },
    "summary": {
      "tests": $tests,
      "passed": $passed,
      "failed": $failed,
      "pending": $pending,
      "skipped": $skipped,
      "other": $other
    }
  }
}
JSON
  printf 'CTRF {"results":{"tool":{"name":"%s"},"summary":{"tests":%d,"passed":%d,"failed":%d,"pending":%d,"skipped":%d,"other":%d}}}\n' \
    "$tool" "$tests" "$passed" "$failed" "$pending" "$skipped" "$other"
  [ "$failed" -eq 0 ]
}

EXPECTED_ORACLE=10   # tests in mayhem/oracle/oracle_test.go
passed=0; failed=0; skipped=0

run_bin() {  # <binary> <workdir> <min passes> [extra test flags]
  local bin="$1" dir="$2" min="$3" extra="${4:-}" out p f s
  if [ ! -x "$bin" ]; then echo "test.sh: $bin missing (build.sh bug)" >&2; failed=$((failed+1)); return; fi
  out=$(cd "$dir" && "$bin" -test.v $extra 2>&1); local rc=$?
  echo "$out" | tail -n 30
  p=$(printf '%s\n' "$out" | grep -c '^--- PASS')
  f=$(printf '%s\n' "$out" | grep -c '^--- FAIL')
  s=$(printf '%s\n' "$out" | grep -c '^--- SKIP')
  passed=$((passed+p)); failed=$((failed+f)); skipped=$((skipped+s))
  if [ "$rc" -ne 0 ] && [ "$f" -eq 0 ]; then failed=$((failed+1)); fi
  if [ "$p" -lt "$min" ]; then
    echo "test.sh: $bin passed $p tests, expected at least $min" >&2
    failed=$((failed+1))
  fi
}

run_bin "$SRC/mayhem-build/oracle.test" "$SRC/mayhem/oracle" "$EXPECTED_ORACLE"
run_bin "$SRC/mayhem-build/multierror.test" "$SRC/pkg/multierror" 1
run_bin "$SRC/mayhem-build/status.test" "$SRC/cmd/status" 4
run_bin "$SRC/mayhem-build/tlscfg.test" "$SRC/pkg/config/tlscfg" 6 "-test.skip=^(TestReload|TestReload_err_cert_update|TestOptionsToConfig)\$"

emit_ctrf "go-test" "$passed" "$failed" "$skipped"
