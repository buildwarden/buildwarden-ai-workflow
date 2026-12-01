#!/bin/sh
# native-tag.sh: the one route by which a native session creates a tag.
#
#   native/native-tag.sh <owner>/<name> <tag> <commit>
#
# Run from the loop checkout's root. A cloud session cannot push a tag, so a
# tag is made on a native machine, in the clone .dev/checkouts/<owner>/<name>.
# The script fetches the clone's origin with its tags, creates an annotated
# tag at the commit and pushes it: one refspec and no "+", so git refuses to
# replace a tag that appeared meanwhile.
#
# The loop records no tag as due (DESIGN.md, "Not carried over"), so nothing
# but the person asking says which tag and commit: settings.native.json
# denies this script to the unattended session, and an attended session runs
# it on Jeff's word.
#
# It refuses: a repository that is not <owner>/<name>; a malformed tag; a
# commit that is not a full commit id; a clone whose origin names another
# repository; a repository with no trunk in .dev/queue/config.yaml; a commit
# that is in none of those trunks on origin; a tag the remote already has
# (the refusal names the commit it is at, so another machine's creation can
# be told from a conflict); a local tag of that name at another commit; and
# any argument after the commit.
#
# Why it exists: settings.native.json denies every push the session would run
# itself, because "*" in a rule spans spaces, so an allow rule for tag pushes
# would admit --force, deletes and other refs, as for native-push.sh. It is a
# guard against an agent's mistake, not a sandbox.
#
# Every refusal is one line on stderr and exit 2, before the tag is created;
# otherwise git push is exec'd, so its output and exit status are its own.

refuse() {
	echo "native-tag.sh: $1; usage: native/native-tag.sh <owner>/<name> <tag> <commit>" >&2
	exit 2
}

# norm prints a directory's physical path; git and pwd spell the same
# directory differently (relative, C:/ against /c/, /tmp against /private/tmp).
norm() {
	(cd "$1" 2>/dev/null && pwd -P)
}

top=$(git rev-parse --show-toplevel 2>/dev/null) || refuse "not in a git checkout"
[ "$(norm "$top")" = "$(pwd -P)" ] || refuse "run from the checkout root"

[ $# -eq 3 ] || refuse "takes the repository, the tag and the commit"
repo=$1 tag=$2 sha=$3
owner=${repo%%/*} rname=${repo#*/}
[ "$owner/$rname" = "$repo" ] || refuse "bad repository '$repo'"
for part in "$owner" "$rname"; do
	case $part in
	'' | . | .. | *[!A-Za-z0-9_.-]*) refuse "bad repository '$repo', not <owner>/<name>" ;;
	esac
done
case $tag in
'' | -* | /* | */ | *..* | *//* | *.lock | *[!A-Za-z0-9._/-]*) refuse "bad tag '$tag'" ;;
esac
case $sha in
*[!0-9a-f]*) refuse "bad commit '$sha', not a full commit id" ;;
esac
[ ${#sha} -eq 40 ] || [ ${#sha} -eq 64 ] || refuse "bad commit '$sha', not a full commit id"

# The repository's trunks in config.yaml: the names in the trunks list of its
# entry under repositories, written "- {name: main, ...}" or "- name: main".
config=.dev/queue/config.yaml
trunks=$(awk -v r="$repo" '
	/^  - / { mine = ($2 == "name:" && $3 == r); next }
	mine && /^ +- / && match($0, /name: *[^,} ]+/) {
		print substr($0, RSTART + 5, RLENGTH - 5) }' "$config" 2>/dev/null | tr -d ' ')
[ -n "$trunks" ] || refuse "$config lists no trunk for $repo"

clone=.dev/checkouts/$repo
clone_top=$(git -C "$clone" rev-parse --show-toplevel 2>/dev/null) || refuse "$clone is not a clone"
[ "$(norm "$clone_top")" = "$(norm "$clone")" ] || refuse "$clone is not a clone's top level"
url=$(git -C "$clone" remote get-url origin 2>/dev/null) || refuse "$clone has no origin"
case $url in
*[/:]"$repo" | *[/:]"$repo".git) ;;
*) refuse "$clone's origin is $url, not $repo" ;;
esac

git -C "$clone" fetch -q --tags origin 2>/dev/null || refuse "fetch of $repo's origin failed"
in=""
for t in $trunks; do
	if git -C "$clone" merge-base --is-ancestor "$sha" "refs/remotes/origin/$t" 2>/dev/null; then
		in=$t
		break
	fi
done
[ -n "$in" ] || refuse "$sha is in no trunk of $repo on origin ($(echo $trunks))"
remote=$(git -C "$clone" ls-remote origin "refs/tags/$tag" "refs/tags/$tag^{}" 2>/dev/null) ||
	refuse "cannot read $repo's tags"
if [ -n "$remote" ]; then
	# An annotated tag's line names the tag object; its ^{} line, the commit.
	at_commit=$(printf '%s\n' "$remote" | awk '$2 ~ /\^\{\}$/ { c = $1 } NR == 1 { f = $1 } END { print (c != "" ? c : f) }')
	refuse "the remote already has $tag at $at_commit (asked at $sha)"
fi
if have=$(git -C "$clone" rev-parse -q --verify "refs/tags/$tag^{commit}"); then
	[ "$have" = "$sha" ] || refuse "a local tag $tag is at $have, not $sha"
else
	git -C "$clone" tag -a "$tag" "$sha" -m "$tag: at $sha in $in" || exit 1
fi

exec git -C "$clone" push origin "refs/tags/$tag:refs/tags/$tag"
