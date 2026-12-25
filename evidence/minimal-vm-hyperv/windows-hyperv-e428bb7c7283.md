# minimal-vm-hyperv, validate/windows-hyperv, round 4, at e428bb7c7283

Session `windows-desktop.attended-20261224T234706Z`, worker `host:windows-hyperv/windows-desktop.attended-20261224T234706Z`, unattended, 2026-12-25 00:27Z to 00:52Z, machine
windows-desktop (x86_64, Windows 11 Pro 10.0.26300). Set-up, driver changes, A, B, tools and projects:
round 3 in `windows-hyperv-3241358abef0.md`, unchanged (driver a02db45cdbc2 with guest-clock.patch and kit
84a20562, uncommitted; `make test` failing only the two expected tests).

**Not marked.** During this round the branch moved again, to a597e4e (relay PR 24's merge), and the
coordinator asked for the next round to wait for the final head and new case 5 steps. Evidence kept.

## What ran, and why nothing was carried

From 3241358 the head's diff is the trunk's merge: 29 files, among them `xtask/src/appliance.rs`,
`xtask/src/firecracker.rs` and `pins.toml`. None of them is under `native.checks.windows-hyperv`,
so LOOP.md gives no carry: every case ran again. The disk is CI's `appliance-x86_64-hyperv` of
run 51689730852 (ci, pull_request, success, head e428bb7). Its `manifest.json` is byte-identical to
3241358's, and `appliance.vhdx` (sha256 1818b15a338e022dac4d8edde9485ea3b508ef9bdac49aa16d79f23bfaa1844d),
`BOOTX64.EFI` (a9470e0675f3cb02...) and `initramfs` (153b2c53b9e519e9...) match it. So B is the same bytes as
round 3's.

Run by `tools/round.sh r4` (below).

## Results

1. **Adoption: passes.** Exit 0 in 45.8 s.
2. **build-link -dist B, -network warden-dev: passes.** Exit 0 in 249 s. 42 lines pass. The `relay-side` lines
   are `502 upstream unreachable`, the relay refusing private addresses. `4 a part of the class` is
   not applicable.
3. **Clock: passes.** The relay's own times, over every B console, are at worst 0.722 s off (a long line on serial).
   The guest's UTC was `2026-12-25T00:28:57.566Z` against the host's `00:28:58.058Z` at the line, 0.49 s.
4. **Timing**, five each, alternated:

```
A1: boot 0.87 s, claim wait 2.32 s, build 43.1 s
A2: boot 0.90 s, claim wait 62.32 s, build 103.3 s
A3: boot 0.88 s, claim wait 62.35 s, build 103.2 s
A4: boot 0.86 s, claim wait 62.33 s, build 103.2 s
A5: boot 0.84 s, claim wait 62.36 s, build 103.2 s
B1: boot 0.50 s, claim wait 4.94 s, build 45.5 s
B2: boot 0.52 s, claim wait 0.69 s, build 41.2 s
B3: boot 0.49 s, claim wait 4.96 s, build 45.4 s
B4: boot 0.50 s, claim wait 4.94 s, build 45.4 s
B5: boot 0.51 s, claim wait 4.95 s, build 45.6 s
A boot: median 0.87 s, range 0.84-0.90, n=5
A claim wait: median 62.33 s, range 2.32-62.36, n=5
A build: median 103.20 s, range 43.10-103.34, n=5
B boot: median 0.50 s, range 0.49-0.52, n=5
B claim wait: median 4.94 s, range 0.69-4.96, n=5
B build: median 45.43 s, range 41.22-45.56, n=5
```

| one-line build | A (driver's disk) | B (this disk) |
|---|---|---|
| claim wait, median (range) | 62.33 s (2.32-62.36) | 4.94 s (0.69-4.96) |
| build, median (range) | 103.2 s (43.1-103.3) | 45.4 s (41.2-45.6) |

   The first build of each kind can be quick. A1's claim wait was 2.3 s, and B's waits are 0.7 s or
   4.9 s, depending on where warden's claim attempt lands.
5. **Throughput: could not run**, as in round 3. All ten builds, A and B, exited 1 at their first fetch with
   `curl: (28) Failed to connect to 192.168.250.1 port 18080 after ~21 s`. The origin logged no request.
   No firewall rule was changed. The coordinator says case 5's method is being changed.

The one-line build, case 2's 42 lines and the ledgers (`inspect` exit 0 for each case 5 build) are all as in round 3.

## tools/round.sh

```sh
#!/bin/sh
# round.sh <out>: cases 1, 3 (guest clock), 2, 4 and 5 in that order, with B as set up.
M=/c/Users/jeff/buildwarden-loop/.scratch/mvh
V=/c/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/minimal-vm-hyperv
R=$1; mkdir -p "$R"
stamp() { while IFS= read -r l; do printf '%s | %s\n' "$(date -u +%FT%T.%3NZ)" "$l"; done; }
for c in c1 gclock; do
  mkdir -p "$R/$c"; proj=$M/one; [ $c = gclock ] && proj=$M/clockproj
  ("$M/tools/pipelog/pipelog.exe" -out "$(cygpath -w "$R/$c")" &)
  s=$(date +%s%3N)
  (cd "$R/$c" && "$M/B/warden.exe" build --driver hyperv --network warden-dev -o out "$(cygpath -w "$proj/build.ps1")" 2>&1; echo "rc $?") | stamp > "$R/$c/warden.log"
  echo "$c ms $(( $(date +%s%3N) - s )) $(tail -1 "$R/$c/warden.log")"; sleep 2; touch "$R/$c/stop"
done
mkdir -p "$R/c2/console"
("$M/tools/pipelog/pipelog.exe" -out "$(cygpath -w "$R/c2/console")" &)
s=$(date +%s)
(cd "$V" && dist/build-link.exe -dist "$(cygpath -w "$M/B")" -out "$(cygpath -w "$R/c2/bl")" -network warden-dev) > "$R/c2/build-link.log" 2>&1
echo "c2 build-link exit $? ($(( $(date +%s) - s )) s)"; touch "$R/c2/console/stop"
sh "$M/tools/timing.sh" "$R/c4" 5
sh "$M/tools/throughput.sh" "$R/c5" 5
```
