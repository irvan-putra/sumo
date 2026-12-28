#!/bin/sh
# Run the tests under coverage, and fail under 100%.
#
#     sh ci/coverage.sh
#
# Two runs make up the figure. The unit tests cover everything they can call.
# main() calls os.Exit, which no test can survive, so the command is also built
# with `go build -cover` and run the way a person runs it; each run writes its
# counters to GOCOVERDIR. The two profiles are then summed into one, so a block
# counts as covered when either run reached it.
#
# 100 is the whole rule: every statement in every package, with nothing
# excluded. A line no test reaches is rewritten so a test reaches it, mocked,
# or deleted when it is dead code - never named as an exception.
set -eu
root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# 1. the unit tests
go test ./... -covermode=set -coverpkg=./... -coverprofile="$work/unit.out"

# 2. the command itself, including the path where it exits 1
go build -cover -coverpkg=./... -o "$work/sumo" ./cmd/sumo
mkdir -p "$work/cli"
GOCOVERDIR="$work/cli" "$work/sumo" version >/dev/null
GOCOVERDIR="$work/cli" "$work/sumo" help >/dev/null
GOCOVERDIR="$work/cli" "$work/sumo" >/dev/null
if GOCOVERDIR="$work/cli" "$work/sumo" nope 2>/dev/null; then
    echo "coverage: an unknown command exited 0" >&2
    exit 1
fi
go tool covdata textfmt -i="$work/cli" -o="$work/cli.out"

# 3. one profile: the same block appears in both, so the counts are summed
awk 'BEGIN { print "mode: set" }
     $1 == "mode:" { next }
     {
         key = $1
         if (!(key in seen)) { seen[key] = 1; order[++k] = key; stmt[key] = $2 }
         if ($3 + 0 > count[key]) count[key] = $3 + 0
     }
     END { for (i = 1; i <= k; i++) print order[i], stmt[order[i]], count[order[i]] + 0 }' \
    "$work/unit.out" "$work/cli.out" > "$work/cover.out"

# The report is kept where the coverage record can read it: the temp dir is removed on exit, and a
# figure that only ever existed inside it is a measurement thrown away (Irvan, 28 December 2026: a
# red run should still publish and record its point). Written before the gate so a run below 100
# still leaves a figure to publish.
mkdir -p coverage
cp "$work/cover.out" coverage/go.out

go tool cover -func="$work/cover.out" | tail -n 1
if ! awk '$1 != "mode:" && $3 + 0 == 0 { print "  " $1; bad = 1 } END { exit bad }' "$work/cover.out"; then
    echo "coverage: the blocks above ran in no test and no command run" >&2
    exit 1
fi
