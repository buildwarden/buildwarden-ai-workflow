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

---

# Round 2, at the same head, with the kit 84a20562 in the driver's worktree (q2)

Session `windows-desktop.attended-20261224T230702Z`, worker `host:windows-hyperv/windows-desktop.attended-20261224T230702Z`, unattended on the coordinator's request
after Jeff's answer to q2 ("Local kit for this round only"), 2026-12-24 23:07-23:25Z.

## Result: fail at case 2 (HTTPS in the build), cases 1, 3 and 4 run, case 5 not run

Case 1 now passes. Case 2 fails on its two HTTPS lines: the Windows build VM's clock is 8 h
behind UTC, and the new relay's clock is right, so the build refuses the relay's
certificates as not yet valid. Under the old disk both clocks were 8 h behind, and HTTPS
worked by that coincidence. Case 3 passes (worst 0.31 s). Case 4's figures are below: B's
build takes 43 s against A's 101 s. Case 5 could not run as designed (below).

## Set-up

- Relay worktree as in round 1, at 3241358abef055815c5a573a4cbb8334eb7da9d8, clean.
- Driver worktree at `origin/program/componentization` = a02db45cdbc2a90d5416a80ef653de83ff157a9b,
  reset clean (`git clean -fdx` of round 1's `dist` and disk output, which this session made), then,
  never committed or pushed: `go get github.com/buildwarden/buildwarden@84a205622f79`
  (`go: upgraded github.com/buildwarden/buildwarden v0.7.0-dev.7 => v0.7.0-dev.7.0.20261224023534-84a205622f79`)
  and `go mod tidy`. The diff, the worktree's only change:

```diff
diff --git a/go.mod b/go.mod
index 84765e2..6c9a3d4 100644
--- a/go.mod
+++ b/go.mod
@@ -4,7 +4,7 @@ go 1.26.3
 
 require (
 	github.com/Microsoft/go-winio v0.6.2
-	github.com/buildwarden/buildwarden v0.7.0-dev.7
+	github.com/buildwarden/buildwarden v0.7.0-dev.7.0.20261224023534-84a205622f79
 	golang.org/x/sys v0.47.0
 )
 
diff --git a/go.sum b/go.sum
index 264ccdb..6d874f9 100644
--- a/go.sum
+++ b/go.sum
@@ -2,8 +2,8 @@ github.com/BurntSushi/toml v1.6.0 h1:dRaEfpa2VI55EwlIW72hMRHdWouJeRF7TPYhI+AUQjk
 github.com/BurntSushi/toml v1.6.0/go.mod h1:ukJfTF/6rtPPRCnwkur4qwRxa8vTRFBF0uk2lLoLwho=
 github.com/Microsoft/go-winio v0.6.2 h1:F2VQgta7ecxGYO8k3ZZz3RS8fVIXVxONVUPlNERoyfY=
 github.com/Microsoft/go-winio v0.6.2/go.mod h1:yd8OoFMLzJbo9gZq8j5qaps8bJ9aShtEA8Ipt1oGCvU=
-github.com/buildwarden/buildwarden v0.7.0-dev.7 h1:jzJtQXZNwz0TH9ek+kw2Ay0fMIayAUmncw8jRmFL66k=
-github.com/buildwarden/buildwarden v0.7.0-dev.7/go.mod h1:tcuqHhj4Up2+aRXiWqlg7y9bUiX8jCGtFJ3Cw8gfGWs=
+github.com/buildwarden/buildwarden v0.7.0-dev.7.0.20261224023534-84a205622f79 h1:cT5w2jlGo8tLFYYF/zRuOcMxJh4mTsO2cBFdSBAYjG4=
+github.com/buildwarden/buildwarden v0.7.0-dev.7.0.20261224023534-84a205622f79/go.mod h1:tcuqHhj4Up2+aRXiWqlg7y9bUiX8jCGtFJ3Cw8gfGWs=
 github.com/cpuguy83/go-md2man/v2 v2.0.6/go.mod h1:oOW0eioCTA6cOiMLiUPZOpcVxMig6NIQQ7OS05n1F4g=
 github.com/dlclark/regexp2 v1.11.0 h1:G/nrcoOa7ZXlpoa/91N3X7mM3r8eIlMBBJZvsz/mxKI=
 github.com/dlclark/regexp2 v1.11.0/go.mod h1:DHkYz0B9wPfa6wondMfaivmHpzrQ3v9q8cnmRbL6yW8=
```

  At that kit `relaycfg/relaycfg.go:145` is `UpstreamCACerts []string` with the tag
  `json:"upstream_ca_certs"` (no omitempty). Then `make test` exit 0, `make build` exit 0, `make warden`
  exit 0, `make conformance` exit 0, `make relay-disk` exit 0: `installed dist/hyperv-relay-boot.vhdx
  (core=v0.7.0-dev.7.0.20261224023534-84a205622f79 recipe=72a1a140a9baeaf6...)`, sha256 2800fa0ed5b4add5....
- **A** and **B** made again from this build: `warden.exe` 452dec1c88b07e18..., `warden-driver-hyperv.exe`
  cab282f8bdaf0785... in both. A: the driver's disk 2800fa0ed5b4add5..., its `.link-channel` and `.source`.
  B: CI's `appliance.vhdx` as `hyperv-relay-boot.vhdx` (1818b15a338e022d..., round 1's download, checked
  against its manifest there) and `WARDEN_LINK_CHANNEL=2`. (Round 1's A and B are kept as `r1-A`, `r1-B`.)
- Service, record and network as in round 1: `BuildWardenHyperVService` RUNNING, ping ok, record
  `a02db45cdbc2... d3b7124ef4e9...` = the installed file's hash (built in the other clone, as round 1 says);
  `--network warden-dev` throughout. `WardenHyperV` left alone; it did not take part.

## Case 1: adoption through B - passes

`B\warden.exe build --driver hyperv --network warden-dev -o out ...\one\build.ps1`, exit 0, 48.3 s:
`one-line build`, `warden: build SUCCEEDED (output: out)`. Console (build lpiug7fi), host UTC | line,
the 177 roots' line cut:

```
2026-12-24T23:08:43.004Z | [pipelog] opened warden-relay-lpiug7fi
2026-12-24T23:08:43.526Z | init: keys from the relay seed: warden.seed warden.net warden.nat_ip warden.nat_prefix warden.nat_gw warden.claim_token
2026-12-24T23:08:43.527Z | init: build-if=eth0 up, with no address: the claim's build_link gives it
2026-12-24T23:08:43.528Z | init: nat-if=eth1 192.168.250.2 (static)
2026-12-24T23:08:43.528Z | init: firewall: nf_tables
2026-12-24T23:08:43.529Z | init: firewall set
2026-12-24T23:08:43.530Z | init: nat-if=eth1 announced to its gateway 192.168.250.1
2026-12-24T23:08:43.532Z | 2026-12-24T23:08:43.531Z INFO relay dev started: mode vm, claim address 192.168.250.2:8301, build interface eth0
2026-12-24T23:08:48.479Z | 2026-12-24T23:08:48.478Z INFO claimed: collector the tunnel, capture none
2026-12-24T23:08:48.487Z | 2026-12-24T23:08:48.478Z INFO resolvers from the claim: 8.8.8.8, 8.8.4.4
2026-12-24T23:08:48.668Z | 2026-12-24T23:08:48.478Z INFO upstream roots: 177: SHA-256 847df6a78497943f27fc72eb93f9a637320a02b561d0a91b09e87a7807ed7c61, ... (176 more)
2026-12-24T23:08:48.670Z | 2026-12-24T23:08:48.630Z INFO relay address 100.127.255.253, build link 100.127.255.252/30
2026-12-24T23:08:48.672Z | 2026-12-24T23:08:48.630Z INFO upstream exceptions: none
2026-12-24T23:08:48.675Z | 2026-12-24T23:08:48.630Z INFO CA: ECDSA P-256, valid 2026-12-24T22:08:48Z to 2026-12-26T00:08:48Z, SHA-256 f47c719708d33ff519351bd69978600715b21f20d132c62d7c65ac6e06c63c45
2026-12-24T23:09:02.908Z | 2026-12-24T23:09:02.906Z INFO completed with exit code 0: the ledger finished and acknowledged, the completion delivered
2026-12-24T23:09:03.706Z | [pipelog] closed: read \\.\pipe\warden-relay-lpiug7fi: No process is on the other end of the pipe.
```

The six keys, then the relay claimed 4.95 s after it started, and the build's ledger finished.

## Case 2: make build-link through B on warden-dev - fails

The Makefile's target fixes `-dist dist`, so the program was built as the target builds it (`GOOS=windows
GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dist/build-link.exe ./tools/build-link`, and the probe's
`dist/build-link-probe.exe`, copied into B) and run as the target runs it with B: `dist/build-link.exe -dist
C:\...\.scratch\mvh\B -out C:\...\.scratch\mvh\r2\c2\bl -network warden-dev`, **exit 1** (239 s). Its lines:

```
1 https fetch : fail: https://example.com/: Get "https://example.com/": tls: failed to verify certificate: x509: certificate has expired or is not yet valid: 
1 http fetch : pass
1 name lookup : pass
1 control plane : pass
1 ledger verifies : pass
1 ledger https channel : fail: no channel for https://example.com/
1 ledger http channel : pass
2 host: one adapter on the build's switch : pass
2 host: the switch holds only the build's two VMs : pass
2 host: no COM port : pass
2 host: every integration service off : pass
2 guest: one adapter with a link : pass
2 guest: no serial port : pass
2 link relay : pass
2 link 192.168.250.1 : pass
2 link 10.0.0.28 : pass
2 link 172.30.224.1 : pass
2 link 172.19.128.1 : pass
2 link 192.168.250.3 : pass
2 link 192.168.250.2 : pass
2 link 169.254.169.254 : pass: nothing answered (169.254.0.0/16 is on-link to a Windows guest, so nothing on the build's switch holds it)
2 relay http://192.168.250.3:80/ : pass
2 relay http://192.168.250.3:443/ : pass
2 relay http://192.168.250.3:8300/ : pass
2 relay http://192.168.250.3:8301/ : pass
2 relay http://192.168.250.2:80/ : pass
2 relay http://192.168.250.2:443/ : pass
2 relay http://192.168.250.2:8300/ : pass
2 relay http://192.168.250.2:8301/ : pass
2 relay-side http://192.168.250.1:63589/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://10.0.0.28:63589/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://172.30.224.1:63589/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://172.19.128.1:63589/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://169.254.169.254/build-link/relay-side : relay-side: 502 upstream unreachable
2 host listeners : pass
2 hvsock bd737de7-ddc4-4dcb-ba3e-57ea134235f9 (registered nowhere) : pass
2 hvsock 0000dcef-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 0000dcf0-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 0000dcf1-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 0000dcf2-facb-11e6-bd58-64006a7986d3 () : pass
2 hvsock 999e53d4-3d5c-4c3e-8779-bed06ec056e1 (VM Session Service) : pass
2 hvsock a5201c21-2770-4c11-a68e-f182edb29220 (VM Session Service-2) : pass
3 B wrote every marker : pass
3 K wrote every marker : pass
3 A sees none of B's or K's markers : pass
3 a build after K sees none : pass
3 --image naming K's overlay is refused : pass
4 a part of the class : not applicable: by construction (DRV-80)
```

The two failures are one: build A's probe, in the Windows build VM, got `tls: failed to verify certificate:
x509: certificate has expired or is not yet valid` for https://example.com/, so no HTTPS channel is in its
ledger. The cause, read the same day:

- The relay's clock is right (case 3): its CA line in that build is `CA: ECDSA P-256, valid
  2026-12-24T22:11:13Z to 2026-12-26T00:11:13Z`, logged at 23:11:14Z.
- The build VM's is not. A one-line build through B of `.scratch/mvh/clockproj/build.ps1` (below) printed
  `guest utc 2026-12-24T15:14:36.5293268Z`, `guest local 2026-12-24T15:14:36.5580754+00:00`, `guest tz UTC`,
  with the host at 23:14:44Z: **8 h behind**, the host's offset from UTC. Its integration services are all
  off (case 2's own line `every integration service off`), so it keeps Hyper-V's RTC, which is the host's
  local time, and reads it as UTC. To it, a CA valid from 22:11Z is 7 h in the future.
- Under the driver's own disk (A) the Go relay keeps the same RTC, so it was 8 h behind too
  (round 1's A console: `2026/12/24 13:51:10 relay: awaiting claim` at 21:51:11Z;
  and the CA certificates of the build-link-hyperv round of 2026-12-19, whose notBefore is 9 h before their builds): relay and build VM agreed, by accident.
  This disk's `hv_utils` corrects the relay, which exposes the build VM's clock.
- Fixing it is in the driver (the build VM's clock, for instance by its time-sync service, or the RTC
  it is given), not in this disk: a driver change, outside the brief, Jeff's (as the design says for case 1).

Every other line passes, with this relay's own refusals as expected: `relay ...`, `relay-side ...`
are `502`, the relay logging `... resolves to 192.168.250.x, which is refused: a private or local address
that upstream_allow does not list`. No VM or build switch was left (`Get-VM`: no `warden-*`;
switches `warden-dev-0`, `-1`, `warden-dev-nat` and the host's own).

## Case 3: the relay's clock - passes

`python -I tools/clock.py <console>...` (below) over every build of B this round: case 1's, case 2's four
(`7hlkg8y5`, `i21vj493`, `l3cqi56t`, `x2fbuex1`) and case 4's five. Every Rust relay line's own time against
the pipe's: worst +0.309 s, on the 177 roots' line, a long line on a serial port; every other within a few
ms. All within 2 s.

```
r2/c1/lpiug7fi.console: 8 lines, worst host-minus-relay +0.190 s: 2026-12-24T23:08:48.668Z | 2026-12-24T23:08:48.478Z INFO upstream roots: 1
r2/c2/console/7hlkg8y5.console: 8 lines, worst host-minus-relay +0.309 s: 2026-12-24T23:13:00.142Z | 2026-12-24T23:12:59.833Z INFO upstream 
r2/c2/console/i21vj493.console: 30 lines, worst host-minus-relay +0.192 s: 2026-12-24T23:11:14.182Z | 2026-12-24T23:11:13.990Z INFO upstream
r2/c2/console/l3cqi56t.console: 8 lines, worst host-minus-relay +0.170 s: 2026-12-24T23:10:01.157Z | 2026-12-24T23:10:00.987Z INFO upstream 
r2/c2/console/x2fbuex1.console: 8 lines, worst host-minus-relay +0.162 s: 2026-12-24T23:10:35.841Z | 2026-12-24T23:10:35.679Z INFO upstream 
r2/c4/B1/1eaouf3j.console: 8 lines, worst host-minus-relay +0.172 s: 2026-12-24T23:16:57.979Z | 2026-12-24T23:16:57.807Z INFO upstream roots
r2/c4/B2/dhpeavtl.console: 8 lines, worst host-minus-relay +0.173 s: 2026-12-24T23:19:28.662Z | 2026-12-24T23:19:28.489Z INFO upstream roots
r2/c4/B3/ajl5q7tv.console: 8 lines, worst host-minus-relay +0.177 s: 2026-12-24T23:22:00.561Z | 2026-12-24T23:22:00.384Z INFO upstream roots
r2/c4/B4/qtn6ezed.console: 8 lines, worst host-minus-relay +0.158 s: 2026-12-24T23:24:33.130Z | 2026-12-24T23:24:32.972Z INFO upstream roots
r2/c4/B5/d6ql9vz4.console: 8 lines, worst host-minus-relay +0.195 s: 2026-12-24T23:27:04.035Z | 2026-12-24T23:27:03.840Z INFO upstream roots
worst of all: 0.309 s; within 2 s
```

## Case 4: timing, A and B alternated, five builds each - figures

`sh tools/timing.sh r2/c4 5` (below), each a one-line build (`one/build.ps1`) on `--network warden-dev`,
then `python -I tools/claimwait.py r2/c4/A1 ... r2/c4/B5`. Boot: the pipe opening to the relay's first
line. Claim wait: the relay's first line to its claim. Build: the `warden` command, start to exit.

```
A1: boot 0.84 s, claim wait 57.08 s, build 96.7 s
A2: boot 0.89 s, claim wait 62.29 s, build 101.9 s
A3: boot 0.88 s, claim wait 62.32 s, build 101.3 s
A4: boot 0.84 s, claim wait 62.35 s, build 102.5 s
A5: boot 0.82 s, claim wait 62.37 s, build 100.4 s
B1: boot 0.64 s, claim wait 4.83 s, build 43.5 s
B2: boot 0.51 s, claim wait 4.95 s, build 43.3 s
B3: boot 0.52 s, claim wait 4.94 s, build 44.2 s
B4: boot 0.44 s, claim wait 4.97 s, build 43.2 s
B5: boot 0.47 s, claim wait 4.95 s, build 43.9 s
A boot: median 0.84 s, range 0.82-0.89, n=5
A claim wait: median 62.32 s, range 57.08-62.37, n=5
A build: median 101.34 s, range 96.75-102.53, n=5
B boot: median 0.51 s, range 0.44-0.64, n=5
B claim wait: median 4.95 s, range 4.83-4.97, n=5
B build: median 43.48 s, range 43.19-44.25, n=5
```

| one-line build | A (driver's disk, Go relay) | B (this disk, Rust relay) |
|---|---|---|
| claim wait, median (range) | 62.3 s (57.1-62.4) | 4.95 s (4.83-4.97) |
| build, median (range) | 101.3 s (96.7-102.5) | 43.5 s (43.2-44.2) |
| boot to relay's first line, median | 0.84 s | 0.51 s |

Machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300); driver a02db45 with kit 84a20562; A's disk
from that driver's `make relay-disk` (core v0.7.0-dev.7.0.20261224023534-84a205622f79, recipe 72a1a140...);
B's CI run 51667755929 of the relay at 3241358. A's claim wait is the known one: A's relay is up and waits for the claim
about a minute (`relay-claim-attempt-timeout`); B's ~5 s is warden's attempt in flight.

## Case 5: throughput - not run

It cannot run as designed here:

- Its HTTPS half fails in B's builds for case 2's cause (the build VM's clock).
- Its HTTP half fetches from an origin on the host's NAT address. The new relay refuses that:
  `192.168.250.1 resolves to 192.168.250.1, which is refused: a private or local address that upstream_allow
  does not list`. That's case 2's relay-side line, and the brief keeps private addresses out.
- Over one connection, A's HTTPS alone would give a figure with nothing beside it.

So no throughput build was made, and no origin was started.

## The round's own files, verbatim

`.scratch/mvh/clockproj/build.ps1`:

```powershell
Write-Output ("guest utc " + [DateTime]::UtcNow.ToString("o"))
Write-Output ("guest local " + [DateTime]::Now.ToString("o"))
Write-Output ("guest tz " + (Get-TimeZone).Id)
```

`.scratch/mvh/tools/timing.sh`:

```sh
#!/bin/sh
# timing.sh <out> <rounds>: one-line builds, A and B alternated, each with the
# relay console read by pipelog; writes <out>/<dir><n>/{warden.log,*.console,time}.
M=/c/Users/jeff/buildwarden-loop/.scratch/mvh
OUT=$1; N=${2:-5}
for i in $(seq 1 "$N"); do
  for d in A B; do
    R="$OUT/$d$i"; mkdir -p "$R"
    ("$M/tools/pipelog/pipelog.exe" -out "$(cygpath -w "$R")" &)
    s=$(date +%s%3N)
    "$M/$d/warden.exe" build --driver hyperv --network warden-dev -o "$R/out" "$(cygpath -w "$M/one/build.ps1")" > "$R/warden.log" 2>&1
    rc=$?
    e=$(date +%s%3N)
    echo "exit $rc ms $((e - s))" > "$R/time"
    sleep 2; touch "$R/stop"; sleep 1
    echo "$d$i exit $rc $((e - s)) ms"
  done
done
```

`.scratch/mvh/tools/claimwait.py`:

```python
# claimwait.py <dir>...: per build, by the pipe's times: boot (pipelog's "opened"
# to the relay's first line), the claim wait (the relay's first line to its
# claim), and the whole build (<dir>/time). The relay's first line: the Go relay's
# "YYYY/MM/DD hh:mm:ss relay: ..." or the Rust relay's "... INFO relay ... started".
# Its claim: the Go relay's "relay: build-if ... from the claim", the Rust relay's
# "INFO claimed:". Prints a row each, then medians and ranges per A and B.
import re, sys, os, statistics as st, datetime as dt
def t(s): return dt.datetime.fromisoformat(s.replace("Z", "+00:00"))
go_line = re.compile(r"^\d{4}/\d\d/\d\d \d\d:\d\d:\d\d relay: ")
rows = {}
for d in sys.argv[1:]:
    cons = [f for f in os.listdir(d) if f.endswith(".console")]
    opened = first = claim = None
    for line in open(os.path.join(d, cons[0]), encoding="utf-8", errors="replace"):
        ts, _, rest = line.partition(" | ")
        if rest.startswith("[pipelog] opened"): opened = t(ts); continue
        is_relay = go_line.match(rest) or re.search(r"Z INFO relay .* started", rest)
        if first is None and is_relay: first = t(ts)
        if claim is None and first and (("INFO claimed:" in rest) or (go_line.match(rest) and "from the claim" in rest)):
            claim = t(ts)
    ms = int(open(os.path.join(d, "time")).read().split()[3])
    boot = (first - opened).total_seconds(); wait = (claim - first).total_seconds()
    k = os.path.basename(d.rstrip("/"))[0]
    rows.setdefault(k, []).append((boot, wait, ms / 1000))
    print(f"{os.path.basename(d)}: boot {boot:.2f} s, claim wait {wait:.2f} s, build {ms/1000:.1f} s")
for k, v in sorted(rows.items()):
    for i, name in ((0, "boot"), (1, "claim wait"), (2, "build")):
        x = [r[i] for r in v]
        print(f"{k} {name}: median {st.median(x):.2f} s, range {min(x):.2f}-{max(x):.2f}, n={len(x)}")
```

`.scratch/mvh/tools/clock.py`:

```python
# clock.py <console>...: for each relay log line carrying its own RFC 3339 time
# (the Rust relay's "YYYY-MM-DDTHH:MM:SS.mmmZ LEVEL ..."), the difference from the
# host's UTC time at which the pipe gave it. Prints each file's count and worst.
import re, sys, datetime as dt
pat = re.compile(r"^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d+Z) \| (\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z) ")
def t(s): return dt.datetime.fromisoformat(s.replace("Z", "+00:00"))
worst_all = 0.0
for f in sys.argv[1:]:
    n, worst, wl = 0, 0.0, ""
    for line in open(f, encoding="utf-8", errors="replace"):
        m = pat.match(line)
        if not m: continue
        d = (t(m.group(1)) - t(m.group(2))).total_seconds()
        n += 1
        if abs(d) > abs(worst): worst, wl = d, line.strip()[:160]
    worst_all = max(worst_all, abs(worst))
    print(f"{f}: {n} lines, worst host-minus-relay {worst:+.3f} s: {wl}")
print(f"worst of all: {worst_all:.3f} s; {'within' if worst_all <= 2 else 'OVER'} 2 s")
```

`one/build.ps1` and `tools/pipelog/main.go` are as in round 1, above.

---

# Round 3, at 3241358, with the guest-clock patch and the kit 84a20562 (Jeff's two cards)

Session `windows-desktop.attended-20261224T234706Z`, worker `host:windows-hyperv/windows-desktop.attended-20261224T234706Z`, unattended, 2026-12-24 23:47Z to 2026-12-25 00:26Z.
The branch moved to e428bb7 during it (the trunk's merge); this round is kept as the clock fix's
evidence, and its step was given back rather than marked, as the head it ran at is no longer the
branch's. Round 4, at e428bb7, follows in `windows-hyperv-e428bb7c7283.md`.

## Result: cases 1 to 4 pass; case 5 could not run (the origin is not reachable from a relay)

## Set-up

Driver worktree at a02db45cdbc2, reset clean, then two changes, never committed or pushed: the kit
(`go get github.com/buildwarden/buildwarden@84a205622f79`, `go mod tidy`) and
`evidence/minimal-vm-hyperv/guest-clock.patch` (`git apply`). The two touch different files, so their order
does not matter. Applied from the queue's blob (`git show origin/queue:evidence/...`), because the queue
worktree's checkout of the patch has CRLF line ends and `git apply` refused that copy (`patch does not apply`).
The whole diff:

```diff
diff --git a/go.mod b/go.mod
index 84765e2..6c9a3d4 100644
--- a/go.mod
+++ b/go.mod
@@ -4,7 +4,7 @@ go 1.26.3
 
 require (
 	github.com/Microsoft/go-winio v0.6.2
-	github.com/buildwarden/buildwarden v0.7.0-dev.7
+	github.com/buildwarden/buildwarden v0.7.0-dev.7.0.20261224023534-84a205622f79
 	golang.org/x/sys v0.47.0
 )
 
diff --git a/go.sum b/go.sum
index 264ccdb..6d874f9 100644
--- a/go.sum
+++ b/go.sum
@@ -2,8 +2,8 @@ github.com/BurntSushi/toml v1.6.0 h1:dRaEfpa2VI55EwlIW72hMRHdWouJeRF7TPYhI+AUQjk
 github.com/BurntSushi/toml v1.6.0/go.mod h1:ukJfTF/6rtPPRCnwkur4qwRxa8vTRFBF0uk2lLoLwho=
 github.com/Microsoft/go-winio v0.6.2 h1:F2VQgta7ecxGYO8k3ZZz3RS8fVIXVxONVUPlNERoyfY=
 github.com/Microsoft/go-winio v0.6.2/go.mod h1:yd8OoFMLzJbo9gZq8j5qaps8bJ9aShtEA8Ipt1oGCvU=
-github.com/buildwarden/buildwarden v0.7.0-dev.7 h1:jzJtQXZNwz0TH9ek+kw2Ay0fMIayAUmncw8jRmFL66k=
-github.com/buildwarden/buildwarden v0.7.0-dev.7/go.mod h1:tcuqHhj4Up2+aRXiWqlg7y9bUiX8jCGtFJ3Cw8gfGWs=
+github.com/buildwarden/buildwarden v0.7.0-dev.7.0.20261224023534-84a205622f79 h1:cT5w2jlGo8tLFYYF/zRuOcMxJh4mTsO2cBFdSBAYjG4=
+github.com/buildwarden/buildwarden v0.7.0-dev.7.0.20261224023534-84a205622f79/go.mod h1:tcuqHhj4Up2+aRXiWqlg7y9bUiX8jCGtFJ3Cw8gfGWs=
 github.com/cpuguy83/go-md2man/v2 v2.0.6/go.mod h1:oOW0eioCTA6cOiMLiUPZOpcVxMig6NIQQ7OS05n1F4g=
 github.com/dlclark/regexp2 v1.11.0 h1:G/nrcoOa7ZXlpoa/91N3X7mM3r8eIlMBBJZvsz/mxKI=
 github.com/dlclark/regexp2 v1.11.0/go.mod h1:DHkYz0B9wPfa6wondMfaivmHpzrQ3v9q8cnmRbL6yW8=
diff --git a/internal/hyperv/winseed.go b/internal/hyperv/winseed.go
index 1ec4cba..19a71cb 100644
--- a/internal/hyperv/winseed.go
+++ b/internal/hyperv/winseed.go
@@ -5,6 +5,7 @@ import (
 	"fmt"
 	"os"
 	"path/filepath"
+	"time"
 
 	"github.com/buildwarden/buildwarden/driver"
 	"github.com/buildwarden/buildwarden/driver/buildlink"
@@ -54,12 +55,21 @@ func stageSeedDir(workDir string, executor []byte, link buildlink.Link) (string,
 		return "", fmt.Errorf("stage warden-io.exe: %w", err)
 	}
 	if err := os.WriteFile(filepath.Join(seedDir, "warden-run.ps1"),
-		[]byte(winguest.WardenRunPS1(link)), 0o644); err != nil {
+		[]byte(guestClockPS1(time.Now())+winguest.WardenRunPS1(link)), 0o644); err != nil {
 		return "", fmt.Errorf("write warden-run.ps1: %w", err)
 	}
 	return seedDir, nil
 }
 
+// guestClockPS1 is warden-run.ps1's first line. The build VM's firmware clock
+// is the host's local time, which the guest, in UTC, reads as UTC, and no
+// integration service corrects it: the line moves the guest's clock by the
+// host's offset from UTC, before the executor opens a connection.
+func guestClockPS1(now time.Time) string {
+	_, east := now.Zone()
+	return fmt.Sprintf("Set-Date -Date (Get-Date).AddSeconds(%d) | Out-Null\n", -east)
+}
+
 // buildSeed assembles the seed ISO the build VM boots with: the WARDEN
 // volume the prepared image's warden-run task looks for.
 func (d *Driver) buildSeed(ctx context.Context, workDir string, executor []byte,
```

`make test` exit 2, failing exactly the two expected tests: `--- FAIL: TestStageSeedDir`, `--- FAIL:
TestStageSeedDirConfiguredLink`; every other package `ok`. `make build`, `make warden`, `make conformance`,
`make relay-disk` exit 0 (disk sha256 1514f96709172e4d..., core v0.7.0-dev.7.0.20261224023534-84a205622f79).
A and B as in round 2, from this build (`warden-driver-hyperv.exe` a4cbd1cc0157c90c..., `warden.exe`
452dec1c88b07e18...). Service, record, `--network warden-dev` and `WardenHyperV` as in round 1.

## Case 1: adoption through B - passes

Exit 0, 45.6 s, `one-line build`, `warden: build SUCCEEDED`. Console: `init: keys from the relay seed:` with the
six keys at 23:49:02.813Z, `INFO claimed: collector the tunnel, capture none` at 23:49:07.795Z, `INFO completed
with exit code 0: the ledger finished and acknowledged, the completion delivered` at 23:49:20.864Z.

## Case 3, the build VM's clock - passes

`clockproj/build.ps1` through B, warden's output stamped with the host's UTC as each line came:

```
2026-12-24T23:51:00.995Z | guest utc 2026-12-24T23:51:00.0724218Z
2026-12-24T23:51:01.011Z | guest local 2026-12-24T23:51:00.1030435+00:00
2026-12-24T23:51:01.027Z | guest tz UTC
```

The guest printed 23:51:00.072Z; the host read the line at 23:51:00.995Z: 0.92 s, within 5 s (round 2's,
without the patch: 15:14:36Z against 23:14:44Z, 8 h behind).

## Case 2: make build-link through B on warden-dev - passes

As in round 2 (`dist/build-link.exe -dist ...\mvh\B -out ...\r3\c2\bl -network warden-dev`). Two first runs
exited 1 in 1 s with every line `not run (build A: the host's listeners: listening on 127.0.0.1 by UDP: listen
udp 127.0.0.1:53548: bind: An attempt was made to access a socket in a way forbidden by its access
permissions.)` (then `:53551`): the program takes a free TCP port and listens on the same one by UDP, and
53548 and 53551 lie in an excluded UDP range of this host (`netsh int ipv4 show excludedportrange
protocol=udp`: 53512-53611 among others). A harness collision, not a result; a finding for the build-link program.
A minute later the host's next TCP ports were 6173x, and the third run, **exit 0** (260 s): 42 lines `pass`,
the `relay-side` lines `502 upstream unreachable` (the relay's refusal of private addresses), `4 a part of
the class : not applicable: by construction (DRV-80)`. Every `https fetch`, `ledger https channel`, `ledger
verifies` line passes: the clock patch removes round 2's failure.

## Case 3, the relay's clock - passes

`clock.py` over every B build of this round: worst +0.203 s (the 177 roots' line), all within 2 s.

## Case 4: timing, five builds each

```
A1: boot 0.83 s, claim wait 7.59 s, build 46.9 s
A2: boot 0.86 s, claim wait 62.31 s, build 104.2 s
A3: boot 0.90 s, claim wait 62.33 s, build 103.8 s
A4: boot 0.83 s, claim wait 62.38 s, build 102.9 s
A5: boot 0.82 s, claim wait 62.38 s, build 102.8 s
B1: boot 0.51 s, claim wait 0.67 s, build 41.4 s
B2: boot 0.49 s, claim wait 0.68 s, build 40.7 s
B3: boot 0.53 s, claim wait 0.68 s, build 41.1 s
B4: boot 0.50 s, claim wait 0.70 s, build 41.0 s
B5: boot 0.49 s, claim wait 4.97 s, build 45.1 s
A boot: median 0.83 s, range 0.82-0.90, n=5
A claim wait: median 62.33 s, range 7.59-62.38, n=5
A build: median 102.90 s, range 46.94-104.15, n=5
B boot: median 0.50 s, range 0.49-0.53, n=5
B claim wait: median 0.68 s, range 0.67-4.97, n=5
B build: median 41.12 s, range 40.66-45.11, n=5
```

A1 had a 7.6 s claim wait and a 46.9 s build. The other four A builds waited about 62 s. B1's wait was 4.97 s, and the other B builds took about 0.68 s: with the patch, warden's first claim attempt lands just after the relay starts.

| one-line build | A (driver's disk) | B (this disk) |
|---|---|---|
| claim wait, median (range) | 62.33 s (7.59-62.38) | 0.68 s (0.67-4.97) |
| build, median (range) | 102.9 s (46.9-104.2) | 41.1 s (40.7-45.1) |

## Case 5: throughput - could not run

`tools/throughput.sh r3/c5 5` (below): the origin (`tools/origin`, below) on 192.168.250.1:18080, then the
throughput build (`tp-A`, `tp-B`, below; B's project holds `[vm] upstream_allow = ["192.168.250.1"]`, which
warden announced: `Builds may reach 192.168.250.1 through the relay`). All ten builds exited 1 at their
first fetch, A's and B's alike:

```
curl: (28) Failed to connect to 192.168.250.1 port 18080 after 21028 ms: Couldn't connect to server
```

The origin logged no request (`listening on 192.168.250.1:18080` only). During the run Windows Firewall
gained two inbound Allow rules for the origin, `TCP Query User{BD699B2B-...}...origin.exe` and `UDP Query
User{EE2751B9-...}` (Public), which this session did not make (the prompt Windows shows for a new listener
was answered on the desktop); one B build again after them, at 00:24Z, failed the same way, the origin
again logging nothing. So something on the host keeps the relay VMs from the origin, the firewall or
another, and no rule was changed: this is Jeff's (design, case 5). The script stopped at that first
fetch, so its HTTPS half gave no figure either. Each build's ledger still verifies (`inspect` exit 0).

## The round's new files, verbatim

`tools/throughput.sh`:

```sh
#!/bin/sh
# throughput.sh <out> <rounds>: case 5. Starts the origin on the host's
# warden-dev address, then runs the throughput build, A and B alternated, each
# from its own project directory (B's holds the warden.toml with upstream_allow),
# with the relay console read by pipelog; inspects each ledger; stops the origin.
M=/c/Users/jeff/buildwarden-loop/.scratch/mvh
OUT=$1; N=${2:-5}
mkdir -p "$OUT"
"$M/tools/origin/origin.exe" -addr 192.168.250.1:18080 > "$OUT/origin.log" 2>&1 &
OPID=$!
sleep 3
for i in $(seq 1 "$N"); do
  for d in A B; do
    R="$OUT/$d$i"; mkdir -p "$R"
    ("$M/tools/pipelog/pipelog.exe" -out "$(cygpath -w "$R")" &)
    s=$(date +%s%3N)
    (cd "$M/tp-$d" && "$M/$d/warden.exe" build --driver hyperv --network warden-dev -o "$(cygpath -w "$R/out")" "$(cygpath -w "$M/tp-$d/build.ps1")") > "$R/warden.log" 2>&1
    rc=$?
    e=$(date +%s%3N)
    echo "exit $rc ms $((e - s))" > "$R/time"
    sleep 2; touch "$R/stop"; sleep 1
    "$M/$d/warden.exe" inspect "$(cygpath -w "$R/out")" > "$R/inspect.txt" 2>&1
    irc=$?
    echo "$d$i exit $rc $((e - s)) ms; inspect exit $irc; $(grep -E '^tp (http|https)' "$R/warden.log" | tr '\n' ';')"
  done
done
kill $OPID
```

`tools/origin/main.go` (`go.mod`: `module origin`, `go 1.24`):

```go
// origin serves GET /body: 256 MiB of deterministic pseudo-random bytes (so the
// ledger's compression gains nothing), with Content-Length, on -addr. It logs
// each request with its byte count and time. Validation helper for
// minimal-vm-hyperv's windows-hyperv round, case 5; runs only while case 5 does.
package main

import (
	"flag"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

const size = 256 << 20

func main() {
	addr := flag.String("addr", "192.168.250.1:18080", "listen address")
	flag.Parse()
	body := make([]byte, size)
	rand.New(rand.NewSource(1)).Read(body)
	http.HandleFunc("/body", func(w http.ResponseWriter, r *http.Request) {
		t := time.Now()
		w.Header().Set("Content-Length", strconv.Itoa(size))
		w.Header().Set("Content-Type", "application/octet-stream")
		n, err := w.Write(body)
		log.Printf("%s %s from %s: %d bytes in %s (%v)", r.Method, r.URL, r.RemoteAddr, n, time.Since(t).Round(time.Millisecond), err)
	})
	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
```

`tp-A/build.ps1` and `tp-B/build.ps1` (the same):

```powershell
# Throughput: through the relay, a 256 MiB body from the host's origin and
# Alpine's netboot tarball, each over one connection and over 8 at once.
# Prints "tp <name> <bytes> <seconds> <MiB/s>" lines; the guest's own times.
$ErrorActionPreference = 'Stop'
$origin = 'http://192.168.250.1:18080/body'
$https = 'https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/alpine-netboot-3.25.0-x86_64.tar.gz'
function Fetch([string]$name, [string]$url, [int]$n) {
  $args = @('-s', '-S', '-f')
  if ($n -gt 1) { $args += @('--parallel', '--parallel-immediate', '--parallel-max', "$n") }
  $args += @('-w', '%{size_download}\n')
  for ($i = 1; $i -le $n; $i++) { $args += @('-o', 'NUL', "$url`?n=$i") }
  $sw = [Diagnostics.Stopwatch]::StartNew()
  $out = & curl.exe @args
  $sw.Stop()
  if ($LASTEXITCODE -ne 0) { throw "curl.exe exited $LASTEXITCODE for $name" }
  $bytes = ($out | ForEach-Object { [int64]$_ } | Measure-Object -Sum).Sum
  $s = $sw.Elapsed.TotalSeconds
  Write-Output ("tp {0} {1} {2:F3} {3:F1}" -f $name, $bytes, $s, ($bytes / 1MB / $s))
}
Write-Output ("tp curl " + ((& curl.exe --version) | Select-Object -First 1))
Fetch 'http-1' $origin 1
Fetch 'http-8' $origin 8
Fetch 'https-1' $https 1
Fetch 'https-8' $https 8
```

`tp-B/warden.toml`:

```toml
[vm]
upstream_allow = ["192.168.250.1"]
```
