#!/bin/sh
# native-push.sh: the one route by which an unattended native session pushes
# an item's branch (the native skill).
#
#   native/native-push.sh <owner>/<name> <item>
#
# Run from the loop checkout's root. It pushes the branch checked out in the
# worktree .scratch/<owner>/<name>/<item>, a worktree of the clone
# .dev/checkouts/<owner>/<name>, to the same name on that clone's origin: one
# refspec and no "+", so git refuses a non-fast-forward and nothing else
# moves; a first push sets the upstream.
#
# It refuses: a repository that is not <owner>/<name>; an item that is not
# open in the queue state (.dev/queue/items/<item>.yaml); an item with no work
# entry for the repository; a clone whose origin names another repository; a
# worktree that is not that clone's; a detached head; a branch other than the
# one the work entry names; a branch that is not feat/<...>, which no trunk
# is; and any argument after the item.
#
# Why it exists: settings.native.json denies every push the session would run
# itself (Bash(git push*), Bash(git -C * push*)), because allow rules for
# pushes admitted force-pushes, deletes and pushes to other branches ("*"
# spans spaces, slashes and colons). It is a guard against an agent's
# mistake, not a sandbox: make, go and powershell can still run git push.
#
# Every refusal is one line on stderr and exit 2, before anything runs;
# otherwise git push is exec'd, so its output and exit status are its own.

refuse() {
	echo "native-push.sh: $1; usage: native/native-push.sh <owner>/<name> <item>" >&2
	exit 2
}

# norm prints a directory's physical path; git and pwd spell the same
# directory differently (relative, C:/ against /c/, /tmp against /private/tmp).
norm() {
	(cd "$1" 2>/dev/null && pwd -P)
}

top=$(git rev-parse --show-toplevel 2>/dev/null) || refuse "not in a git checkout"
[ "$(norm "$top")" = "$(pwd -P)" ] || refuse "run from the checkout root"

[ $# -eq 2 ] || refuse "takes the repository and the item"
repo=$1 item=$2
owner=${repo%%/*} rname=${repo#*/}
[ "$owner/$rname" = "$repo" ] || refuse "bad repository '$repo'"
for part in "$owner" "$rname"; do
	case $part in
	'' | . | .. | *[!A-Za-z0-9_.-]*) refuse "bad repository '$repo', not <owner>/<name>" ;;
	esac
done
case $item in
'' | [!a-z0-9]* | *[!a-z0-9-]*) refuse "bad item '$item'" ;;
esac

file=.dev/queue/items/$item.yaml
[ -f "$file" ] || refuse "$item is not an open item ($file is missing)"
# The branch of the item's work entry for the repository, as wf writes the
# file: a block list under work:, one key a line.
branch=$(awk -v r="$repo" '
	/^work:/ { inwork = 1; next }
	inwork && /^[^ ]/ { inwork = 0 }
	inwork && /^  - / { mine = 0 }
	inwork && $1 == "-" && $2 == "repository:" { mine = ($3 == r); next }
	inwork && mine && $1 == "branch:" { print $2; exit }' "$file")
[ -n "$branch" ] || refuse "$item has no work entry for $repo with a branch ($file)"
case $branch in
feat/?*) ;;
*) refuse "$item's branch in $repo is $branch, not feat/<...>" ;;
esac

clone=.dev/checkouts/$repo
clone_top=$(git -C "$clone" rev-parse --show-toplevel 2>/dev/null) || refuse "$clone is not a clone"
[ "$(norm "$clone_top")" = "$(norm "$clone")" ] || refuse "$clone is not a clone's top level"
url=$(git -C "$clone" remote get-url origin 2>/dev/null) || refuse "$clone has no origin"
case $url in
*[/:]"$repo" | *[/:]"$repo".git) ;;
*) refuse "$clone's origin is $url, not $repo" ;;
esac
common=$(cd "$clone" && norm "$(git rev-parse --git-common-dir)")

wt=.scratch/$repo/$item
wt_top=$(git -C "$wt" rev-parse --show-toplevel 2>/dev/null) || refuse "$wt is not a git worktree"
[ "$(norm "$wt_top")" = "$(norm "$wt")" ] || refuse "$wt is not a worktree's top level"
wt_common=$(cd "$wt" && norm "$(git rev-parse --git-common-dir)") || refuse "$wt is not a git worktree"
[ "$wt_common" = "$common" ] || refuse "$wt is not a worktree of $clone"

ref=$(git -C "$wt" symbolic-ref -q HEAD) || refuse "$wt has a detached HEAD"
[ "$ref" = "refs/heads/$branch" ] || refuse "$wt is on $ref, not $branch, the branch $item names for $repo"

exec git -C "$wt" push --set-upstream origin "refs/heads/$branch:refs/heads/$branch"
