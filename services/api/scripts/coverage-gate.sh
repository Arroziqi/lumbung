#!/usr/bin/env bash
# Enforces the coverage gates of docs/08-quality/testing-strategy.md §8 on a Go
# cover profile produced with -coverpkg=./... :
#   domain + kernel (internal/kernel/**, internal/modules/*/internal/domain/**) >= 90%
#   overall backend                                                             >= 75%
# Excluded from both: cmd/ (process entry) and test helpers (*/dbtest/, */contracttest/).
set -euo pipefail
profile="${1:?usage: coverage-gate.sh <cover.out>}"
awk -v core_min=90 -v all_min=75 '
  NR == 1 { next }                                  # "mode: ..." header
  {
    split($1, a, ":"); file = a[1]
    if (file ~ /\/cmd\// || file ~ /\/dbtest\// || file ~ /\/contracttest\//) next
    key = $1; stmts[key] = $2
    if (!(key in hit) || $3 > 0) hit[key] = ($3 > 0)  # dedupe blocks across packages
    core[key] = (file ~ /\/internal\/kernel\// || file ~ /\/internal\/modules\/[^\/]+\/internal\/domain\//)
  }
  END {
    for (k in stmts) {
      all_t += stmts[k]; if (hit[k]) all_c += stmts[k]
      if (core[k]) { core_t += stmts[k]; if (hit[k]) core_c += stmts[k] }
    }
    core_p = core_t ? 100 * core_c / core_t : 100
    all_p  = all_t  ? 100 * all_c  / all_t  : 100
    printf "coverage: domain+kernel %.1f%% (min %d%%), overall %.1f%% (min %d%%)\n", core_p, core_min, all_p, all_min
    if (core_p < core_min || all_p < all_min) { print "coverage gate FAILED"; exit 1 }
  }' "$profile"
