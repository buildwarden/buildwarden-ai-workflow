# k3-hyperv-binary: validate/windows-hyperv, round 2 (attended)

- Host windows-hyperv on windows-desktop; session windows-desktop.attended-20261218T175936Z; Jeff at the machine for the A steps.
- Head buildwarden/buildwarden-driver-hyperv c3e22937d7551930d2484f4ee2b05fd36efbad3c (core pin v0.7.0-dev.7;
  program/componentization merged in, with hyperv-service-fewer-starts, #5).
- Why attended and a full first round: since 46525d7 the diff names go.mod, go.sum and internal/service/
  (decision 116), and decision 122's last point: the round after the reinstall is a full first round.
- Every warden command runs in the app's Terminal panel through k3\w.ps1 (each line stamped, UTC), for the
  app-virtualization reason round 1 recorded (U23). Round 1: windows-hyperv-46525d7c88ce.md.

## Preparation

1. make test exit 0 (22 s); make build exit 0; make warden exit 0. `dist\warden.exe driver list`: hyperv
   "beside warden", "shadows the driver linked into warden"; neither warden nor the driver on PATH.
2. Cold read (no restart on a later round, decision 118: the session's first Hyper-V command): doctor
   18:00:27.99 - 18:00:29.83Z, **1.84 s** (limit 20 s), exit 1 Not ready (no network named: expected).
   Rows: Network service "BuildWardenHyperVService answering, protocol 3", Guest executor "embedded,
   buildwarden v0.7.0-dev.7", Prepared base 22h21m old, grace ends 2026-12-27 19:40Z.
3. make conformance exit 0; make relay-disk exit 0 (14 s; core=v0.7.0-dev.7 recipe=72a1a140...). dist sha256:

```
5d0790be813cf40cc6e55bdc5b11ddf68e51c69ca83fd43bb2ec8e4cda585b87 driver-conformance.exe
d2a28a054a1339d2cfc1cd8d9e306b9598c5bc5a9c9d69ab73939b42f030eb3e hyperv-relay-boot.link-channel
4792fdd682f00d5a9357f38e14aac6751d799c20d0ab3f79b8578a80918ac00e hyperv-relay-boot.source
33987648e896d7619282934f9229e825af03265b8d6bdab3dbef42748feab847 hyperv-relay-boot.vhdx
75628e2296ac3142d538c4a11b931606b4275f61a69293ca808168697d4ff410 warden-driver-hyperv.exe
9e83d11efbac728314603a455d25de210fa0112a7e6668ce58d96a9f9f3874c0 warden-hyperv-service.exe
bb8bf01f15541d8c384cc8776d29751e691d9a1fa39d73075db2ca92fa15f125 warden.exe
```

4. Host record: equal to round 1's end state line by line (BuildWardenHyperVService installed, the k3
   service of 46525d7, sha256 cb7ced63...; WardenHyperV running; warden-dev-nat 192.168.250.0/24; switches
   Default Switch, warden-dev-0, warden-dev-1, warden-dev-nat, WSL; no warden VM).
5. Jeff, elevated (fs\reinstall.ps1 -Which k3), 18:04:04Z: uninstall exit 0, install exit 0, installed
   sha256 **9e83d11efbac728314603a455d25de210fa0112a7e6668ce58d96a9f9f3874c0**, built at c3e22937, Running.
   `request ping` (session): `{"version":3,"ok":true,"service_version":"dev"}`.
6. make test-live exit 0.
7. image list: base (UNPINNED) and prepared windows-server-2025-20261217T193947Z.vhdx, 22h25m old, grace
   9.1 d: no prepare due.
8. session.toml as round 1 (`[driver.hyperv] network = "warden-dev"`).

## Case 1. Timing record — pass

relay-started is read from Hyper-V-Worker 18500 for the relay VM (warden prints no line for it); service
times from event 10. `--verbose` now reaches warden (round 1's launcher dropped it).

(b) one build, zqlf6x07, exit 0 SUCCEEDED:

    18:04:38.17 start
    18:04:52.63 ensure_network ok (service took 11.694 s; was 24.625 s)
    18:04:57.88 relay VM started -> relay-started **19.7 s** (limit 60; round 1 32 s-34.9 s)
    18:06:00.91 collector: environment   (63.0 s after the relay started: see "The claim wait")
    18:06:13.81 complete exit=0
    18:06:22.63 teardown_network ok (took 7.496 s); 18:06:22.65 SUCCEEDED (complete to end 8.8 s; limits 50/60)
    warm probe: start to the first progress line 14.5 s (upper bound, the network line; limit 30)

(c) sleeping build fmwfztbo, driver (pid 14388) killed 18:06:57.60: VMs removed 18:06:59.23 (kill wait 1.6 s),
    switch 18:07:06.21 (teardown took 6.972 s), work dir 18:07:09.59, warden exit 1 at 18:07:09.61:
    **12.02 s** kill to end (limits 50/60); nothing left (VMs 0, build switches 0).

(d) two builds at once (18:07:10.25 / .25):

    z4jmqmky: ensure ok 18:07:23.76 (10.911 s), relay VM 18:07:30.43 -> **20.2 s**; environment 18:08:33.47; SUCCEEDED 18:08:55.13
    pysafssz: ensure ok 18:07:35.82 (22.693 s, queued), relay VM 18:07:41.55 -> **31.3 s**; environment 18:08:44.59; SUCCEEDED 18:09:05.76
    (round 1: 32.3 s and 57.3 s)

(e) `warden clean --driver hyperv` exit 0, "Nothing to clean."

### The claim wait (recorded; after relay-started, so judged by no limit here)

After its relay VM started, warden's first collector line came 63.0 s (b), 63.0 s and 62.8 s (d) later; in
(c) the build VM came 11.2 s after the relay. Round 1 had about 1 s alone and about 60 s two at once. By
reading core at the pin: `relaycfg.Claim` (relaycfg/relaycfg.go:375-407) retries every 250 ms but gives
each attempt `http.Client{Timeout: 60 * time.Second}`; an attempt that connects before the relay answers
waits out the whole 60 s. That fits three waits of 60 s plus a few seconds. Not proved on the wire.

## Case 2. What was built — pass

go version -m: `mod github.com/buildwarden/buildwarden v0.7.0-dev.7 h1:jzJtQXZN...`, no "=>"; `warden
--version` v0.7.0-dev.7; describe "version":"c3e2293"; git describe --always --dirty c3e2293.

## Case 3. Qualification — pass

`make conformance-qualification CONFORMANCE_CONFIG=<k3\session.toml>` from Git Bash in the Terminal panel,
18:09:26 - 18:38:38Z (29 m 12 s), **exit 0**, `guest windows: pass`. 33 ok; skipped only what the driver
does not declare: static relay shapes (DRV-71), relay keys (DRV-C13..), ext (DRV-34), lifecycle shell
(capabilities.shell false). Lifecycle ok: probe, sequence, success, inputs, failure, stop, end of input,
orphaned, kill, reap, diagnostics, **two at once**, clean, keep, exited, doctor. After it: no warden VM,
no build switch. suite sha256 5d0790be... unchanged by the target's rebuild.

## Case 4. A build through the unmodified pinned warden — pass

Build pxudfgmu (sleeps 120 s), exit 0 SUCCEEDED. During it:

    warden-relay-pxudfgmu adapters: warden-pxudfgmu ba4c9dd2-274c-4b4b-ab7f-1cb90616a346, warden-dev-nat 3f9e7635-c75f-42f8-9407-d1965b03394c
    warden-build-pxudfgmu adapter:  warden-pxudfgmu ba4c9dd2-...; SecureBoot relay Off, build On
    session's ensure_network --build-id pxudfgmu --network warden-dev: exit 0, build_switch_created false,
      build_switch_id ba4c9dd2-..., nat_switch_id 3f9e7635-... (equal to each adapter's SwitchId)
    relay.vhdx in the work directory: parent ...\k3-hyperv-binary\dist\hyperv-relay-boot.vhdx (U17)
    seed\warden-io.exe 030457193e927182... = internal\hyperv\executor\warden-io-windows-amd64.exe

`warden inspect`: exit 0, vm-disk-chain/v1 payload verified, all 7 signatures valid, all channels closed.
The prepared layer's `prepared_by` is `warden 46525d7`: the driver that prepared it in round 1 (the store
stays between rounds, decision 115), not this round's c3e2293. Event 10 for pxudfgmu: the build's
ensure_network (10.077 s), the session's (8.716 s, "found: the switch"), one teardown_network (6.793 s).
After: no switch warden-pxudfgmu; warden-dev-nat unchanged.

## Case 5. The relay disk — pass

Disk renamed away: doctor `Relay boot disk ... BLOCKED: not beside the driver (<dist>)` with the make-disk
fix, exit 1; a build refused, "the relay boot disk hyperv-relay-boot.vhdx is not beside the driver", no
VM, no switch. Stamp `WARDEN_LINK_CHANNEL=1`: refused, "holds link channel 1; this driver needs 2".
Stamp deleted: refused, "has no link-channel stamp (<its path>)". `make-disk.sh --force` exit 0 (11.3 s)
restored disk and stamp (=2); then `--check` exit 0 "current" (0.2 s), `--tools` exit 0 (0.2 s), `make
relay-disk` exit 0 "relay boot disk is current" (0.2 s). (The session's first attempt at the make-disk
steps ran inside a PowerShell function named MD, which PowerShell's `md` alias shadowed: they made empty
directories and ran nothing; they were removed and the steps run directly, as above.)
Recorded: the forced rebuild's disk differs byte-wise (sha256 f2a7a6d6... against 33987648... from
preparation 3, same core and recipe): the VHDX is not reproducible bit for bit. Cases 6-8 used f2a7a6d6.

## Case 6. Network configured or not — pass

None configured: refused in the probe, "this host already has the NAT warden-dev-nat, and no durable
network is configured", no event 10, Get-VMSwitch and Get-NetNat unchanged, no VM. The key in a config file
(session.toml): build ydh7r2io SUCCEEDED. `--network nonesuch`: refused, "the durable network nonesuch has
no NAT nonesuch-nat", fix "run warden setup --driver hyperv --network nonesuch from an elevated shell";
the service was asked once (one event 10) and nothing was created.

## Case 7. Name rule — pass

`Warden_Dev` to build, doctor and setup (session, not elevated): one text from all three, "the durable
network name "Warden_Dev" is not one the Hyper-V network service takes (1 to 32 lowercase letters, digits
and inner hyphens; not warden-<8 characters> and not buildwarden-hyperv-service)", each exit 1; no event 10;
switches and NATs equal before and after.

## Case 8. The store and its key — FAIL

Passed parts: index.json under %LOCALAPPDATA%\buildwarden\hyperv\images; `image list` the base and the
prepared line (grace 9.0 d); `image verify` exit 0, both layers ok (hashing 10.9 GiB and 2.2 GiB, 12 s);
cache_dir an empty scratch store: doctor `Image cache ... <scratch> ([driver.hyperv] cache_dir)`,
`Prepared base ... none`, `image list` "No prepared images." exit 0; cache_dir "relative/store": refused,
"is not an absolute path"; WARDEN_HYPERV_CACHE_DIR set to another folder: list and doctor unchanged
("(default)"), the folder untouched; `image_min_grace = "11d"`: refused, "evaluation grace ends
2026-12-27T19:40:26Z (9.0d left, less than the 11.0d minimum)", no VM, no switch;
%LOCALAPPDATA%\warden\hyperv's listing identical before and after.

**The failing part, two prepares at once.** 18:48:03 `image prepare --driver hyperv --force` (A) began a
fresh download of the base (the force fetches again). 18:48:11, while A downloaded, a second `image
prepare --driver hyperv` (B) did not print the two "holds this host's hyperv-prepare lock" lines: it found
the base current, took the lock, and prepared windows-server-2025-20261218T184812Z.vhdx from the existing
base in VM warden-prepare-20261218t184812z (exit 0, 18:51:38, sha256:70cf1744d4d5, grace ends
2026-12-28T18:49:00Z). A finished its download at 18:51:16 and failed:

    [warden] ERROR: driver "hyperv" (...\dist\warden-driver-hyperv.exe): rename ...\images\26100.1742...en-us.vhdx.part
      ...\images\26100.1742...en-us.vhdx: Access is denied.
      This is a bug in the driver "hyperv" ... version c3e2293

Cause (read, internal/hyperv/imageprepare.go:58-75 and prepare.go:75-81): `Prepare` runs
`FetchEvalImage` first and takes `hyperv-prepare` only inside `PrepareBase`, after the fetch. So a fetch
holds no lock: a second prepare can take the lock and open the base as its VM's parent while the first
replaces that file. And `downloadVerified` (evalimage.go:413-437) writes the `.sha256` sidecar before the
rename and does not remove the `.part` when the rename fails: A left
`images\26100.1742...en-us.vhdx.part` (11686379520 bytes) and rewrote the sidecar (here to the same value,
2d175924..., the media being unchanged; with new media the sidecar would no longer match the base).

Per the design a failed case ends the round; cases 9-20 were not run; case 21 runs.

## Case 21. End state — pass, with the store's leftovers recorded

Host record compared with preparation 4: equal except the service file (now 9e83d11e..., installed in
preparation 5, which stays, decision 115) and the driver's store: index.json, layers.json and prepared\ for
B's new layer (allowed: "whose active layer may be newer (case 8's ... prepares)"), the sidecar's write
time, and **the `.part` left by A** (11.7 GB). No warden-prepare-* VM, no warden VM, no build switch, no
prepare running; warden processes: WardenHyperV's warden.exe (6864) and warden-hyperv-service.exe only.
%LOCALAPPDATA%\warden\hyperv unchanged. The `.part` is left for Jeff to decide (it is debris of the failed
prepare, inside the driver's store).

## Result

**fail** at case 8: a forced prepare's download runs outside the `hyperv-prepare` lock, so a second
prepare ran beside it and the first failed on its rename, leaving an 11.7 GB `.part`. Preparation and
cases 1-7 pass; case 21 passes; 9-20 not run. Also recorded: the claim's 60 s per-attempt wait (case 1),
the relay disk's non-reproducible bytes (case 5), `prepared_by` naming the preparing driver (case 4).
