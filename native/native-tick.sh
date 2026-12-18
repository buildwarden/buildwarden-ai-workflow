#!/usr/bin/env bash
# Scheduled native session for one machine, macOS or Linux (Git Bash on Windows).
#
#   native/native-tick.sh <machine>        # e.g. macbook
#   native/native-tick.sh <machine> merge  # the merge poller (below)
#
# Run by launchd (install-macos.sh) or Task Scheduler (install-windows.ps1)
# from a dedicated checkout of the loop's repository that nobody edits by
# hand. One run:
#
#   1. resets the checkout to origin/main and builds dist/wf (make build);
#   2. brings the queue state, .dev/queue, to origin/queue;
#   3. resets each product clone the machine lists in config.yaml,
#      .dev/checkouts/<owner>/<name>, to its trunk, and removes the worktrees
#      under .scratch/<owner>/<name>/ whose item is done or whose branch is
#      gone from origin;
#   4. releases the leases an earlier session of this machine left;
#   5. merges, with wf merge, the pull requests that are ready on the trunks
#      config.yaml gives this machine (merge: <machine>): the wrapper does
#      it, not a session;
#   6. asks wf gate whether a step is owed to one of the machine's hosts, and
#      only then starts a headless Claude Code session on the native skill.
#      An idle run starts no agent and costs nothing.
#
# Nothing a session left is ever reset away unseen: uncommitted or unpushed
# changes in .dev/queue are saved under $BW_STATE_DIR/leftover/<run>/ first,
# a worktree with changes is kept and named, and a local branch is deleted
# only with git branch -d, tested against a trunk config.yaml lists.
#
# A session finished when claude exited 0, it left no background process
# (each carries BW_NATIVE_SESSION=<machine>.<run>; the wrapper sends TERM to
# those it finds; skipped under Git Bash, whose ps shows no environment), no
# lease (a step it took is marked or given back) and no change in .dev/queue.
# Any other run is failed, with why.
#
# The merge poller is this script in merge mode, run every few minutes from a
# second dedicated checkout (install-windows.ps1 install-merge), so a merge
# ready just after a scheduled run does not wait hours for the next. Its
# state directory is $BW_STATE_DIR/merge, with its own lock and logs. A poll
# first reads origin's main and queue with git ls-remote. When both are as
# the last poll saw them and that poll was offered no merge and told of none
# that waits (for CI, or for GitHub to report it mergeable), it exits
# writing nothing at all, no log included; any other leaves the next poll
# to look again. Any other poll does steps 1 and 2 (make build only when
# main moved since the last build), then step 5 alone: no clone reset, no
# lease release but its own, no gate, no agent. A merge that failed after
# its claim is claimed again an hour later, not at every poll. Its status
# file is machines/<machine>.merge.yaml, pushed only when the outcome or the
# reason changes: merged, idle (no merge owed), waiting (a merge offered and
# not made, or one that waits, with why) or failed. A scheduled session
# holds the poller's lock from step 4 through step 5, waiting for a poll
# that runs, so it never releases a live poll's merge lease as stale.
#
# Every exit after the lock is taken records the run in machines/<machine>.yaml
# on the queue branch, through wf commit: outcome worked, idle, skipped or
# failed, and a one-line reason. It is pushed only when the outcome or the
# reason changes, or the last push is a day old. wf does not read the file;
# it is there for Jeff.
#
# Environment (all optional):
#   BW_MIN_FREE_GB  free disk needed to start (default 40)
#   BW_MAX_TURNS    turn cap for the agent session (default 400)
#   BW_STATE_DIR    lock, logs and saved leftovers (default
#                   ~/Library/Application Support/buildwarden-native on macOS,
#                   ~/.local/state/buildwarden-native elsewhere)
#   BW_FORCE=1      skip the gate and the AC-power check (a manual run)
#   BW_KEYCHAIN_SERVICE, BW_KEYCHAIN_ACCOUNT
#                   the login keychain item holding the Anthropic API key on
#                   macOS (default com.buildwarden.native-tick and
#                   anthropic-api-key; install-macos.sh writes either into the
#                   plist when it is set at install time)
#   ANTHROPIC_API_KEY
#                   when set and not empty, the key given to claude as it is,
#                   in place of the keychain read
#
# How claude authenticates: on macOS the wrapper reads an API key from the
# login keychain, after the gate so an idle run reads nothing, and passes it
# to claude alone, because a launchd run cannot refresh claude's own OAuth
# login once it expires. A key it cannot read stops the run before claude
# starts. Elsewhere claude uses its own login. The key goes into an unexported
# variable and never into the log, the status file, the prompt or an
# argument; this script never runs with xtrace.
set -euo pipefail

machine="${1:?usage: native-tick.sh <machine> [merge]}"
mode="${2:-session}"
case $mode in
session | merge) ;;
*)
	echo "usage: native-tick.sh <machine> [merge]" >&2
	exit 2
	;;
esac
repo="$(cd "$(dirname "$0")/.." && pwd)"
if [ "$(uname -s)" = Darwin ]; then
	state="${BW_STATE_DIR:-$HOME/Library/Application Support/buildwarden-native}"
else
	state="${BW_STATE_DIR:-$HOME/.local/state/buildwarden-native}"
fi
[ "$mode" = session ] || state="$state/merge"
mkdir -p "$state/logs"
run="$(date -u +%Y%m%dT%H%M%SZ)"
now="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
session="$machine.$run"
queue=.dev/queue
status_file="machines/$machine.yaml"
[ "$mode" = session ] || status_file="machines/$machine.merge.yaml"

# launchd starts with a bare PATH; pick up ~/.local/bin (the owner's own
# overrides), rustup's proxies, then mise and Homebrew.
export PATH="$HOME/.local/bin:/opt/homebrew/opt/rustup/bin:$HOME/.cargo/bin:$HOME/.local/share/mise/shims:/opt/homebrew/bin:/usr/local/bin:$PATH"

# A merge poll with nothing new exits here, before its log or lock exists. A
# failed ls-remote leaves heads empty: the poll goes on and logs the fetch.
heads=""
if [ "$mode" = merge ]; then
	heads=$(git -C "$repo" ls-remote origin refs/heads/main refs/heads/queue 2>/dev/null) || heads=""
	if [ -n "$heads" ] && [ "$heads" = "$(cat "$state/seen" 2>/dev/null)" ]; then
		exit 0
	fi
fi
exec >>"$state/logs/$run.log" 2>&1
echo "native-tick $machine $mode $run in $repo"
[ "$mode" = session ] || [ -n "$heads" ] || echo "git ls-remote origin failed"

# take_lock takes the lock directory $1 for this run. It fails while a live
# process holds it, and takes over a stale one (no live pid).
take_lock() {
	if ! mkdir "$1" 2>/dev/null; then
		kill -0 "$(cat "$1/pid" 2>/dev/null)" 2>/dev/null && return 1
		echo "taking over a stale lock $1"
	fi
	echo $$ >"$1/pid"
}

# One session per machine at a time, and one poll.
lock="$state/lock"
if ! take_lock "$lock"; then
	echo "skip: another native session holds $lock"
	exit 0
fi

outcome="" reason="" unmerged="" stage="setup" session_started="" finish_checked=""
leftover="" dirty_worktree="" clones="" unfinished_why="" merge_lock=""
# skip and stop end the run with a fixed one-line reason, so an unchanged
# situation writes an unchanged status file.
skip() { outcome=skipped reason="skip: $1"; echo "$reason"; exit 0; }
stop() { outcome=failed reason="stop: $1"; echo "$reason"; exit 1; }

# epoch converts a UTC timestamp to seconds, with GNU date (Git Bash, Linux)
# or BSD date (macOS).
# shellcheck disable=SC2329 # called from the EXIT trap
epoch() {
	date -u -d "$1" +%s 2>/dev/null || date -u -j -f %Y-%m-%dT%H:%M:%SZ "$1" +%s 2>/dev/null ||
		echo 0
}

# fetch runs git fetch, retrying a network or auth failure with backoff
# (2s, 4s, 8s): GitHub refuses a valid key now and then for a few seconds.
# Its returns are explicit: a bare return in a function the EXIT trap calls
# returns the status the script exited with, in bash 4 and later.
fetch() {
	local delay
	for delay in 2 4 8 0; do
		git fetch -q "$@" && return 0
		[ "$delay" -eq 0 ] && return 1
		echo "fetch $* failed; retrying in ${delay}s"
		sleep "$delay"
	done
}

# reset_queue brings .dev/queue to origin/queue as last fetched. It returns 1
# when a session left uncommitted changes, untracked files or unpushed
# commits there, after saving them under $state/leftover/<run>/.
reset_queue() {
	local d="$state/leftover/$run" left=0
	if [ -n "$(git -C "$queue" status --porcelain)" ] ||
		[ -n "$(git -C "$queue" rev-list origin/queue..HEAD 2>/dev/null)" ]; then
		mkdir -p "$d"
		git -C "$queue" diff HEAD >"$d/uncommitted.patch"
		git -C "$queue" ls-files -z --others --exclude-standard |
			tar -C "$queue" --null -T - -cf "$d/untracked.tar"
		git -C "$queue" format-patch -q -o "$d/commits" origin/queue..HEAD
		echo "saved the changes a session left in $queue to $d"
		left=1
	fi
	git -C "$queue" reset -q --hard origin/queue
	git -C "$queue" clean -fdq
	return $left
}

# wf_release runs dist/wf release with the arguments given and prints what it
# released. wf commits and pushes the release itself; its exit 3 is "nothing
# to release".
wf_release() {
	local out rc=0
	out=$(dist/wf release "$@") || rc=$?
	case $rc in
	0 | 3) printf '%s' "$out" ;;
	*) return 1 ;;
	esac
}

# record_status writes machines/<machine>.yaml and pushes it with wf commit
# (see the top).
# shellcheck disable=SC2329 # called from the EXIT trap
record_status() {
	local f="$status_file" prev_outcome prev_reason prev_since prev_last since
	cd "$repo" || return
	[ -x dist/wf ] && [ -d "$queue" ] || { echo "status: no wf or no $queue; not recorded"; return; }
	fetch origin '+refs/heads/queue:refs/remotes/origin/queue' || { echo "status: cannot fetch the queue branch"; return; }
	if ! reset_queue; then
		outcome=failed reason="a session left changes in $queue, saved in the state directory"
	fi
	prev_outcome=$(sed -n 's/^outcome: //p' "$queue/$f" 2>/dev/null)
	prev_reason=$(sed -n 's/^reason: "\(.*\)"$/\1/p' "$queue/$f" 2>/dev/null)
	prev_since=$(sed -n 's/^since: //p' "$queue/$f" 2>/dev/null)
	prev_last=$(sed -n 's/^last_run: //p' "$queue/$f" 2>/dev/null)
	if [ "$prev_outcome" = "$outcome" ] && [ "$prev_reason" = "$reason" ] &&
		{ [ "$mode" = merge ] || [ $(($(date -u +%s) - $(epoch "$prev_last"))) -lt 86400 ]; }; then
		echo "status: $outcome, unchanged since $prev_since; not pushed"
		return
	fi
	since="$now"
	[ "$prev_outcome" = "$outcome" ] && [ -n "$prev_since" ] && since="$prev_since"
	mkdir -p "$queue/machines"
	cat >"$queue/$f" <<-EOF
		# Written by native/native-tick.sh ($mode). One line of reason, no logs.
		machine: $machine
		last_run: $now
		outcome: $outcome
		reason: "$reason"
		since: $since
	EOF
	if dist/wf commit -worker "host:native-tick/$session" -m "$machine: $mode status $outcome" "$f"; then
		echo "status: pushed $outcome ($reason)"
	else
		echo "status: wf commit failed; not pushed"
		git -C "$queue" reset -q --hard origin/queue
	fi
}

# note_leftover adds one note to leftover, the cleanup's "; "-separated list.
note_leftover() { leftover="${leftover:+$leftover; }$1"; }

# item_done succeeds when item $1 is merged: its file is under items/done/.
item_done() {
	[ -f "$queue/items/done/$1.yaml" ]
}

# clean_worktrees removes, for the clone of repository $1, each worktree
# .scratch/<owner>/<name>/<item> whose item is done or whose branch is gone
# from origin after the prune fetch, and then its local branch, with git's
# safe forms only: git branch -d tests the branch against each of the
# repository's trunks ($2...) in turn. A worktree with changes is named and
# fails the run; a branch merged into no trunk, a detached worktree with
# changes and a directory that is no worktree are named and kept.
clean_worktrees() {
	local name=$1 clone=.dev/checkouts/$1 d wt branch t gone
	shift
	for d in ".scratch/$name"/*/; do
		[ -d "$d" ] || continue
		wt=${d%/}
		if [ "$(git -C "$d" rev-parse --show-prefix 2>/dev/null)" != "" ] || [ ! -f "$d.git" ]; then
			note_leftover "$wt is not a worktree"
			continue
		fi
		if ! branch=$(git -C "$d" symbolic-ref -q --short HEAD); then
			if [ -n "$(git -C "$d" status --porcelain)" ]; then
				note_leftover "detached worktree $wt has changes"
			elif git -C "$clone" worktree remove "$repo/$wt"; then
				echo "cleanup: removed detached worktree $wt"
			else
				note_leftover "detached worktree $wt not removed"
			fi
			continue
		fi
		if ! item_done "${wt##*/}" &&
			git -C "$clone" rev-parse -q --verify "refs/remotes/origin/$branch" >/dev/null; then
			continue
		fi
		if [ -n "$(git -C "$d" status --porcelain)" ]; then
			note_leftover "leftover worktree $wt has changes"
			dirty_worktree=1
			continue
		fi
		git -C "$clone" worktree remove "$repo/$wt" || {
			note_leftover "leftover worktree $wt not removed"
			continue
		}
		echo "cleanup: removed $wt ($branch)"
		gone=""
		for t in "$@"; do
			git -C "$clone" branch -q --set-upstream-to="origin/$t" "$branch" 2>/dev/null || continue
			if git -C "$clone" branch -q -d "$branch" 2>/dev/null; then
				gone=1
				break
			fi
		done
		[ -n "$gone" ] || note_leftover "branch $branch of $name not deleted (merged into none of: $*)"
	done
}

# reset_clones resets each clone the machine lists, .dev/checkouts/<owner>/<name>,
# to its first trunk, whatever branch or changes a session left there; with
# cleanup it also cleans the clone's worktrees. clones holds wf native
# -clones's lines, "<owner>/<name>\t<trunk>[\t<trunk>...]". A clone that is
# not there stops the run: its owner makes it (wf native -check prints the
# command).
reset_clones() {
	local name trunk more c tab
	tab=$(printf '\t')
	while IFS="$tab" read -r name trunk more; do
		[ -n "$name" ] || continue
		c=.dev/checkouts/$name
		git -C "$c" rev-parse --git-dir >/dev/null 2>&1 ||
			stop "no clone of $name at $c (its owner clones it; see install check)"
		(cd "$c" && fetch --prune origin) || stop "fetch of $name failed"
		git -C "$c" switch -q -f -C "$trunk" "origin/$trunk"
		git -C "$c" reset -q --hard "origin/$trunk"
		git -C "$c" clean -fdq
		git -C "$c" worktree prune
		# shellcheck disable=SC2086 # the other trunks: names without spaces
		[ "${1:-}" != cleanup ] || clean_worktrees "$name" "$trunk" $more
	done <<LIST
$clones
LIST
}

# sweep sends TERM to each process still carrying BW_NATIVE_SESSION=$1 after
# the session exits, and prints how many it signalled, or "skipped" where ps
# shows no environment (Git Bash). The process list is read whole first, so
# no filter's own command line matches.
sweep() {
	local tag="BW_NATIVE_SESSION=$1" procs pid rest n=0 f env nl
	nl=$(printf '\n.')
	nl=${nl%.}
	case $(uname -s) in
	Darwin)
		procs=$(ps -axeww -o pid=,command= 2>/dev/null) || { echo skipped; return; }
		while read -r pid rest; do
			[ "$pid" != $$ ] || continue
			case " $rest " in
			*" $tag "*) kill -TERM "$pid" 2>/dev/null && n=$((n + 1)) ;;
			esac
		done <<PROCS
$procs
PROCS
		;;
	Linux)
		for f in /proc/[0-9]*/environ; do
			pid=${f#/proc/}
			pid=${pid%/environ}
			[ "$pid" != $$ ] || continue
			env=$({ tr '\0' '\n' <"$f"; } 2>/dev/null) || continue
			case "$nl$env$nl" in
			*"$nl$tag$nl"*) kill -TERM "$pid" 2>/dev/null && n=$((n + 1)) ;;
			esac
		done
		;;
	*)
		echo skipped
		return
		;;
	esac
	echo "$n"
}

# check_finished sets unfinished_why to why the session that just exited did
# not finish, or to nothing when it did (see the top). The leases it still
# held are released, so the step is offered again.
check_finished() {
	local swept left why=""
	cd "$repo" || return
	finish_checked=1
	swept=$(sweep "$session")
	case $swept in
	skipped) echo "sweep skipped (no process environment on $(uname -s))" ;;
	0) ;;
	*) why="killed $swept background processes the session left" ;;
	esac
	if ! fetch origin '+refs/heads/queue:refs/remotes/origin/queue'; then
		why="${why:+$why; }cannot fetch the queue branch"
	elif ! reset_queue; then
		why="${why:+$why; }left changes in $queue, saved in the state directory"
	fi
	if left=$(wf_release -session "$session" -why "the session ended holding it"); then
		[ -z "$left" ] || {
			printf '%s\n' "$left"
			why="${why:+$why; }left $(printf '%s\n' "$left" | wc -l | tr -d ' ') leases, released"
		}
	else
		why="${why:+$why; }its leases were not released (wf release failed)"
	fi
	[ "$swept" != skipped ] || [ -z "$why" ] || why="$why; sweep skipped"
	unfinished_why=$why
}

# api_key sets key to the API key claude gets, or to nothing off macOS, and
# logs where it came from, never the value. security reads no
# terminal and its stderr is dropped: the stop reason names the item and the
# exit code instead.
api_key() {
	local svc acct rc=0
	if [ -n "${ANTHROPIC_API_KEY:-}" ]; then
		key=$ANTHROPIC_API_KEY
		echo "auth: ANTHROPIC_API_KEY from the environment"
		return 0
	fi
	if [ "$(uname -s)" != Darwin ]; then
		key=""
		echo "auth: claude's own login (not macOS)"
		return 0
	fi
	svc=${BW_KEYCHAIN_SERVICE:-com.buildwarden.native-tick}
	acct=${BW_KEYCHAIN_ACCOUNT:-anthropic-api-key}
	key=$(security find-generic-password -s "$svc" -a "$acct" -w </dev/null 2>/dev/null) || rc=$?
	if [ "$rc" -ne 0 ] || [ -z "$key" ]; then
		key=""
		stop "cannot read the Anthropic API key from the login keychain (service $svc, account $acct; security exit $rc): add it with security add-generic-password -s $svc -a $acct -w"
	fi
	echo "auth: API key from the login keychain (service $svc, account $acct)"
}

# shellcheck disable=SC2329 # called from the EXIT trap
on_exit() {
	local rc=$?
	set +e
	if [ -n "$session_started" ] && [ -z "$finish_checked" ]; then
		check_finished
		outcome=failed reason="the wrapper was stopped during the session (exit $rc)"
	fi
	[ -n "$reason" ] || { outcome=failed reason="exit $rc during $stage"; }
	[ -z "$unmerged" ] || reason="$reason; not merged: $unmerged"
	if [ -n "$leftover" ]; then
		reason="$reason; $leftover"
		[ -z "$dirty_worktree" ] || outcome=failed
	fi
	reason=$(printf '%s' "$reason" | tr -d '"\134' | tr '\n' ' ' | cut -c1-200)
	record_status
	[ -z "$merge_lock" ] || rm -rf "$merge_lock"
	rm -rf "$lock"
	exit "$rc"
}
trap on_exit EXIT

# Keep a month of logs.
find "$state/logs" -name '*.log' -mtime +30 -delete 2>/dev/null || true

# pmset's output is captured first: under pipefail, grep -q exiting on the
# first match makes pmset's next write SIGPIPE and the pipeline 141. A merge
# needs neither power nor disk.
if [ "$mode" = session ] && [ "${BW_FORCE:-}" != 1 ] && [ "$(uname -s)" = Darwin ]; then
	batt=$(pmset -g batt 2>/dev/null || true)
	case $batt in
	*"AC Power"*) ;;
	*) skip "on battery" ;;
	esac
fi
free_gb=$(df -Pk "$repo" | awk 'NR==2 {print int($4/1024/1024)}')
if [ "$mode" = session ] && [ "$free_gb" -lt "${BW_MIN_FREE_GB:-40}" ]; then
	echo "${free_gb}G free, need ${BW_MIN_FREE_GB:-40}G (VM images and test caches)"
	skip "low disk"
fi

cd "$repo"
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
	git status --short
	stop "the dedicated checkout has local changes"
fi
stage="sync"
# A poll that fails before it writes seen again is not skipped by the next.
rm -f "$state/seen"
fetch --prune origin
git switch -q main
git reset -q --hard origin/main
git worktree prune
if [ -d "$queue" ]; then
	reset_queue || note_leftover "an earlier session left changes in $queue, saved in the state directory"
else
	git worktree add -q -B queue "$queue" origin/queue
fi
stage="build wf"
main=$(git rev-parse HEAD)
if [ "$mode" = merge ] && [ -x dist/wf ] && [ "$main" = "$(cat "$state/built" 2>/dev/null)" ]; then
	echo "wf: built at $main already"
else
	make build
	echo "$main" >"$state/built"
fi
# The poller leaves the clones to wf, which fetches what it reads, and
# releases no earlier lease: a scheduled session may be running beside it.
if [ "$mode" = session ]; then
	stage="clones"
	clones=$(dist/wf native -machine "$machine" -clones) || stop "wf native -clones failed"
	reset_clones cleanup
	[ -z "$leftover" ] || echo "cleanup: $leftover"
	# The poller's lock is held through the stale release and the merges: a
	# live poll's merge lease, its worker a session of this machine too, is
	# then never released as stale, and a dead poll's still is.
	stage="merge lock"
	mkdir -p "$state/merge"
	n=0
	until take_lock "$state/merge/lock"; do
		[ $n -lt 300 ] || stop "the merge poller has held $state/merge/lock for 10 minutes (its logs: $state/merge/logs)"
		[ $n -gt 0 ] || echo "waiting for the merge poller ($state/merge/lock)"
		n=$((n + 1))
		sleep 2
	done
	merge_lock="$state/merge/lock"
	# The gate does not offer a step another worker leases, so the leases an
	# earlier scheduled session of this machine left are released first.
	stage="release"
	wf_release -stale -machine "$machine" -session "$session" || stop "wf release -stale failed"
fi
# The merges config.yaml gives this machine (a trunk's merge: <machine>) are
# the wrapper's, not the session's: wf merge holds each to its conditions. One
# that does not merge waits for the next run: its lease goes back by session,
# which is no give-back of the step, and the status file's reason names it.
# wf next offers no merge that waits for CI or for GitHub to report its pull
# request mergeable; offered nothing, it names each in an idle line,
# "<item> merge: it waits for ...", which waits keeps.
stage="merge"
merger="machine:$machine/$session"
rc=0
owed=$(dist/wf next -all -worker "$merger") || rc=$?
case $rc in
0 | 3) ;;
*) stop "wf next for the machine's merges failed" ;;
esac
waits=""
if [ $rc -eq 3 ]; then
	waits=$(printf '%s\n' "$owed" | awk '/^[^ ]+ merge: it waits for / {
		sub(/ merge: it/, ""); printf "%s%s", sep, $0; sep = ", " }')
	owed=""
fi
# A merge that failed after its claim is claimed again an hour later, not at
# every poll: each claim and release is a push to the queue branch.
mkdir -p "$state/failed"
find "$state/failed" -type f -mmin +60 -delete 2>/dev/null || true
offered="" merged=""
while IFS="$(printf '\t')" read -r name step _; do
	[ "$step" = merge ] || continue
	offered=1
	failed="$state/failed/$name"
	if [ -f "$failed" ]; then
		unmerged="${unmerged:+$unmerged, }$name ($(cat "$failed"))"
		echo "merge: $name failed less than an hour ago; not claimed"
		continue
	fi
	if out=$(dist/wf claim "$name" merge -worker "$merger" 2>&1); then
		if out=$(dist/wf merge "$name" -worker "$merger" 2>&1); then
			merged="${merged:+$merged, }$name"
			rm -f "$failed"
		else
			printf '%s\n' "$out" | tail -n 1 >"$failed"
			unmerged="${unmerged:+$unmerged, }$name ($(cat "$failed"))"
		fi
	fi
	printf 'merge: %s\n%s\n' "$name" "$out"
done <<EOF
$owed
EOF
wf_release -session "$session" -why "not merged; the next run tries again" ||
	stop "wf release of the machine's merges failed"
[ -z "$merge_lock" ] || rm -rf "$merge_lock"
merge_lock=""
if [ "$mode" = merge ]; then
	if [ -n "$merged" ]; then
		outcome=merged reason="merged: $merged"
	elif [ -n "$offered" ]; then
		outcome=waiting reason="waiting: a merge was offered and not made"
	elif [ -n "$waits" ]; then
		outcome=waiting reason="waiting: $waits"
	else
		outcome=idle reason="idle: no merge owed"
	fi
	# Only a poll offered no merge, and told of none that waits, lets the
	# next one skip unchanged heads.
	[ -n "$offered$waits" ] || [ -z "$heads" ] || printf '%s\n' "$heads" >"$state/seen"
	echo "$reason"
	exit 0
fi
stage="gate"
if [ "${BW_FORCE:-}" = 1 ]; then
	echo "gate: skipped (BW_FORCE=1)"
else
	rc=0
	gate_out=$(dist/wf gate -machine "$machine") || rc=$?
	printf '%s\n' "$gate_out"
	case $rc in
	0) ;;
	3)
		outcome=idle reason="idle: $(printf '%s\n' "$gate_out" | sed -n 1p)"
		echo "idle: no agent started"
		exit 0
		;;
	*) stop "wf gate failed" ;;
	esac
fi

stage="native assets"
# A host's cached build assets follow the trunk, so a session never tests
# behind a merged fix: each listed repository's profile names, as
# native.prepare, the commands for the hosts it has assets for. A failed
# prepare stales only the hosts it is listed under ("stale\t<host>\t<cause>"):
# the session still runs, told to skip them.
prepared=$(dist/wf native -machine "$machine" -prepare) || stop "wf native -prepare failed"
printf '%s\n' "$prepared"
stale=$(printf '%s\n' "$prepared" | awk -F '\t' '$1 == "stale" { printf "%s%s: %s", sep, $2, $3; sep = "; " }')
tell=""
[ -z "$stale" ] || tell=" Stale hosts (native.prepare failed): $stale. Take none of their steps this run."
[ -z "$leftover" ] || tell="$tell Leftovers: $leftover."

command -v claude >/dev/null || stop "claude is not on PATH"
stage="settings"
# The session's permissions: the shared native/settings.native.json with the
# machine's own native/machines/<machine>.json, if any, applied by wf.
settings="$state/settings.native.json"
dist/wf native -machine "$machine" -settings >"$settings" || stop "wf native -settings failed"
stage="auth"
key=""
api_key
stage="claude"
rc=0
session_started=1
# Only the session carries BW_NATIVE_SESSION, so the sweep finds what it left;
# only claude gets the key, as an assignment on its command, never exported.
prompt="Invoke the native skill with the arguments \"unattended $machine\" and follow it exactly. Worker session id: $session.$tell"
if [ -n "$key" ]; then
	ANTHROPIC_API_KEY="$key" BW_NATIVE_SESSION="$session" claude -p "$prompt" \
		--settings "$settings" --permission-mode acceptEdits \
		--max-turns "${BW_MAX_TURNS:-400}" || rc=$?
else
	BW_NATIVE_SESSION="$session" claude -p "$prompt" \
		--settings "$settings" --permission-mode acceptEdits \
		--max-turns "${BW_MAX_TURNS:-400}" || rc=$?
fi
unset key
echo "claude exited $rc"
stage="finish check"
check_finished
reason="claude exited $rc"
if [ $rc -eq 0 ] && [ -z "$unfinished_why" ]; then
	outcome=worked
else
	outcome=failed
	[ -z "$unfinished_why" ] || reason="session ended unfinished: $unfinished_why; $reason"
	[ $rc -ne 0 ] || rc=1
fi
echo "$reason"
[ -z "$stale" ] || reason="$reason; stale hosts: $stale"

# Leave the checkout on main and each clone on its trunk, clean, whatever
# the session did.
stage="cleanup"
git switch -q -f main && git reset -q --hard origin/main
reset_clones
exit $rc
