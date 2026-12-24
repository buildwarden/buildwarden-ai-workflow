# minimal-vm-hyperv: validate/windows-hyperv at buildwarden-relay 3241358abef0

Machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300, Git Bash), session
`windows-desktop.attended-20261224T212554Z`, worker `host:windows-hyperv/windows-desktop.attended-20261224T212554Z`, run unattended on the coordinator's
request (Jeff not at the machine), 2026-12-24 21:47-21:55Z.

## Result: fail at case 1 (adoption)

The disk boots, reads the seed and starts the relay; the unchanged driver's claim is
refused by the new relay: `invalid claim: upstream_ca_certs is required`. The design
says the round fails here with what was seen, and that a fix beyond this disk is a
driver change, outside the brief, for Jeff. Cases 2 to 5 were not run.

## Set-up

- buildwarden/buildwarden-relay `feat/minimal-vm-hyperv` at
  3241358abef055815c5a573a4cbb8334eb7da9d8: worktree
  `.scratch/buildwarden/buildwarden-relay/minimal-vm-hyperv`, detached at the remote
  branch after `git fetch origin`, clean (nothing built in it: the disk is CI's).
- buildwarden/buildwarden-driver-hyperv at its trunk's head,
  `origin/program/componentization` = a02db45cdbc2a90d5416a80ef653de83ff157a9b: worktree
  `.scratch/buildwarden/buildwarden-driver-hyperv/minimal-vm-hyperv`, detached, clean. Kit
  pin `go list -m github.com/buildwarden/buildwarden` = `v0.7.0-dev.7`.
  `make test` exit 0 (14 s), `make build` exit 0, `make warden` exit 0, `make
  conformance` exit 0, `make relay-disk` exit 0: `installed dist/hyperv-relay-boot.vhdx
  (core=v0.7.0-dev.7 recipe=72a1a140a9baeaf6f7903660081ae11e5c1284218779e2e8847f13c9cc4d5a43)`,
  sha256 653f413fa33ff7a0..., stamp `WARDEN_LINK_CHANNEL=2`.
- **The service**: the installed `BuildWardenHyperVService`, RUNNING; `request ping`:
  `{"version":3,"ok":true,"service_version":"dev"}`. Record `.dev\hyperv-service-installed`:
  `a02db45cdbc2a90d5416a80ef653de83ff157a9b d3b7124ef4e90274dae12a8be507e5dc91cf2b80c1b12b4a5cbc62cb6df55943`
  = `Get-FileHash "$env:ProgramFiles\BuildWarden\warden-hyperv-service.exe"`. It is current:
  its sources at a02db45 are the trunk's head. It was built and installed by Jeff today
  (13:21-13:24 PT) in **another clone**, `C:\Users\jeff\buildwarden\.dev\checkouts\buildwarden\buildwarden-driver-hyperv`
  (detached at a02db45, clean but an untracked `.entire/`), because the steps he was given
  named `C:\Users\jeff\buildwarden` as the loop checkout's root; it is
  `C:\Users\jeff\buildwarden-loop`. So the installed file matches that clone's `dist`, not
  the loop clone's or this worktree's (`dist\warden-hyperv-service.exe` here: 5324800 bytes,
  a different path, so other bytes). The change does not touch the service (relay only).
  The older `WardenHyperV` service (`%LOCALAPPDATA%\warden\service\warden.exe hyperv service
  run`, Running) is installed too; it was left alone and did not take part.
- **Disk B**: CI's `appliance-x86_64-hyperv` of run 51667755929 (`ci`, pull_request, success,
  headSha 3241358abef055815c5a573a4cbb8334eb7da9d8), `gh run download 51667755929 -R
  buildwarden/buildwarden-relay -n appliance-x86_64-hyperv` into `.scratch/mvh/ci`. Checked
  against its `manifest.json` (sha256 and size): `initramfs` OK, `BOOTX64.EFI` (`uki`, cmdline
  `console=ttyS0 quiet warden.keys=seed`, systemd-efistub 262.2-r0) OK, `appliance.vhdx`
  (`disk`, vhdx-fixed, 79691776 bytes, sha256 1818b15a338e022d...) OK; `vmlinuz` is inside the
  UKI and not shipped alone. Alpine 3.25.0, linux-virt 7.3.7-1-virt.
- `.scratch/mvh/A`: `warden.exe`, `warden-driver-hyperv.exe` (copies of the worktree's dist),
  the driver's own `hyperv-relay-boot.vhdx` and its `.link-channel` and `.source` stamps.
  `.scratch/mvh/B`: the same two binaries, `appliance.vhdx` as `hyperv-relay-boot.vhdx`, and
  `hyperv-relay-boot.link-channel` = `WARDEN_LINK_CHANNEL=2` (byte-identical to A's).
  `B\warden.exe driver list`: `hyperv  ...\.scratch\mvh\B\warden-driver-hyperv.exe  beside warden`.
- Network: `--network warden-dev`, the durable network the host has (NAT `warden-dev-nat`
  192.168.250.0/24). See "Case 2" for the service's NAT.
- The console: `pipelog.exe` (below, verbatim) opens each `\\.\pipe\warden-relay-<id>` as it
  appears and writes every line with the host's UTC time at which it was read.

## Case 1: adoption through B - fails

In `.scratch/mvh/c1`: `B\warden.exe build --driver hyperv --network warden-dev -o out
C:\Users\jeff\buildwarden-loop\.scratch\mvh\one\build.ps1`, **exit 1**:

```
warden: build FAILED
[warden] ERROR: claiming relay: relaycfg: claim rejected: HTTP 400: invalid claim: upstream_ca_certs is required: a non-empty list of PEM bundles, or null for no upstream TLS
```

The relay's console (build 1bet387w), host UTC | line:

```
2026-12-24T21:50:28.254Z | [pipelog] opened warden-relay-1bet387w
2026-12-24T21:50:29.132Z | init: keys from the relay seed: warden.seed warden.net warden.nat_ip warden.nat_prefix warden.nat_gw warden.claim_token
2026-12-24T21:50:29.133Z | init: build-if=eth0 up, with no address: the claim's build_link gives it
2026-12-24T21:50:29.135Z | init: nat-if=eth1 192.168.250.2 (static)
2026-12-24T21:50:29.136Z | init: firewall: nf_tables
2026-12-24T21:50:29.137Z | init: firewall set
2026-12-24T21:50:29.148Z | init: nat-if=eth1 announced to its gateway 192.168.250.1
2026-12-24T21:50:29.151Z | 2026-12-24T21:50:29.149Z INFO relay dev started: mode vm, claim address 192.168.250.2:8301, build interface eth0
2026-12-24T21:50:29.656Z | 2026-12-24T21:50:29.652Z WARN claim request refused: 400 invalid claim: upstream_ca_certs is required: a non-empty list of PEM bundles, or null for no upstream TLS
2026-12-24T21:50:30.248Z | [pipelog] closed: read \\.\pipe\warden-relay-1bet387w: No process is on the other end of the pipe.
```

What it shows:

- The disk itself works: `init: keys from the relay seed:` with the six keys
  (`warden.seed warden.net warden.nat_ip warden.nat_prefix warden.nat_gw warden.claim_token`),
  the build interface up without an address, the NAT interface 192.168.250.2 static and
  announced, the firewall set, and the relay started 0.9 s after the pipe opened.
- The relay's own clock is right (case 3's check, on this one build): its line
  `21:50:29.149Z` came through the pipe at `21:50:29.151Z`, 2 ms apart, and its refusal
  `21:50:29.652Z` at `21:50:29.656Z`.
- The claim reached it 0.5 s after it started and was refused: the unchanged driver's
  claim has no `upstream_ca_certs`. The driver's kit, `v0.7.0-dev.7`, declares it
  `UpstreamCACerts []string` with the tag `json:"upstream_ca_certs,omitempty"` (`relaycfg/relaycfg.go:133`), so a
  claim with no upstream roots leaves the key out; the new relay requires it, as a
  non-empty list or `null`. (The container driver, at kit 84a20562, sends 177 roots, and the Rust relay takes its
  claims: evidence/container-rust-relay/container-any-5df62a26901a.md.)
  Making the Hyper-V driver's claim carry the key is a driver change (its kit pin, or
  what it sends), outside this item's brief: Jeff's, as the design says.
- No VM, build switch or helper process was left: `Get-VM` only `podman-machine-default`
  (Off); switches `warden-dev-0`, `warden-dev-1`, `warden-dev-nat` and the host's own.

### For contrast: the same build through A - passes

In `.scratch/mvh/c1a`: `A\warden.exe build --driver hyperv --network warden-dev -o out
...\one\build.ps1`, exit 0 (95 s): `one-line build`, `warden: build SUCCEEDED (output: out)`.
Its console's relay lines:

```
2026-12-24T21:51:11.618Z | init: ready; relay awaiting claim on :8301
2026-12-24T21:51:11.619Z | 2026/12/24 13:51:10 relay: awaiting claim on 0.0.0.0:8301
2026-12-24T21:52:03.486Z | 2026/12/24 13:52:02 relay: build-if eth0 100.127.255.253/30 from the claim; DHCP offers 100.127.255.254
```

(The driver's own Go relay logs local time, 13:51:10 PT against the pipe's 21:51:11.6Z, 1 s
behind; and its claim came 52 s after `awaiting claim`, the known claim wait.)

## Cases 2 to 5 - not run

They need a claim that the new relay takes. Case 2 also asks for the service's own NAT:
this host has `warden-dev-nat`, and a host has one NAT, so the service cannot make
`buildwarden-hyperv-service-nat` without Jeff removing `warden-dev-nat` from an elevated
shell (and setting it up again after), as the build-link-hyperv round did. A later round
needs that step from Jeff, or the design's case 2 on `--network warden-dev` instead.

## The round's own files, verbatim

`.scratch/mvh/one/build.ps1`:

```powershell
Write-Output "one-line build"
```

`.scratch/mvh/tools/pipelog/main.go` (`go.mod`: `module pipelog`, `go 1.24`; built with `go build -o pipelog.exe .`;
run as `pipelog.exe -out <dir>` before a build, stopped by `touch <dir>/stop`):

```go
// pipelog reads every \\.\pipe\warden-relay-<id> that appears, and writes
// each line it gives, prefixed with the host's UTC time at which it was read,
// to <out>\<id>.console. It runs until the file <out>\stop exists.
// Validation helper for minimal-vm-hyperv's windows-hyperv round.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func main() {
	out := flag.String("out", ".", "directory for the console logs")
	flag.Parse()
	seen := map[string]bool{}
	var wg sync.WaitGroup
	for {
		if _, err := os.Stat(filepath.Join(*out, "stop")); err == nil {
			break
		}
		ents, _ := os.ReadDir(`\\.\pipe\`)
		for _, e := range ents {
			n := e.Name()
			if !strings.HasPrefix(n, "warden-relay-") || seen[n] {
				continue
			}
			f, err := os.OpenFile(`\\.\pipe\`+n, os.O_RDWR, 0)
			if err != nil {
				continue // not yet listening; try again
			}
			seen[n] = true
			wg.Add(1)
			go func(n string, f *os.File) {
				defer wg.Done()
				defer f.Close()
				lf, _ := os.Create(filepath.Join(*out, strings.TrimPrefix(n, "warden-relay-")+".console"))
				defer lf.Close()
				fmt.Fprintf(lf, "%s | [pipelog] opened %s\n", time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), n)
				r := bufio.NewReader(f)
				for {
					line, err := r.ReadString('\n')
					if len(line) > 0 {
						fmt.Fprintf(lf, "%s | %s\n", time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), strings.TrimRight(line, "\r\n"))
					}
					if err != nil {
						fmt.Fprintf(lf, "%s | [pipelog] closed: %v\n", time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), err)
						return
					}
				}
			}(n, f)
		}
		time.Sleep(20 * time.Millisecond)
	}
	wg.Wait()
}
```
