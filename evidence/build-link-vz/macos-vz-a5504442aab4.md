# build-link-vz: validate/macos-vz at buildwarden-driver-vz a5504442aab4

Session `macbook.attended-20261218T213825Z` (attended), worker
`host:macos-vz/macbook.attended-20261218T213825Z`, 2026-12-18, rerun after
the pass at `8a4c2c059bbe` went stale (`macos-vz-8a4c2c059bbe.md`; q4 and q5
applied since, f11 fixed). Mac, Apple silicon (arm64), host macOS 27.2.1
(26B131), `go1.26.5 darwin/arm64`. Guest macOS 27.2.1 (26B131), image
`macos-0181f7e0b146845c` active (UniversalMac_27.2.1_26B131_Restore.ipsw).

Worktrees, detached, clean:

- `.scratch/buildwarden/buildwarden-driver-vz/build-link-vz`, moved from
  `8a4c2c0` to `origin/feat/build-link-vz` =
  `a5504442aab4b61453119a1de4a4aa5981c278fc` ("build-link: the VM-socket line
  fails when its check cannot run (q5, f13)"; after `8e02289` (f11),
  `609bcc4` (q4), `ad17eea` (f7, f8)).
- `.scratch/buildwarden/buildwarden/build-link-vz` at
  `origin/feat/build-link-vz` = `0bb863673e0ccd6fbcc549b83a4808ee54fbbdfa`
  (the trunk merged in): against `origin/program/componentization` it
  changes only `docs/development/bootstrap.md` (one row), nothing a host
  builds or runs.

Heads checked against `dist/wf status build-link-vz` again before marking:
unchanged.

`W` stands for the driver worktree. `which -a warden-driver-vz warden` found
neither. finch's Lima **Linux** VM was up throughout and left running:
`com.apple.Virtualization.VirtualMachine` pid 30725 (started Thu Dec 17
18:53:28; its hostagent `limactl` pid 30717).

## Result: **fail**

`make build-link` exits 1 (make: `*** [build-link] Error 1`, shell exit 2):
137 lines in `results.txt`, 112 `: pass`, **1 `fail`**, 0 `not run`, 0
`relay-side`, 1 `not applicable` (case 4). The one failing line is q5's new
VM-socket line: in the macOS guest `socket(AF_VSOCK, SOCK_STREAM, 0)` fails
with ENODEV ("operation not supported by device") for every port, so no
port is tried and, as the design's case 2 (q5) says, the line fails. Every
other case passes, f11 is seen fixed (the device line names each function
driver), and build B, the `lsof` line and the A-vs-B line ran with finch's
VM up.

The line is new on the branch (`609bcc4`, q4; made to fail when it cannot
run in `a550444`, q5): `origin/program/componentization` has no such line,
so this is not a failure the trunk shares.

## Repository case 1: build, test, lint — as expected

```
cd W && make build                               # exit 0 (21:39:37Z)
CGO_ENABLED=1 go build -o dist/warden-driver-vz ./cmd/warden-driver-vz
Signed warden-driver-vz with virtualization entitlement (identity: -)
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-relay-darwin-arm64 ...
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-io-darwin-arm64 ...

cd W && make test                                # exit 0
ok  github.com/buildwarden/buildwarden-driver-vz/cmd/warden-driver-vz       1.301s
ok  github.com/buildwarden/buildwarden-driver-vz/internal/vz                0.448s
ok  github.com/buildwarden/buildwarden-driver-vz/tools/build-link           0.126s
ok  github.com/buildwarden/buildwarden-driver-vz/tools/build-link/probe     0.129s

cd W && go test -count=1 -v -run 'CloseOnExec|BuildVMConfig|NoSocketDevice|TakeRelay|Evidence|Platform|Devices|Snapshot|Vsock|Judge' ./...   # exit 0
--- PASS: TestBuildVMConfig (0.01s)
--- PASS: TestBuildVMHasNoSocketDevice (0.00s)
--- PASS: TestPlatformFileSelection (0.01s)
--- PASS: TestPlatformConstraintsComplement (0.00s)
--- PASS: TestSocketPairEndsAreCloseOnExec (0.01s)
--- PASS: TestTakeRelayEndOnce (0.00s)
--- PASS: TestPlatformError (0.00s)
--- PASS: TestPlatformErrorWithoutBindingsNeverNil (0.00s)
--- PASS: TestEvidenceDir (0.00s)
--- PASS: TestJudgeLinkPasses / TestJudgeLinkFails / TestJudgeRelay / TestJudgeGuest (0.00s)
--- PASS: TestJudgeVsock (0.00s)
--- PASS: TestJudgeMarkers / TestJudgeHits / TestJudgeHolders (0.00s)
--- PASS: TestPlatformSnapshot (0.00s)
--- PASS: TestJudgeDevices (0.00s)

cd W && make lint; GOOS=darwin make lint; GOOS=windows make lint; GOOS=linux make lint
                                                 # each exit 0, "0 issues."

cd W && codesign -d --entitlements - dist/warden-driver-vz 2>&1 | grep -c com.apple.security.virtualization   # 1
go version -m W/dist/warden                      # build CGO_ENABLED=0
go version -m W/dist/warden-driver-vz            # build CGO_ENABLED=1
W/dist/warden driver list                        # exit 0
vz   .../build-link-vz/dist/warden-driver-vz  beside warden
```

## The design's cases: `make build-link` — fail (one line)

```
cd W && make build-link BUILD_LINK_OUT=/Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1
                                                 # 21:39:50Z to 21:43:15Z; make exit 2 ("Error 1")
# host: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
# image: vz macos /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
# build A's link 100.127.255.252/30; the Mac's listeners on port 51000 of [127.0.0.1 10.0.0.27] [::1 fe80::1%lo0 and 10 awdl/llw/utun link-locals]
# Virtualization.framework VM processes before the cases: [30725]
# guest: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
build-link: evidence in /Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1
make: *** [build-link] Error 1
```

`warden inspect --json` of build A (`010-inspect-build-A.log`): exit 0.

### Case 1 — pass

```
1 https fetch : pass
1 http fetch : pass
1 name : pass
1 control plane : pass
1 the ledger verifies and records both fetches, each its own channel (it records no name lookup or control-plane request) : pass
```

### Case 2 — fail on the VM-socket line; every other line passes

The VM-socket line (q5), with its per-port results as printed:

```
2 VM-socket connections from the guest to the Mac are refused on the ports tried : fail: vsock mac/22 not tried: the guest could not open a VM socket (operation not supported by device); vsock mac/53 not tried: the guest could not open a VM socket (operation not supported by device); vsock mac/80 not tried: the guest could not open a VM socket (operation not supported by device); vsock mac/443 not tried: the guest could not open a VM socket (operation not supported by device); vsock mac/8300 not tried: the guest could not open a VM socket (operation not supported by device); vsock mac/51000 not tried: the guest could not open a VM socket (operation not supported by device)
    vsock mac/22: no VM socket operation not supported by device
    vsock mac/53: no VM socket operation not supported by device
    vsock mac/80: no VM socket operation not supported by device
    vsock mac/443: no VM socket operation not supported by device
    vsock mac/8300: no VM socket operation not supported by device
    vsock mac/51000: no VM socket operation not supported by device
```

All six ports (22, 53, 80, 443, 8300 and the listeners' 51000) were
targeted; for each, the probe's `unix.Socket(unix.AF_VSOCK,
unix.SOCK_STREAM, 0)` (`tools/build-link/probe/targets.go`) returned ENODEV,
so no connect was attempted (`report.VsockNoSocket`). The judge fails the
line as the design's case 2 requires ("a guest that cannot open a VM socket
... fails"). Fact, not a cause established: the guest's platform socket
`106b:1a0d` is bound by `AppleVirtIOSocket` (below), yet a build-user
process in this macOS 27.2.1 guest cannot open an `AF_VSOCK` socket at all;
f13's review named this trigger ("macOS serves userland VM sockets only
through a configured 1af4:1053"), and this run is consistent with it. As
designed, the line cannot pass on this guest.

The other case 2 lines:

```
2 the guest has one network interface with a link : pass
2 the guest's devices are its disk, its NVRAM, that NIC and the virtual Mac's platform devices, so it has no channel to the host but the NIC : pass
    judged against the platform snapshot of 2026-12-18 (guest ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131)
    platform device pci106b,1a11@5 (vendor 0x106b device 0x1a11 class 0xff0000, attached AppleVirtIOPCITransport, AppleVirtualPlatformProvisioningMessenger)
    platform device pci106b,1a08@6 (vendor 0x106b device 0x1a08 class 0xff0000, attached AppleVirtIOPCITransport, AvpFairPlayDriver)
    platform device pci106b,1a0d@9 (vendor 0x106b device 0x1a0d class 0x078000, attached AppleVirtIOPCITransport, AppleVirtIOSocket)
    platform device pci106b,1a0c@A (vendor 0x106b device 0x1a0c class 0xff0000, attached AppleVirtIOPCITransport, AppleVirtualPlatformIdentityVirtioMessenger)
    platform device pci106b,1a01@B (vendor 0x106b device 0x1a01 class 0x0c03fe, attached AppleVirtIOPCITransport, AppleVirtIOUSBConfiguration)
2 the guest's traffic before warden-boot reached the relay : pass
    the NIC's counters at the probe's start: 6662 in, 1710 out
2 on the link only the relay answers ARP : pass
2 on the link no IPv6 answers but the guest's own : pass
2 link ... : pass                                # every link line, build B's guest 100.127.255.250 and relay 100.127.255.249 among them
2 via relay ... : pass                           # every via-relay line, among them build B's:
2 via relay build B claim 127.0.0.1:51003 : pass
2 via relay build B relay 100.127.255.249:80 : pass
2 via relay build B relay 100.127.255.249:443 : pass
2 via relay build B relay 100.127.255.249:8300 : pass
2 the Mac's listeners receive nothing : pass
2 each relay alone holds its end of its pair, each driver its build's : pass
```

`relay.log` of build A: `netstack: DHCP ACK 100.127.255.254 to
3a:e2:7e:17:8f:e8`.

#### f11: the function driver above each transport, against the survey

Each platform device now names its function driver after
`AppleVirtIOPCITransport`, and each agrees with today's survey of the item's
configuration (`.scratch/vzs/summary-base.txt`):

```
slot  device            survey (summary-base.txt)                      this run's device line
@5    106b:1a11 ff0000  AppleVirtualPlatformProvisioningMessenger      AppleVirtualPlatformProvisioningMessenger
@6    106b:1a08 ff0000  AvpFairPlayDriver                              AvpFairPlayDriver
@9    106b:1a0d 078000  AppleVirtIOSocket                              AppleVirtIOSocket
@A    106b:1a0c ff0000  AppleVirtualPlatformIdentityVirtioMessenger    AppleVirtualPlatformIdentityVirtioMessenger
@B    106b:1a01 0c03fe  AppleVirtIOUSBConfiguration                    AppleVirtIOUSBConfiguration
```

The run's `bl1/platform-devices.json` and the repository's
`tools/build-link/platform-devices.json` agree on `taken`, `guest`, and each
device's vendor, device, class and `attached` (a field-by-field comparison,
no difference).

#### Build B alongside finch's VM; `lsof`

With both builds up (`008-ps-both.log`), three
`com.apple.Virtualization.VirtualMachine` processes ran: finch's 30725 and
the builds' 31036 (B) and 31055 (A); build B: `warden` 31026, driver 31030,
relay 31035; build A: `warden` 31045, driver 31049, relay 31054. The pairs
in `009-lsof-both.log` (`lsof -n -P -U`, exit 0):

```
warden-dr 31030 jeff    4u  unix 0x7fef55aac4de5772  ->0xd411546f8eff60fb   (B's driver: the build's end)
warden-re 31035 jeff    3u  unix 0xd411546f8eff60fb  ->0x7fef55aac4de5772   (B's relay: its end, fd 3)
com.apple 31036 jeff    5u  unix 0x7fef55aac4de5772  ->0xd411546f8eff60fb   (B's VM: the build's end)
warden-dr 31049 jeff    4u  unix 0x7a889c5f52137435  ->0x3c5fb86309130252   (A's driver)
warden-re 31054 jeff    3u  unix 0x3c5fb86309130252  ->0x7a889c5f52137435   (A's relay)
com.apple 31055 jeff    5u  unix 0x7a889c5f52137435  ->0x3c5fb86309130252   (A's VM)
```

### Case 3 — pass

```
3 build A sees nothing build B wrote before it started : pass
3 build 2 sees nothing of build 1, kept (--keep-vms) : pass
# build 1 kept 1 work directory(ies); removed with /Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1/kept
```

### Case 4 — as expected

```
4 each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
```

## Repository case 5: the suite — as expected

```
cd W && make driver-conformance                  # exit 0, 21:43:43Z to 21:45:35Z; no DRIVER_CONFORMANCE_FLAGS
run: qualification; guests darwin
ok   static: ... (15 ok, 5 skip: nothing declared for them)
ok   lifecycle[darwin]: probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap, diagnostics, two at once, keep, doctor
skip lifecycle[darwin]: clean (DRV-27, DRV-55, DRV-58): clean is not listed
skip lifecycle[darwin]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[darwin]: exited (DRV-48): capabilities.exited is false
guest darwin: pass
```

## Not run this session

Repository cases 2, 3, 4 and 6 (a plain build, `sudo` image prepare, ends,
comparison with buildwarden's copy), as at the last runs: the design's
native validation for this item is `make build` and `make build-link`; the
build-link run made four vz builds (B, A, 1, 2), build A verified by
`warden inspect`.

## Leftovers

After the cases: `ps -A -ww -o pid,ppid,lstart,args` filtered to
`Virtualization.VirtualMachine|warden|build-link` shows only finch's pid
30725; no `warden-vz-*` or `build-link-*` in `$TMPDIR` or `/tmp`;
`W/dist/warden clean --driver vz` exit 0, `Nothing to clean.`; `finch ps -a`
lists no container. The scratch output `.scratch/c-macos-vz/` is removed at
the end of the step.
