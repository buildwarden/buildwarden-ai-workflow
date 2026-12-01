#!/usr/bin/env bash
# shellcheck disable=SC2015 # ok/warn always succeed, so A && ok || bad is safe here
# Installs, checks or removes the scheduled native session on a Mac.
#
#   native/install-macos.sh check     [machine]   # report only; builds dist/wf, changes nothing else
#   native/install-macos.sh install   [machine] [HH:MM]
#   native/install-macos.sh uninstall
#
# machine defaults to macbook (config.yaml on the queue branch); HH:MM is
# local time and defaults to 04:40, after the cloud tick. Run it from the
# dedicated checkout of the loop's repository the session will use, never
# from a working copy you edit: every run resets that checkout to origin/main.
#
# What a host needs beyond the tools below (a hypervisor, a container
# runtime, cached images) is each product repository's to say, as
# toolchain_check and native.check in its profile; wf native -check runs
# them.
set -uo pipefail

cmd="${1:-check}"
machine="${2:-macbook}"
at="${3:-04:40}"
repo="$(cd "$(dirname "$0")/.." && pwd)"
label=com.buildwarden.native-tick
plist="$HOME/Library/LaunchAgents/$label.plist"
state="$HOME/Library/Application Support/buildwarden-native"
# The wrapper's PATH (native-tick.sh): ~/.local/bin, rustup's proxies, mise, Homebrew.
export PATH="$HOME/.local/bin:/opt/homebrew/opt/rustup/bin:$HOME/.cargo/bin:$HOME/.local/share/mise/shims:/opt/homebrew/bin:/usr/local/bin:$PATH"

problems=0
ok() { printf '  ok    %s\n' "$*"; }
bad() { printf '  FAIL  %s\n' "$*"; problems=$((problems + 1)); }
warn() { printf '  warn  %s\n' "$*"; }

# api_key_check reports whether security can read the API key native-tick.sh
# gives claude, from the same keychain item, without a dialog. The value goes
# to /dev/null: reading it, not only finding the item, raises an access
# dialog now, attended, rather than at a scheduled run no one answers. A
# missing key is a warn.
key_svc="${BW_KEYCHAIN_SERVICE:-com.buildwarden.native-tick}"
key_acct="${BW_KEYCHAIN_ACCOUNT:-anthropic-api-key}"
key_fix="security add-generic-password -s $key_svc -a $key_acct -w"
api_key_missing=""
api_key_check() {
	if security find-generic-password -s "$key_svc" -a "$key_acct" -w >/dev/null 2>&1 </dev/null; then
		ok "API key in the login keychain (service $key_svc, account $key_acct)"
	else
		api_key_missing=1
		warn "no readable API key in the login keychain (service $key_svc, account $key_acct): scheduled runs stop before claude starts; add it with $key_fix"
	fi
}

# plist_env prints the plist's EnvironmentVariables entry holding the
# keychain item's names set at install time, so launchd's run reads the item
# the check read, or nothing when neither is set. They are names, not
# secrets; the key itself is never written here.
plist_env() {
	local vars="" v
	for v in BW_KEYCHAIN_SERVICE BW_KEYCHAIN_ACCOUNT; do
		[ -n "${!v:-}" ] || continue
		vars="$vars<key>$v</key><string>$(xml_escape "${!v}")</string>"
	done
	[ -z "$vars" ] || printf '  <key>EnvironmentVariables</key>\n  <dict>%s</dict>\n' "$vars"
}

xml_escape() {
	local s=${1//&/&amp;}
	s=${s//</&lt;}
	printf '%s' "${s//>/&gt;}"
}

# check_machine builds wf from this checkout and runs wf native -check on the
# queue branch as origin has it: config.yaml lists the machine, each clone it
# lists is at .dev/checkouts/<owner>/<name>, names that repository and is
# clean, and each profile's toolchain_check and the native.check of each host
# the machine serves pass. A missing clone is reported with the command for
# the owner; nothing is cloned.
check_machine() {
	local tmp
	tmp=$(mktemp -d)
	if (cd "$repo" && make build >/dev/null 2>&1) &&
		git -C "$repo" archive origin/queue 2>/dev/null | tar -x -C "$tmp"; then
		"$repo/dist/wf" -state "$tmp" -checkouts "$repo/.dev/checkouts" native -machine "$machine" -check &&
			ok "machine, clones and profiles (wf native -check)" || bad "wf native -check: see above"
	else
		bad "could not build wf (make build) or read origin/queue for the machine check"
	fi
	rm -rf "$tmp"
}

check() {
	echo "Checking $repo for machine $machine"
	[ "$(uname -s)/$(uname -m)" = Darwin/arm64 ] && ok "macOS arm64 ($(sw_vers -productVersion))" ||
		bad "not macOS arm64: $(uname -s)/$(uname -m)"
	# jq: the wrapper's check that sessions are recorded privately (FLOW-18).
	for t in git go make jq claude; do
		command -v "$t" >/dev/null && ok "$t: $(command -v "$t")" || bad "$t not on PATH"
	done
	if command -v claude >/dev/null; then
		auth=$(claude auth status 2>/dev/null)
		# Matched in the shell, not by a pipe into grep -q, which exits 141
		# under pipefail when grep stops reading early.
		logged_in='"loggedIn": *true'
		if [[ $auth =~ $logged_in ]]; then
			ok "claude is logged in"
		elif [ -n "$auth" ]; then
			bad "claude is not logged in: run 'claude' once and sign in"
		else
			warn "could not read 'claude auth status': make sure claude is logged in"
		fi
	fi
	api_key_check
	command -v entire >/dev/null &&
		ok "entire: sessions will be recorded (FLOW-18); $(entire --version 2>/dev/null | sed -n 1p)" ||
		warn "entire not installed: sessions will not be recorded (FLOW-18)"
	url=$(git -C "$repo" remote get-url origin 2>/dev/null)
	case "$url" in
	*buildwarden/buildwarden-ai-workflow.git | *buildwarden/buildwarden-ai-workflow) ok "origin is $url" ;;
	*) bad "origin is '$url', want buildwarden/buildwarden-ai-workflow" ;;
	esac
	[ -z "$(git -C "$repo" status --porcelain --untracked-files=no)" ] && ok "checkout is clean" ||
		bad "checkout has local changes; use a dedicated clone"
	# The routes by which a session runs a branch's script and pushes a branch.
	for s in native-run.sh native-push.sh; do
		[ -x "$repo/native/$s" ] && ok "$s is executable" || bad "native/$s is missing or not executable"
	done
	git -C "$repo" fetch -q origin queue && ok "can fetch origin" || bad "cannot fetch origin's queue branch"
	git -C "$repo" push --dry-run -q origin "refs/remotes/origin/queue:refs/heads/queue" 2>/dev/null &&
		ok "can push the queue branch" || bad "cannot push the queue branch (credentials?)"
	free_gb=$(df -Pk "$repo" | awk 'NR==2 {print int($4/1024/1024)}')
	[ "$free_gb" -ge 40 ] && ok "${free_gb}G free" || warn "${free_gb}G free; runs skip below 40G (BW_MIN_FREE_GB)"
	check_machine
	if [ -f "$plist" ]; then ok "installed: $plist"; else warn "not installed yet"; fi
	sched=$(pmset -g sched 2>/dev/null)
	case $(printf '%s' "$sched" | tr '[:upper:]' '[:lower:]') in
	*wake*) ok "a scheduled wake is set" ;;
	*) warn "no scheduled wake: sudo pmset repeat wakeorpoweron MTWRFSU ${wake:-04:35}:00" ;;
	esac
	[ $problems -eq 0 ] && echo "Ready." || echo "$problems problem(s)."
}

install() {
	h=${at%%:*}
	m=${at##*:}
	h=$((10#$h))
	m=$((10#$m))
	t=$(((h * 60 + m + 1435) % 1440)) # five minutes earlier
	wake=$(printf '%02d:%02d' $((t / 60)) $((t % 60)))
	check || true
	[ $problems -eq 0 ] || { echo "Fix the problems above first."; exit 1; }
	mkdir -p "$(dirname "$plist")" "$state"
	cat >"$plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$label</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/bash</string>
    <string>$repo/native/native-tick.sh</string>
    <string>$machine</string>
  </array>
  <key>StartCalendarInterval</key>
  <dict><key>Hour</key><integer>$h</integer><key>Minute</key><integer>$m</integer></dict>
  <key>StandardOutPath</key><string>$state/launchd.log</string>
  <key>StandardErrorPath</key><string>$state/launchd.log</string>
  <key>ProcessType</key><string>Background</string>
  <key>LowPriorityIO</key><false/>
$(plist_env)</dict>
</plist>
PLIST
	launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
	launchctl bootstrap "gui/$(id -u)" "$plist"
	echo "Installed $label: daily at $at for machine $machine (a missed slot runs on wake)."
	echo "Logs: $state/logs/"
	echo "To wake the Mac for it (needs your password):"
	echo "  sudo pmset repeat wakeorpoweron MTWRFSU $wake:00"
	[ -z "$api_key_missing" ] || {
		echo "Scheduled runs need the Anthropic API key in the login keychain (security prompts for it):"
		echo "  $key_fix"
	}
	echo "Try one run now: launchctl kickstart gui/$(id -u)/$label"
	echo "  or, ignoring the gate: BW_FORCE=1 $repo/native/native-tick.sh $machine"
}

# Sourced, as native_test.go does, the script runs no subcommand.
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
	case "$cmd" in
	check) check; [ $problems -eq 0 ] ;;
	install) install ;;
	uninstall)
		launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
		rm -f "$plist"
		echo "Removed $label. Logs and saved leftovers stay in $state; any pmset repeat stays until 'sudo pmset repeat cancel'."
		;;
	*) echo "usage: install-macos.sh check|install|uninstall [machine] [HH:MM]"; exit 2 ;;
	esac
fi
