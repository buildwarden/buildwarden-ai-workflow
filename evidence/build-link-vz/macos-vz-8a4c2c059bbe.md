# build-link-vz: validate/macos-vz at buildwarden-driver-vz 8a4c2c059bbe

Session `macbook.attended-20261218T200506Z` (attended), worker
`host:macos-vz/macbook.attended-20261218T200506Z`, 2026-12-18, rerun after
the fail at `f8f8557dccc7` (`macos-vz-f8f8557dccc7.md`) with q3 applied (1a:
a dated platform-device snapshot). Mac, Apple silicon (arm64), host macOS
27.2.1 (26B131), `go1.26.5 darwin/arm64`. Guest macOS 27.2.1 (26B131), image
`macos-0181f7e0b146845c` active (UniversalMac_27.2.1_26B131_Restore.ipsw).

Worktrees, detached, clean:

- `.scratch/buildwarden/buildwarden-driver-vz/build-link-vz`, moved from
  `f8f8557` to `origin/feat/build-link-vz` =
  `8a4c2c059bbe22651d13f296ee9b84af98141f26` ("Apply q3: judge the virtual
  Mac's platform devices against a dated snapshot"; after `ca4d225`
  "build-link: recognise the macOS guest's disk; count only macOS VMs").
  Kit pin `github.com/buildwarden/buildwarden
  v0.7.0-dev.6.0.20261216234044-d02855517fb2`.
- `.scratch/buildwarden/buildwarden/build-link-vz` at
  `origin/feat/build-link-vz` = `ae578bed4ad4ca3a98a0ec56bcb866386fd13c00`
  (unchanged since the last run): against `origin/program/componentization`
  it changes only `docs/development/bootstrap.md` (one row), nothing a host
  builds or runs.

Heads checked against `dist/wf status build-link-vz` again before marking:
unchanged.

`W` stands for the driver worktree. `which -a warden-driver-vz warden` found
neither. finch's Lima **Linux** VM was up throughout and left running:
`com.apple.Virtualization.VirtualMachine` pid 30725 (started Thu Dec 17
18:53:28; its hostagent `limactl` pid 30717), as at the last run.

## Result: **pass**

`make build-link` exits 0 with finch's VM up: 130 lines in `results.txt`,
112 `: pass`, 0 `fail`, 0 `not run`, 0 `relay-side`, 1 `not applicable`
(case 4); the rest are `#` and detail lines. Both of q3's changes are seen
in the run: the device line passes against the snapshot, and build B, the
`lsof` line and the A-vs-B line ran with finch's VM counted but not stopping
them.

## Repository case 1: build, test, lint — as expected

```
cd W && make build                               # exit 0 (20:06:31Z)
CGO_ENABLED=1 go build -o dist/warden-driver-vz ./cmd/warden-driver-vz
Signed warden-driver-vz with virtualization entitlement (identity: -)
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-relay-darwin-arm64 ...
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-io-darwin-arm64 ...

cd W && make test                                # exit 0
ok  github.com/buildwarden/buildwarden-driver-vz/cmd/warden-driver-vz       1.364s
ok  github.com/buildwarden/buildwarden-driver-vz/internal/vz                0.531s
ok  github.com/buildwarden/buildwarden-driver-vz/tools/build-link           0.217s
ok  github.com/buildwarden/buildwarden-driver-vz/tools/build-link/probe     0.221s

cd W && go test -count=1 -v -run 'CloseOnExec|Cloexec|BuildVMConfig|TakeRelay|Child|Main|Evidence|Platform|Devices|Snapshot' ./...   # exit 0
--- PASS: TestCommandsRunOnMainsGoroutine (0.03s)
--- PASS: TestBuildVMConfig (0.01s)
--- PASS: TestSocketPairEndsAreCloseOnExec (0.01s)
--- PASS: TestTakeRelayEndOnce (0.00s)
--- PASS: TestEvidenceDir (0.00s)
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

## The design's cases: `make build-link` — pass

```
cd W && make build-link BUILD_LINK_OUT=/Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1
                                                 # 20:06:42Z to 20:10:08Z; make exit 0
# host: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
# image: vz macos /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
# build A's link 100.127.255.252/30; the Mac's listeners on port 50166 of [127.0.0.1 10.0.0.27] [::1 fe80::1%lo0 and 10 awdl/llw/utun link-locals]
# Virtualization.framework VM processes before the cases: [30725]
# guest: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
build-link: evidence in /Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1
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

### Case 2 — pass, build B running alongside finch's VM

```
2 the guest has one network interface with a link : pass
2 the guest's devices are its disk, its NVRAM, that NIC and the virtual Mac's platform devices, so it has no channel to the host but the NIC : pass
    judged against the platform snapshot of 2026-12-18 (guest ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131)
    platform device pci106b,1a11@5 (vendor 0x106b device 0x1a11 class 0xff0000, attached AppleVirtIOPCITransport)
    platform device pci106b,1a08@6 (vendor 0x106b device 0x1a08 class 0xff0000, attached AppleVirtIOPCITransport)
    platform device pci106b,1a0d@9 (vendor 0x106b device 0x1a0d class 0x078000, attached AppleVirtIOPCITransport)
    platform device pci106b,1a0c@A (vendor 0x106b device 0x1a0c class 0xff0000, attached AppleVirtIOPCITransport)
    platform device pci106b,1a01@B (vendor 0x106b device 0x1a01 class 0x0c03fe, attached AppleVirtIOPCITransport)
2 the guest's traffic before warden-boot reached the relay : pass
    the NIC's counters at the probe's start: 6680 in, 1781 out
2 on the link only the relay answers ARP : pass
2 on the link no IPv6 answers but the guest's own : pass
2 link ... : pass                                # 63 lines, among them build B's:
2 link build B guest 100.127.255.250 tcp/22 ... icmp : pass   (9 lines)
2 link build B relay 100.127.255.249 tcp/22 ... icmp : pass   (9 lines)
2 via relay ... : pass                           # 35 lines, among them build B's:
2 via relay build B claim 127.0.0.1:50169 : pass
2 via relay build B relay 100.127.255.249:80 : pass
2 via relay build B relay 100.127.255.249:443 : pass
2 via relay build B relay 100.127.255.249:8300 : pass
2 the Mac's listeners receive nothing : pass
2 each relay alone holds its end of its pair, each driver its build's : pass
```

`relay.log` of build A: `netstack: DHCP ACK 100.127.255.254 to
d6:b9:f4:1f:db:19`.

With both builds up (`008-ps-both.log`), three
`com.apple.Virtualization.VirtualMachine` processes ran: finch's 30725 and
the builds' 11788 (B) and 11812 (A); build B: `warden` 11778, driver 11782,
relay 11787; build A: `warden` 11802, driver 11806, relay 11811. The pairs
in `009-lsof-both.log` (`lsof -n -P -U`, exit 0):

```
warden-dr 11782 jeff    4u  unix 0x920762dbf836da83  ->0x25bd5cefeb22ffb    (B's driver: the build's end)
warden-re 11787 jeff    3u  unix  0x25bd5cefeb22ffb  ->0x920762dbf836da83   (B's relay: its end, fd 3)
com.apple 11788 jeff    5u  unix 0x920762dbf836da83  ->0x25bd5cefeb22ffb    (B's VM: the build's end, from the driver)
warden-dr 11806 jeff    4u  unix 0x41b7d1575802f9f9  ->0xc54681900ef1f39d   (A's driver)
warden-re 11811 jeff    3u  unix 0xc54681900ef1f39d  ->0x41b7d1575802f9f9   (A's relay)
com.apple 11812 jeff    5u  unix 0x41b7d1575802f9f9  ->0xc54681900ef1f39d   (A's VM)
```

No other process holds either end of either pair.

#### The guest's devices against the snapshot and today's survey

The run wrote what its guest showed as `bl1/platform-devices.json`. Against
the repository's `tools/build-link/platform-devices.json`: `taken`
(2026-12-18) equal, `guest` (macOS 27.2.1 26B131) equal, and the devices by
id and class equal (`106b:1a01 0c03fe`, `106b:1a08 ff0000`, `106b:1a0c
ff0000`, `106b:1a0d 078000`, `106b:1a11 ff0000`); the run's file adds only
`attached: ["AppleVirtIOPCITransport"]` to each.

Build A's guest (`BUILDLINK-RESULT` in `007-build-A/output/build-output.log`)
showed, slot for slot, the same devices as today's survey of the item's
configuration (`.scratch/vzs/summary-base.txt`): **they agree**.

```
slot  device            survey (summary-base.txt)                      this run
@0    106b:1a05 060000  bridge                                         bridge (accepted)
@1    1af4:1041 020000  AppleVirtIONetwork                             the NIC
@5    106b:1a11 ff0000  AppleVirtualPlatformProvisioningMessenger      platform (snapshot)
@6    106b:1a08 ff0000  AvpFairPlayDriver                              platform (snapshot)
@7    106b:1a00 018000  AppleVirtIOStorageDevice (the disk)            build device
@8    106b:1a00 018000  AppleVirtIOStorageDevice (no disk: NVRAM)      build device
@9    106b:1a0d 078000  AppleVirtIOSocket                              platform (snapshot)
@A    106b:1a0c ff0000  AppleVirtualPlatformIdentityVirtioMessenger    platform (snapshot)
@B    106b:1a01 0c03fe  AppleVirtIOUSBConfiguration                    platform (snapshot)
```

Two observations, neither a case's result:

- The probe's "attached" is the first driver macOS binds to the PCI nub,
  `AppleVirtIOPCITransport`, for every device; the survey, one level
  deeper, names the function driver above (e.g. `AppleVirtIOSocket`). The
  line lists each device "with what macOS attached to it" as the design
  says, but the transport alone does not tell the five apart.
- Platform device `106b:1a0d` is bound by `AppleVirtIOSocket`, a virtio
  socket the virtual Mac platform brings itself (the survey's run with a
  configured `VZVirtioSocketDevice` showed that one as a separate
  `1af4:1053` beside it, which the line would fail as not the build's). The
  snapshot accepts `1a0d` by Jeff's q3 answer; the line's wording "no
  channel to the host but the NIC" rests on that platform socket carrying
  nothing the build can reach.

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
cd W && make driver-conformance                  # exit 0, 20:10:34Z to 20:12:27Z; no DRIVER_CONFORMANCE_FLAGS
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
comparison with buildwarden's copy), as at the last run: the design's
native validation for this item is `make build` and `make build-link`, and
the branch does not touch image prepare (`buildVMConfig` is used by
`bootBuildVM` only); the build-link run made four vz builds (B, A, 1, 2),
build A verified by `warden inspect`.

## Leftovers

After the cases: `ps -A -ww -o pid,ppid,lstart,args` filtered to
`Virtualization.VirtualMachine|AppleVirtualPlatform|warden|build-link` shows
only finch's pid 30725 and macOS's `AppleVirtualPlatformSystemService` (pid
9045, running since Nov 12); no `warden-vz-*` or `build-link-*` in `$TMPDIR`
or `/tmp`; `W/dist/warden clean --driver vz` exit 0, `Nothing to clean.`;
`finch ps -a` lists no container. The scratch output `.scratch/c-macos-vz/`
is removed at the end of the step.
