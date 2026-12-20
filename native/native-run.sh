#!/bin/sh
# native-run.sh: the one route by which an unattended native session runs a
# branch's own script or sets a WARDEN_* variable, and by which any native
# session pushes the branch it built (the native skill).
#
#   native/native-run.sh [WARDEN_X=value ...] -- <command> [args]
#
# Run from the loop checkout's root. A worktree <wt> is
# .scratch/<owner>/<name>/<item>, a worktree of the product clone at
# .dev/checkouts/<owner>/<name>. Accepted commands:
#   - <wt>/tools/<path>, with or without assignments: a tracked file of the
#     worktree, outside its tools/workflow/;
#   - with at least one assignment, also <wt>/dist/warden*, go test ... and
#     go -C <wt> test ...;
#   - with none, git -C <wt> push origin feat/<item>, exactly: the item's
#     branch to the same name, never forced. settings.native.json denies every
#     git push the session would type itself, because no allow rule can take
#     "push origin feat/x" without "feat/x:main", "--force" or ":feat/x" too;
#     here a trunk, queue, a tag, a forced or deleting refspec and any other
#     flag are refused, since the one word after origin must be feat/<item>,
#     and so is any git config that would map, mirror or redirect the push
#     (remote.origin.push, .pushurl, .mirror, url.*.pushInsteadOf), and any
#     push URL, after remote.origin.url and url.*.insteadOf, that does not
#     end in <owner>/<name>. The script runs the push itself, with the
#     refspec in full.
#
# Why it exists: settings.native.json allows native/*, so this script needs
# no allow rule of its own. The Claude Code matcher does not match an allow
# rule past an assignment of an unknown variable, and an allow rule for
# .scratch/*/tools/* would match any command starting with .scratch/ that
# contains /tools/ ("*" spans spaces and slashes). The checks below are on the
# command's literal text and the worktree's index; they keep sessions on forms
# the evidence can show as the real command. They are not a sandbox: make, go
# and powershell already run anything. The push form likewise guards against
# a session's mistakes, not a hostile session, which can run those and holds
# write credentials: the limit on what a native session can push is GitHub's,
# the repositories' rulesets on trunks, queue and tags (LOOP.md, "Native
# validation").
#
# Every refusal is one line on stderr and exit 2, before anything runs;
# otherwise the command is exec'd, so its output and exit status are its own.

shapes='accepted: [WARDEN_X=value ...] -- <wt>/tools/<path> [args]; WARDEN_X=value ... -- <wt>/dist/warden*|go test ...|go -C <wt> test ...; -- git -C <wt> push origin feat/<item>; <wt> is .scratch/<owner>/<name>/<item>'

refuse() {
	echo "native-run.sh: $1; $shapes" >&2
	exit 2
}

# norm prints a directory's physical path; git and pwd spell the same
# directory differently (relative, C:/ against /c/, /tmp against /private/tmp).
norm() {
	(cd "$1" 2>/dev/null && pwd -P)
}

# valid_name accepts one path component other than "", "." and "..".
valid_name() {
	case $1 in
	'' | . | .. | */*) return 1 ;;
	esac
	return 0
}

# worktree checks .scratch/$1, $1 being <owner>/<name>/<item>: three valid
# names, a git checkout at .dev/checkouts/<owner>/<name>, and the worktree
# its own top level with that clone's common directory, so it is a branch of
# that repository and not a directory the session made. It sets wt.
worktree() {
	owner=${1%%/*}
	rest2=${1#*/}
	r=${rest2%%/*}
	item=${rest2#*/}
	if [ "$owner/$r/$item" != "$1" ] || ! valid_name "$owner" || ! valid_name "$r" ||
		! valid_name "$item"; then
		refuse ".scratch/$1 is not .scratch/<owner>/<name>/<item>"
	fi
	clone=.dev/checkouts/$owner/$r
	c_top=$(git -C "$clone" rev-parse --show-toplevel 2>/dev/null) || refuse "no clone of $owner/$r at $clone"
	[ "$(norm "$c_top")" = "$(norm "$clone")" ] || refuse "$clone is not a clone's top level"
	wt=.scratch/$1
	wt_top=$(git -C "$wt" rev-parse --show-toplevel 2>/dev/null) || refuse "$wt is not a git worktree"
	[ "$(norm "$wt_top")" = "$(norm "$wt")" ] || refuse "$wt is not a worktree's top level"
	wt_common=$(cd "$wt" && norm "$(git rev-parse --git-common-dir)") || refuse "$wt is not a git worktree"
	c_common=$(cd "$clone" && norm "$(git rev-parse --git-common-dir)") || refuse "$clone is not a git checkout"
	[ "$wt_common" = "$c_common" ] || refuse "$wt is not a worktree of $clone"
}

top=$(git rev-parse --show-toplevel 2>/dev/null) || refuse "not in a git checkout"
[ "$(norm "$top")" = "$(pwd -P)" ] || refuse "run from the checkout root"

# First pass: check the assignments up to "--" and pick out the command's
# first words. Nothing is exported until every check has passed. Secret-looking
# names are refused because the command line is in the transcript.
nassign=0
dashdash=
cmd=
w2=
w3=
w4=
w5=
w6=
i=0
for a in "$@"; do
	if [ -n "$dashdash" ]; then
		i=$((i + 1))
		case $i in
		1) cmd=$a ;;
		2) w2=$a ;;
		3) w3=$a ;;
		4) w4=$a ;;
		5) w5=$a ;;
		6) w6=$a ;;
		esac
		continue
	fi
	if [ "$a" = -- ]; then
		dashdash=1
		continue
	fi
	case $a in
	*=*) ;;
	*) refuse "'$a' before -- is not a NAME=value assignment" ;;
	esac
	name=${a%%=*}
	case $name in
	WARDEN_*) ;;
	*) refuse "variable $name is not WARDEN_*" ;;
	esac
	case ${name#WARDEN_} in
	'' | *[!A-Z0-9_]*) refuse "variable $name is not WARDEN_[A-Z0-9_]+" ;;
	esac
	case $name in
	*_PASSWORD | *_TOKEN | *_SECRET | *_KEY) refuse "variable $name looks like a secret" ;;
	esac
	nassign=$((nassign + 1))
done
[ -n "$dashdash" ] || refuse "no -- before the command"
[ "$i" -gt 0 ] || refuse "no command after --"

case $cmd in
.scratch/*/tools/*)
	# The worktree is what precedes the first /tools/.
	rest=${cmd#.scratch/}
	name=${rest%%/tools/*}
	path=${rest#"$name"/tools/}
	[ "$path" != "$rest" ] || refuse "$cmd is not <wt>/tools/<path>"
	# An empty, "." or ".." component could leave the worktree or dodge the
	# workflow/ check below.
	case /$path/ in
	*//* | */./* | */../*) refuse "$cmd has an empty, . or .. component" ;;
	esac
	# A product branch's copy of the old loop's tooling is not the loop's.
	[ "${path%%/*}" != workflow ] || refuse "$cmd is under the branch's tools/workflow/"
	# The target must be a tracked file of a worktree of a listed clone, so
	# it is a branch's code and not a file the session wrote.
	worktree "$name"
	# Literal, so an untracked "x*" does not match a tracked x.sh as a glob.
	git -C "$wt" --literal-pathspecs ls-files --error-unmatch -- "tools/$path" >/dev/null 2>&1 || refuse "tools/$path is not tracked in $wt"
	;;
git)
	# The push of the branch the session built: six words, no more, so no
	# flag (--force, --delete, --tags, -o) and no second refspec gets in.
	[ "$nassign" -eq 0 ] || refuse "git push takes no assignment"
	if [ "$i" -ne 6 ] || [ "$w2" != -C ] || [ "$w4" != push ] || [ "$w5" != origin ]; then
		refuse "git is accepted only as git -C <wt> push origin feat/<item>"
	fi
	case $w3 in
	.scratch/*) worktree "${w3#.scratch/}" ;;
	*) refuse "git -C $w3: not <wt>" ;;
	esac
	# Whole-word equality: "+feat/i", "feat/i:main" and ":feat/i" are not it.
	[ "$w6" = "feat/$item" ] || refuse "$w6 is not feat/$item, the item's branch"
	git -C "$wt" show-ref --verify --quiet "refs/heads/$w6" || refuse "$wt has no branch $w6"
	# The words are not the whole push: git maps a bare branch name through
	# remote.origin.push (feat/i:main, forced by a "+"), mirror pushes every
	# ref, and pushurl or a pushInsteadOf sends it elsewhere; the session can
	# set each with git config, in any scope or an included file. Refuse while
	# any is set; the exec below also names the refspec in full.
	set_keys=$(git -C "$wt" config --get-regexp \
		'^(remote\.origin\.(push|pushurl|mirror)|url\..*\.pushinsteadof)$' 2>/dev/null |
		sed 's/ .*//' | sort -u | tr '\n' ' ')
	[ -z "$set_keys" ] || refuse "git config sets ${set_keys}which can turn this push into another"
	# remote.origin.url and a url.*.insteadOf send the push elsewhere too, but
	# a machine may set an insteadOf for its own reasons (https to ssh), so
	# these are judged by where they lead: every URL git would push to, as git
	# resolves it, must name the worktree's repository, <owner>/<name> as its
	# last two components (".git" and a trailing "/" aside). The host is not
	# checked: the clone's URL is the session's to write, so nothing on the
	# machine records the right one.
	push_urls=$(git -C "$wt" remote get-url --push --all origin 2>/dev/null) || refuse "$wt has no remote origin"
	[ -n "$push_urls" ] || refuse "$wt has no push URL for origin"
	printf '%s\n' "$push_urls" | while IFS= read -r u; do
		u=${u%/}
		u=${u%.git}
		case $u in
		*/"$owner/$r" | *:"$owner/$r" | "$owner/$r") ;;
		*) exit 1 ;;
		esac
	done || refuse "origin's push URL is not $owner/$r's (git remote get-url --push --all origin: $(printf '%s' "$push_urls" | tr '\n' ' '))"
	# Full names on both sides, no "+": only the item's branch, to the same
	# name, fast-forward only. No hook runs, no tag follows (push.followTags)
	# and no submodule is pushed (push.recurseSubmodules), whatever the config.
	exec git -C "$wt" -c push.followTags=false -c push.recurseSubmodules=no \
		push --no-verify origin "refs/heads/$w6:refs/heads/$w6"
	;;
*)
	[ "$nassign" -gt 0 ] || refuse "$cmd needs no launcher without a WARDEN_* assignment"
	case $cmd in
	.scratch/*/dist/warden*)
		rest=${cmd#.scratch/}
		name=${rest%%/dist/*}
		case ${rest#"$name"/dist/} in
		*/*) refuse "$cmd is not <wt>/dist/warden*" ;;
		esac
		worktree "$name"
		;;
	go)
		if [ "$w2" = test ]; then
			:
		elif [ "$w2" = -C ] && [ "$w4" = test ]; then
			case $w3 in
			.scratch/*) worktree "${w3#.scratch/}" ;;
			*) refuse "go -C $w3: not <wt>" ;;
			esac
		else
			refuse "go is accepted only as go test or go -C <wt> test"
		fi
		;;
	*) refuse "$cmd is not an accepted command" ;;
	esac
	;;
esac

while [ "$1" != -- ]; do
	export "$1"
	shift
done
shift
exec "$@"
