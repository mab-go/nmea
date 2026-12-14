#!/usr/bin/env bash
#
# Checks per-package statement coverage from a Go coverage profile, excluding generated *_gen.go
# files, and fails if any package with statements is below the given minimum percentage.
#
# Usage: tools/cover-check.sh <coverprofile> <min-percent>

set -o errexit
set -o nounset
set -o pipefail

profile=$1
min=$2

awk '
	NR == 1 { next }            # the "mode:" header
	$1 ~ /_gen\.go:/ { next }   # generated code
	{
		block = $1                # a block may appear more than once; count it once
		file = block
		sub(/:.*/, "", file)
		pkg = file
		sub(/\/[^\/]*$/, "", pkg)
		pkgOf[block] = pkg
		stmts[block] = $2
		if ($3 > 0) hit[block] = 1
	}
	END {
		for (b in stmts) {
			total[pkgOf[b]] += stmts[b]
			if (b in hit) covered[pkgOf[b]] += stmts[b]
		}
		for (p in total) if (total[p] > 0) printf "%s %.2f\n", p, 100 * covered[p] / total[p]
	}
' "${profile}" | sort | awk -v min="${min}" '
	{
		ok = ($2 + 0 >= min + 0)
		printf "%-55s %7.2f%%  %s\n", $1, $2, ok ? "ok" : "FAIL (min " min "%)"
		if (!ok) bad = 1
	}
	END { exit bad }
'
