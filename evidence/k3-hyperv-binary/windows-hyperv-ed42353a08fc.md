# k3-hyperv-binary: validate/windows-hyperv, round 3 (attended fix round)

- Host windows-hyperv on windows-desktop; session windows-desktop.attended-20261218T201548Z; Jeff at the machine for
  cases 15, 18, 19 and 20.
- Head buildwarden/buildwarden-driver-hyperv ed42353a08fc821f8ed87fdbcbf08152c5e61bc8 (core pin v0.7.0-dev.7):
  the fix of round 2's case 8 (dfe382c, ed42353: the base is fetched under the prepare lock; a failed or
  unrecordable download leaves no file; the sidecar is written last).
- Why this round: round 2 (windows-hyperv-c3e22937d755.md) failed at case 8, so cases 9 to 20 had never run.
  Decision 121's fix round (preparation, smoke, case 4, case 21, and what the fix reaches: 8 and 13) plus,
  "in doubt the case runs", every case not yet run (9 to 20). The fix's diff touches no service path
  (decision 116): the installed service stayed until case 20 reinstalled it from this head.
- Every warden command ran in the app's Terminal panel (U23); scripts under the session scratchpad k3\.

## Preparation

1. make test exit 0 (21 s); make build, make warden, make conformance, make relay-disk exit 0
   (disk current: core=v0.7.0-dev.7 recipe=72a1a140...); make test-live exit 0. `driver list`: hyperv beside
   warden. dist sha256: driver-conformance 5d0790be..., link-channel d2a28a05..., source 4792fdd6..., vhdx
   f2a7a6d6..., warden-driver-hyperv 414432eb..., warden-hyperv-service 2ef60c42..., warden bb8bf01f....
2. doctor exit 0 "ok" (service answering, protocol 3; relay disk link channel 2; executor embedded v0.7.0-dev.7);
   host record taken (r3-host-before.txt); `request ping` ok; installed service 9e83d11e (round 2's).
3. `make conformance-smoke CONFORMANCE_CONFIG=session.toml`: exit 0, `guest windows: pass`, 22 ok lines,
   20:16:58-20:31:31Z.

## Cases

- **4 (pass).** Build 6v9o1221 through dist\warden.exe: relay adapters on warden-6v9o1221 and warden-dev-nat,
  build adapter on warden-6v9o1221, Ids equal the service's answer; Secure Boot relay Off, build On; relay
  overlay's parent is dist's disk; warden-io in the work dir equals the embedded executor (03045719...);
  SUCCEEDED, inspect verifies ledger and environment; event 10: ensure 11.334 s, teardown 7.42 s; switch gone,
  NAT unchanged.
- **8 (pass; round 2's failure).** Store under %LOCALAPPDATA%\buildwarden\hyperv\images with index.json;
  image list/verify ok; cache_dir empty store, relative (refused, exit 1, "not an absolute path"), env var
  ignored, image_min_grace 11d refused with the fix; then `image prepare --force` A, and B while A downloads:
  **B refused at once** ("An image prepare holds this host's hyperv-prepare lock; nothing was prepared by
  this command", exit 0, 20:34:39Z); A downloaded 11686379520 bytes (sha256 2d175924...), activated, prepared
  windows-server-2025-20261218T203843Z, retired 20261217T193947Z, exit 0 at 20:42:02Z. **No .part left**; the
  base written 20:38:42.169, its .sha256 sidecar 20:38:42.637 (after it); no prepare VM left.
- **9 (pass).** Six builds, each killed while the driver's PowerShell start ran New-VM:
  (a) driver `taskkill /F`: relay start ended 5.7 s after, warden-relay appeared 3.2 s after the kill; build
  start ended 3.4 s after, warden-build appeared 1.3 s after. warden's own reap (after the settle) exited 1
  naming the late VM ("appeared after the build's removal"); `warden clean` removed 4 and 3 resources, exit 0;
  a second clean "Nothing to clean". (b) warden `taskkill /F`: the start ended 0.3 s after, the driver ended
  by itself 11.6 and 12.1 s after, no VM appeared in 60 s, nothing left; clean removed the build's record
  (1 resource). (c) Ctrl-C to warden's console: "creating ... was stopped: context canceled", the start ended
  1.2 s after, **no VM appeared** (U4), warden exit 130, nothing left, clean "Nothing to clean". (d) a second
  reap removed 0 every time.
- **10 (pass).** (a) Driver suspended (suspend-process.ps1 exit 0), warden killed: `warden clean` "Removing
  the build's driver, process <pid>", removed VMs, switch, work dir (6 resources), exit 0; driver gone; again
  "Nothing to clean". (b) A reap's driver killed when its Remove-VM start appeared: that clean failed (could
  not list VMs, with its fix); VMs gone, switch and work dir left; reap 2 removed them (3), exit 0; reap 3
  "Nothing to clean".
- **11 (pass).** k3-attach-<id> (`New-VM -NoVHD`) on warden-fa7880i0, then Ctrl-C: teardown "the switch
  warden-fa7880i0 still has 1 VM network adapter(s) attached and was not removed", warden exit 130 (non-zero);
  `warden clean` "Not cleaned: build fa7880i0" with the Get-VMNetworkAdapter fix, exit 1, work dir kept;
  session VM removed; clean removed switch and work dir, exit 0; again 0.
- **12 (pass, a finding).** `--keep-vms`: both VMs, switch and work dir left and listed. `make-disk.sh --force`
  during it: built, then "a build is using .../dist/hyperv-relay-boot.vhdx; run again when no build is
  running", exit 1, disk unchanged (U20 settled: the move fails while a VM has the disk open). `warden
  clean` removed VMs, switch and work dir with Removing lines, exit 0; again 0. Diskless
  warden-build-/warden-relay-961dxo05 with no state file: removed, exit 0. Driver `clean` called directly
  with cache true and a scratch cache_dir holding a copied index.json: exit 0, "Removing the cache ...",
  result `{"removed":1}`, directory gone, the live store untouched.
  **Finding:** the refused install had already removed both stamps (decision 88's order), so every build
  after it was refused ("no link-channel stamp") until `make relay-disk` (exit 0) rebuilt the disk (sha256
  now 0cc3dec2...; stamps as before). As designed, but a refused move leaves a good disk unusable; the
  recipe could restore the stamps when the move fails. Recorded for Jeff; not a failure of the case.
- **13 (pass).** `image_refresh_after = "1m"`: "[warden] prepared base is 4m old; refreshing it in the
  background (log: ...\hyperv\prepare.log)"; prepare-request.json written at 20:43:07
  (`{"contract":1,"os":"windows","source":"","config_file":"...refresh.toml","args":[],"verbose":false}`);
  build SUCCEEDED on the old base (20261218T203843Z); after warden and the driver ended, the child
  `warden-driver-hyperv.exe image-prepare` ran with its parent gone; it ended 20:46:40; prepare-result.json
  `{"path":"...\\prepared\\windows-server-2025-20261218T204310Z.vhdx"}`; image list then shows 204310Z active.
- **14 (pass).** doctor exit 0 "ok" with the service row, "durable network warden-dev" row and the
  WardenHyperV row ("registered (running); not used by this driver..."); image list and verify exit 0. Beside
  them, the linked copy (dist\warden.exe alone): image list/verify of its own store (%LOCALAPPDATA%\warden)
  exit 0; its doctor exit 1 (that store's prepared image's grace ended 2026-12-01).
- **15 (pass; A).** Jeff's elevated build wuc7ndbo, killed: the session's non-elevated `warden clean` removed
  both VMs, the switch and the work dir (5 resources), exit 0; again 0.
- **16 (pass).** Two at once: two switches, relays at 192.168.250.2 and .3 (host neighbours, MACs of the two
  relays), both exit 0, both inspect "LEDGER ... ENVIRONMENT payload verified". Two stopped (Ctrl-C) while a
  third started: exits 130 at +9.9 s and +17.5 s, teardowns 7.333 s and 14.782 s (event 10), inside the
  budget, none ran out; the third SUCCEEDED (its ensure 24.935 s queued behind them).
- **17 (recorded; end state pass).** Four ensure_network for fresh IDs and four teardown_network for IDs
  ensured before, started together: ensures 11.1, 22.1, 33.2, 44.6 s; teardowns: one removed at 52.5 s, three
  `timeout` at 60 s ("did not finish in 60 s"). Every ID then torn down ok; Get-VMSwitch equal to before.
  (A first try passed `--network` to teardown_network, refused as bad_request "takes no network"; its
  switches were torn down and the case rerun.)
- **18 (pass; A).** sc.exe qc: both services registered, LocalSystem, auto. A build through the new driver
  SUCCEEDED; event 10 shows its ensure (9.995 s) and teardown (5.754 s). setup adopt: "Durable network
  ready ... [already there]", exit 0; without --host-ip: refused, "pass --host-ip <an address in that
  prefix>"; without --nat-prefix and --host-ip: refused on the prefix (the NAT is 192.168.250.0/24, not the
  default 192.168.240.0/20); --network other: refused naming warden-dev-nat; without --network from an empty
  directory, no config: refused, "pass --network <name>"; `--slots 4`: `unknown flag --slots for driver
  "hyperv"` (U9). Network reads before and after setup equal. Session non-elevated setup: refused, needs an
  elevated shell. Recorded, not judged: the linked copy's build was refused (its own store's image past
  grace); `warden clean` through the new driver then: "Nothing to clean".
- **19 (pass; A).** Pending reap made (warden and driver ended together at environment-started). Service
  stopped by Jeff: doctor row "BLOCKED: BuildWardenHyperVService is installed but not running" (1.2 s); a
  build refused in 0.1 s with "Start-Service BuildWardenHyperVService"; nothing created. `warden clean`:
  removed both VMs, then "could not look for the switch warden-om0vofnb", exit 1, naming Start-Service and
  `warden-hyperv-service.exe request teardown_network --build-id om0vofnb`. Service started by Jeff:
  clean removed the switch and work dir, exit 0; again 0.
- **20 (pass; A).** Jeff `uninstall` (exit 0, service, event source, file, directory removed). Session: build
  refused "the Hyper-V network service BuildWardenHyperVService is not installed" with "install it from an
  elevated shell: warden-hyperv-service.exe install"; doctor row BLOCKED, same text; switches and lock
  directory unchanged. (Jeff's first uninstall and install ran back to back; the uninstall was repeated so
  these reads could be made.) Jeff `install`: installed sha256 **2ef60c42...** (dist's, head ed42353),
  Running. `request ping` ok; `make conformance-smoke` exit 0, `guest windows: pass`, 22:04:02-22:16:36Z.
  The service stays installed (decision 115).
- **21 (pass).** Host record against the round's start: equal except the driver's store (layers 203843Z and
  204310Z from cases 8 and 13, the new base download, the refresh's request, result and log files) and the
  linked copy's store, whose layers.json `image verify` rewrote (same size). Service registration lines
  equal (same path; the binary is now 2ef60c42). No warden, k3 or prepare VM; no prepare running; no build
  switch or work dir.

## Result

Pass. Native round 3 at ed42353a: preparation, smoke and cases 4, 8 to 21 pass. Finding recorded for Jeff:
a refused `make-disk.sh --force` leaves the disk without stamps (case 12).
