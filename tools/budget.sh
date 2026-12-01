#!/bin/sh
# budget.sh: the size budgets CI holds the loop to (DESIGN.md, "Provisional").
#
#   tools/budget.sh
#
# Run from the repository's root. It prints every count and exits 1 when one
# is over its budget:
#
#   LOOP.md                               400 lines
#   each .claude/agents/*.md              120 lines
#   each .claude/skills/*/SKILL.md        120 lines
#   non-test Go, every tracked .go file   6000 lines, summed
#
# A file that does not exist yet is reported and passes. Only tracked files
# are counted, so build output and local state are not. The numbers are those
# of budget/'s test, which make test runs; this script prints the counts.

loop_max=400 file_max=120 go_max=6000
over=0

# count prints a file's lines.
count() {
	wc -l <"$1" | tr -d ' '
}

# check prints one count against its budget and records an overrun.
check() {
	if [ "$2" -gt "$3" ]; then
		printf 'OVER  %6d of %6d  %s\n' "$2" "$3" "$1"
		over=1
	else
		printf 'ok    %6d of %6d  %s\n' "$2" "$3" "$1"
	fi
}

git rev-parse --show-toplevel >/dev/null 2>&1 || { echo "budget.sh: not in a git checkout" >&2; exit 2; }
[ -f go.mod ] || { echo "budget.sh: run from the repository's root" >&2; exit 2; }

if [ -f LOOP.md ]; then
	check LOOP.md "$(count LOOP.md)" "$loop_max"
else
	echo "none  LOOP.md does not exist yet"
fi

texts=$(git ls-files '.claude/agents/*.md' '.claude/skills/*/SKILL.md')
[ -n "$texts" ] || echo "none  no agent or skill file exists yet"
for f in $texts; do
	check "$f" "$(count "$f")" "$file_max"
done

total=0
for f in $(git ls-files '*.go' | grep -v '_test\.go$' | sort); do
	n=$(count "$f")
	printf '      %6d            %s\n' "$n" "$f"
	total=$((total + n))
done
check "non-test Go" "$total" "$go_max"

exit $over
