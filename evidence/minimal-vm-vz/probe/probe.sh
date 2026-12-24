#!/bin/bash
# The Mac probe of minimal-vm-vz, unprivileged, on Apple silicon with the
# command line tools, go and gh. Everything it makes is in the directory it is
# given; the launchd job of `agent` is removed when it ends.
#
#   probe.sh build DIR     the runner, the driver and CI's arm64 image
#   probe.sh nat DIR       a lease from VZ's NAT, and the claim port over it
#   probe.sh pair DIR      both NICs as sockets
#   probe.sh agent DIR     `nat`, started by launchd as the scheduled runs are
#   probe.sh rebuild DIR   the driver again, with other bytes (another code hash)
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
cmd=${1:?command}
mkdir -p "${2:?directory}"
dir=$(cd "$2" && pwd)
label=com.buildwarden.minimal-vm-vz-probe
RUN=51492818752 # CI of buildwarden-relay b7975e6, program/componentization
export PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/.local/share/mise/shims:$PATH"

drive() { "$dir/drive" -vzrun "$dir/vzrun" -image "$dir/image" -net "$1"; }

case $cmd in
build)
	swiftc -O -o "$dir/vzrun" "$here/vzrun/main.swift" -framework Virtualization
	codesign -s - -f --entitlements "$here/vzrun/vzrun.entitlements" "$dir/vzrun"
	(cd "$here/drive" && GOWORK=off go build -o "$dir/drive" .)
	rm -rf "$dir/image"
	gh run download "$RUN" -R buildwarden/buildwarden-relay -n appliance-aarch64 -D "$dir/image"
	shasum -a 256 "$dir/image/manifest.json"
	sw_vers
	;;
rebuild)
	(cd "$here/drive" && GOWORK=off go build -ldflags "-buildid=probe-$(date +%s)" -o "$dir/drive" .)
	codesign -dvvv "$dir/drive" 2>&1 | grep CDHash=
	;;
nat)
	drive nat
	# A lease the server gave and the VM did not get says the reply was lost.
	echo "VZ's leases for the VM:"
	grep -B3 -A4 -i '52:54:0:62:77:2' /var/db/dhcpd_leases || echo "  none (or the file cannot be read)"
	;;
pair) drive pair ;;
agent)
	cat >"$dir/$label.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>$label</string>
<key>ProgramArguments</key><array><string>/bin/bash</string><string>$here/probe.sh</string><string>nat</string><string>$dir</string></array>
<key>RunAtLoad</key><true/>
<key>ProcessType</key><string>Background</string>
<key>StandardOutPath</key><string>$dir/agent.log</string>
<key>StandardErrorPath</key><string>$dir/agent.log</string>
</dict></plist>
PLIST
	rm -f "$dir/agent.log"
	trap 'launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true' EXIT
	launchctl bootstrap "gui/$(id -u)" "$dir/$label.plist"
	for _ in $(seq 120); do
		sleep 1
		grep -q "VZ's leases" "$dir/agent.log" 2>/dev/null && break
	done
	sleep 1
	cat "$dir/agent.log"
	;;
*) echo "unknown command $cmd" >&2; exit 2 ;;
esac
