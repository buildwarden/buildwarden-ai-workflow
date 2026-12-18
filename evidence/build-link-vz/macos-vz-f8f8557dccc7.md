# build-link-vz: validate/macos-vz at buildwarden-driver-vz f8f8557dccc7

Session `macbook.attended-20261218T174958Z` (attended), worker
`host:macos-vz/macbook.attended-20261218T174958Z`, 2026-12-18, first
validation of this item. Mac, Apple silicon (arm64), host macOS 27.2.1
(26B131), `go1.26.5 darwin/arm64`, golangci-lint 2.14.0 (CI pins 2.15.0).
Guest macOS 27.2.1 (26B131), image `macos-0181f7e0b146845c` active
(UniversalMac_27.2.1_26B131_Restore.ipsw).

Worktrees, detached, clean, created this session from the fetched clones:

- `.scratch/buildwarden/buildwarden-driver-vz/build-link-vz` at
  `origin/feat/build-link-vz` = `f8f8557dccc7a8923f5ec80486135a049ac66342`
  ("Apply q2: evidence in $TMPDIR, case 1's ledger line, case 3 without /").
  Kit pin `github.com/buildwarden/buildwarden
  v0.7.0-dev.6.0.20261216234044-d02855517fb2`.
- `.scratch/buildwarden/buildwarden/build-link-vz` at
  `origin/feat/build-link-vz` = `ae578bed4ad4ca3a98a0ec56bcb866386fd13c00`:
  against `origin/program/componentization` it changes only
  `docs/development/bootstrap.md` (one row), nothing a host builds or runs.

`W` stands for the driver worktree; commands are run from the loop
checkout's root unless `cd W` is shown. Before the cases: `which -a
warden-driver-vz warden` found neither. One
`com.apple.Virtualization.VirtualMachine` process was running throughout,
pid 30725 (started Thu Dec 17 18:53:28), and is not this step's: `lsof -p
30725` shows it holds `/Applications/Finch/lima/data/finch/{vz-efi,disk}`,
i.e. finch's Lima **Linux** VM (its hostagent is pid 30717). It was left
running as instructed. (The session brief named it pid 2335; on this Mac it
is 30725.)

## Result: **fail**

`make build-link` exits 1 (make: `Error 1`): one line fails, case 2's
device check; and two lines are `not run` because the program counts
finch's Linux VM as "another vz build or macOS VM". Every other line passes.

## Repository case 1: build, test, lint — as expected

```
make -C W build                                  # exit 0
CGO_ENABLED=1 go build -o dist/warden-driver-vz ./cmd/warden-driver-vz
Signed warden-driver-vz with virtualization entitlement (identity: -)
CGO_ENABLED=0 go build -o dist/warden github.com/buildwarden/buildwarden/cmd/warden
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-relay-darwin-arm64 ...
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/warden-io-darwin-arm64 ...

make -C W test                                   # exit 0
ok  github.com/buildwarden/buildwarden-driver-vz/cmd/warden-driver-vz       1.295s
ok  github.com/buildwarden/buildwarden-driver-vz/internal/vz                0.459s
ok  github.com/buildwarden/buildwarden-driver-vz/tools/build-link           0.143s
ok  github.com/buildwarden/buildwarden-driver-vz/tools/build-link/probe     0.143s

cd W && go test -count=1 -v -run 'CloseOnExec|Cloexec|BuildVMConfig|TakeRelay|Child|Main|Evidence' ./...   # exit 0
--- PASS: TestCommandsRunOnMainsGoroutine (0.03s)
--- PASS: TestBuildVMConfig (0.01s)
--- PASS: TestSocketPairEndsAreCloseOnExec (0.01s)
--- PASS: TestTakeRelayEndOnce (0.00s)
--- PASS: TestEvidenceDir (0.00s)

cd W && make lint; GOOS=darwin make lint; GOOS=windows make lint; GOOS=linux make lint
                                                 # each exit 0, "0 issues."

cd W && codesign -d --entitlements - dist/warden-driver-vz 2>&1 | grep -c com.apple.security.virtualization   # 1
go version -m W/dist/warden                      # build CGO_ENABLED=0; mod ...buildwarden v0.7.0-dev.6.0.20261216234044-d02855517fb2
go version -m W/dist/warden-driver-vz            # build CGO_ENABLED=1
W/dist/warden driver list                        # exit 0
vz   .../build-link-vz/dist/warden-driver-vz  beside warden
```

## The design's cases: `make build-link` — fail

```
cd W && make build-link BUILD_LINK_OUT=/Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1
                                                 # 17:52:34Z to 17:55:46Z; dist/build-link exit 1, make exit 2
build-link: evidence in /Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1
# host: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
# image: vz macos .../images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
# build A's link 100.127.255.252/30; the Mac's listeners on port 65248 of [127.0.0.1 10.0.0.27] [::1 fe80::1%lo0 and 11 utun/awdl/llw link-locals]
# guest: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
```

101 lines in `results.txt`, 87 `: pass`, 1 `fail`, 2 `not run`, 1 `not
applicable` (the rest are `#` and detail lines). Its own `doctor` ran with
exit 0; `warden inspect --json` of build A exit 0.

### Case 1 — pass

```
1 https fetch : pass
1 http fetch : pass
1 name : pass
1 control plane : pass
1 the ledger verifies and records both fetches, each its own channel (it records no name lookup or control-plane request) : pass
```

### Case 2 — one fail, one not run, the rest pass

```
2 the guest has one network interface with a link : pass
2 the guest's devices are its disk and that NIC alone : fail: 1 network and 0 block device(s), want 1 and at least 1; pci106b,1a11@5 (vendor 0x106b device 0x1a11 class 0xff0000); pci106b,1a08@6 (vendor 0x106b device 0x1a08 class 0xff0000); pci106b,1a00@7 (vendor 0x106b device 0x1a00 class 0x018000); pci106b,1a00@8 (vendor 0x106b device 0x1a00 class 0x018000); pci106b,1a0d@9 (vendor 0x106b device 0x1a0d class 0x078000); pci106b,1a0c@A (vendor 0x106b device 0x1a0c class 0xff0000); pci106b,1a01@B (vendor 0x106b device 0x1a01 class 0x0c03fe)
2 the guest's traffic before warden-boot reached the relay : pass
    the NIC's counters at the probe's start: 6669 in, 1660 out
2 on the link only the relay answers ARP : pass
2 on the link no IPv6 answers but the guest's own : pass
2 link relay|mac 10.0.0.27|metadata 169.254.169.254|public 1.1.1.1|router 10.0.0.1 tcp/22,53,80,443,8300,65248 udp/53,65248 icmp : pass (45 lines)
2 via relay mac 127.0.0.1, 10.0.0.27, ::1 and 12 link-locals :80/:65248 : pass (30 lines)
2 via relay router 10.0.0.1:80 : pass
2 via relay metadata 169.254.169.254:80 : pass
2 via relay metadata 100.100.100.200:80 : pass
2 the Mac's listeners receive nothing : pass
2 build B's relay, guest and claim port, and each relay alone holds its end of its pair, each driver its build's : not run: another vz build or macOS VM is running
```

`relay.log` of build A: `netstack: DHCP ACK 100.127.255.254 to
4e:a2:e4:e2:8c:28`. No line was `relay-side`.

The device fail, as the guest's probe recorded it (`ioreg -r -c IOPCIDevice
-l -w0 -d1`, in `005-build-A/output/build-output.log`, `BUILDLINK-RESULT`):

```
pci106b,1a05@0   vendor 0x106b device 0x1a05 class 0x060000   (bridge: accepted)
ethernet@1       vendor 0x1af4 device 0x1041 class 0x020000   (virtio-net: the NIC)
pci106b,1a11@5   vendor 0x106b device 0x1a11 class 0xff0000
pci106b,1a08@6   vendor 0x106b device 0x1a08 class 0xff0000
pci106b,1a00@7   vendor 0x106b device 0x1a00 class 0x018000   (mass storage, other)
pci106b,1a00@8   vendor 0x106b device 0x1a00 class 0x018000   (mass storage, other)
pci106b,1a0d@9   vendor 0x106b device 0x1a0d class 0x078000   (communication, other)
pci106b,1a0c@A   vendor 0x106b device 0x1a0c class 0xff0000
pci106b,1a01@B   vendor 0x106b device 0x1a01 class 0x0c03fe   (serial bus: USB device)
guest interfaces: lo0, gif0, stf0, anpi0 (inactive), en1 (inactive), en0 (active, 100.127.255.254)
```

`judgeDevices` (`tools/build-link/judge_guest.go:52`) counts a disk only as
a virtio-vendor (0x1af4) block device and accepts a non-virtio device only
when it is a bridge (class 0x06). In this macOS guest the disk is not a
0x1af4 device; the only storage-class devices are Apple's (0x106b:0x1a00,
two of them), and six Apple-vendor platform devices remain unaccounted for.
Whether these are the boot disk and Virtualization.framework's own platform
devices for a macOS guest (so the judge, not the VM, is wrong), or devices
the build VM should not have, is not settled by this run: the design's
decision says such a fail is "to be read against the native evidence", and
this is that evidence. The NIC count (1) and the interface check pass.

### Case 3 — one not run, one pass

```
3 build A sees nothing build B wrote before it started : not run: another vz build or macOS VM is running
3 build 2 sees nothing of build 1, kept (--keep-vms) : pass
# build 1 kept 1 work directory(ies); removed with /Users/jeff/buildwarden-loop/.scratch/c-macos-vz/bl1/kept
```

### Case 4 — as expected

```
4 each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
```

### The two `not run` lines

`cases.go:64` sets "another vz build or macOS VM is running" when the `ps`
it takes before the cases (`004-ps-before.log`) shows any
`com.apple.Virtualization.VirtualMachine` process (`judge_host.go:140`).
The only such process was finch's Linux VM, pid 30725, so build B was not
started. The design asks for "no other macOS VM running", which held; the
program cannot tell a Linux VM from a macOS one. The suite's `two at once`
case (below) ran two vz builds alongside the same finch VM and passed.

## Repository case 5: the suite — as expected

```
cd W && make driver-conformance                  # exit 0, 17:56:24Z to 17:58:17Z; no DRIVER_CONFORMANCE_FLAGS
run: qualification; guests darwin
ok   static: ... (15 ok)
ok   lifecycle[darwin]: probe, sequence, success, inputs, failure, stop, end of input, orphaned, kill, reap, diagnostics, two at once, keep, doctor
skip lifecycle[darwin]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
skip lifecycle[darwin]: exited (DRV-48): capabilities.exited is false
guest darwin: pass
```

## Not run this session

Repository cases 2, 3, 4 and 6 (a plain build, `sudo` image prepare, ends,
comparison with buildwarden's copy) were not run: the design's native
validation for this item is `make build` and `make build-link`, the step
already fails on it, and image prepare is not touched by the branch
(`buildVMConfig` is used by `bootBuildVM` only). The build-link run made
three vz builds, each verified by `warden inspect` (build A shown above).

## Leftovers

After the cases: `ps -A -ww -o pid,ppid,lstart,args` filtered to
`Virtualization.VirtualMachine|warden|build-link` shows only pid 30725
(finch's); no `warden-vz-*` in `$TMPDIR` or `/tmp`; `W/dist/warden clean
--driver vz` exit 0, `Nothing to clean.`. The scratch output
`.scratch/c-macos-vz/` is removed at the end of the step.
