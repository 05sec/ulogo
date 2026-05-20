#!/bin/sh
set -eu

threshold="${ROOT_COVERAGE_THRESHOLD:-80.0}"
coverprofile="${TMPDIR:-/tmp}/ulogo-root-cover.$$.out"
trap 'rm -f "$coverprofile"' EXIT

go test -coverprofile="$coverprofile" .

coverage="$(
	go tool cover -func="$coverprofile" |
		awk '/^total:/ {gsub("%", "", $3); print $3}'
)"

awk -v got="$coverage" -v want="$threshold" 'BEGIN {
	if ((got + 0) < (want + 0)) {
		printf("root package coverage %.1f%% is below threshold %.1f%%\n", got, want)
		exit 1
	}
	printf("root package coverage %.1f%% meets threshold %.1f%%\n", got, want)
}'
