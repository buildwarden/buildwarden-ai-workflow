# minimal-vm-hyperv, validate/windows-hyperv, at a597e4e0d6f8

Session `windows-desktop.attended-20261225T013048Z`, worker `host:windows-hyperv/windows-desktop.attended-20261225T013048Z`, unattended, 2026-12-25 01:31Z to 02:25Z, machine
windows-desktop (x86_64, Windows 11 Pro 10.0.26300, the hyperv service `BuildWardenHyperVService` as in round 1 of
`windows-hyperv-3241358abef0.md`: installed from the other clone at a02db45, record = its hash). `WardenHyperV`
left alone; nothing needed elevation. `--network warden-dev` throughout.

## Result: pass, every case run here, none carried

Every case ran at this head (its change from 3241358 is outside `native.checks.windows-hyperv`; no carry).
Cases 1-4 as rounds 3 and 4. Case 5 (q4's form, HTTPS only) gives figures in both disks, every ledger
verifying; its first run's measuring method failed in B, and a finding comes of it (below).

## Set-up

- Relay: `feat/minimal-vm-hyperv` at a597e4e0d6f89deba94435aaca5a676e376a454e. Disk: CI run 51697107864 (ci,
  pull_request, success, head a597e4e), artifact `appliance-x86_64-hyperv`, each file checked against its
  `manifest.json`: `initramfs` OK (153b2c53b9e519e9...), `BOOTX64.EFI` OK (a9470e0675f3cb02...),
  `appliance.vhdx` OK (1818b15a338e022dac4d8edde9485ea3b508ef9bdac49aa16d79f23bfaa1844d, the same bytes as at
  3241358 and e428bb7; the manifest adds only the kernel's `license` and `source_offer`).
- Driver: a clean worktree at `origin/program/componentization` = a02db45cdbc2a90d5416a80ef653de83ff157a9b, then,
  never committed or pushed, `git apply` of `git show origin/queue:evidence/minimal-vm-hyperv/guest-clock.patch`,
  `go get github.com/buildwarden/buildwarden@84a205622f79`, `go mod tidy`. The whole diff:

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

  `make test` exit 2, failing only the expected `TestStageSeedDir` and `TestStageSeedDirConfiguredLink`;
  `make build`, `make warden`, `make conformance`, `make relay-disk` exit 0 (disk 84eac50eeb08fd5e...,
  core v0.7.0-dev.7.0.20261224023534-84a205622f79, recipe 72a1a140...). `build-link.exe` and
  `build-link-probe.exe` as the Makefile builds them (`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 -trimpath`).
- A: the driver's disk with its `.link-channel` and `.source`; B: the CI `appliance.vhdx` as
  `hyperv-relay-boot.vhdx`, `WARDEN_LINK_CHANNEL=2` and the probe. Both: `warden.exe` 452dec1c88b07e18...,
  `warden-driver-hyperv.exe` a4cbd1cc0157c90c.... The run: `tools/round.sh r5` (below).

## 1. Adoption through B - passes

Exit 0, 46.4 s, `one-line build`. Console: `2026-12-25T01:33:44.603Z | init: keys from the relay seed: warden.seed
warden.net warden.nat_ip warden.nat_prefix warden.nat_gw warden.claim_token`, then `2026-12-25T01:33:49.636Z |
... INFO claimed: collector the tunnel, capture none`.

## 2. make build-link through B, -network warden-dev - passes

Exit 0, 256 s, first run (no excluded-port collision). 42 lines `pass`; the rest:

```
2 relay-side http://192.168.250.1:51145/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://10.0.0.28:51145/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://172.30.224.1:51145/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://172.19.128.1:51145/build-link/relay-side : relay-side: 502 upstream unreachable
2 relay-side http://169.254.169.254/build-link/relay-side : relay-side: 502 upstream unreachable
4 a part of the class : not applicable: by construction (DRV-80)
```

(the relay refusing private addresses, as designed; DRV-80 by construction).

## 3. Clock - passes

- Relay: every Rust relay line's own time against the pipe's, over all B builds of the round (cases 1-5): worst
  0.209 s.
- Build VM: `clockproj/build.ps1` through B, each output line stamped with the host's UTC as read:

```
2026-12-25T01:34:50.706Z | guest utc 2026-12-25T01:34:50.5363045Z
2026-12-25T01:34:50.722Z | guest local 2026-12-25T01:34:50.5842872+00:00
2026-12-25T01:34:50.736Z | guest tz UTC
```

  0.17 s, within 5 s.

## 4. Timing, A and B alternated, five each

```
A1: boot 0.93 s, claim wait 7.51 s, build 48.4 s
A2: boot 0.93 s, claim wait 62.30 s, build 103.4 s
A3: boot 0.88 s, claim wait 62.31 s, build 103.1 s
A4: boot 0.91 s, claim wait 62.29 s, build 103.4 s
A5: boot 0.85 s, claim wait 62.37 s, build 103.2 s
B1: boot 0.52 s, claim wait 4.96 s, build 45.5 s
B2: boot 0.51 s, claim wait 4.95 s, build 45.5 s
B3: boot 0.50 s, claim wait 0.71 s, build 41.4 s
B4: boot 0.51 s, claim wait 4.94 s, build 45.4 s
B5: boot 0.53 s, claim wait 4.94 s, build 45.6 s
A boot: median 0.91 s, range 0.85-0.93, n=5
A claim wait: median 62.30 s, range 7.51-62.37, n=5
A build: median 103.19 s, range 48.40-103.43, n=5
B boot: median 0.51 s, range 0.50-0.53, n=5
B claim wait: median 4.94 s, range 0.71-4.96, n=5
B build: median 45.49 s, range 41.44-45.63, n=5
```

| one-line build | A (driver's disk) | B (this disk) |
|---|---|---|
| claim wait, median (range) | 62.30 s (7.51-62.37) | 4.94 s (0.71-4.96) |
| build, median (range) | 103.19 s (48.40-103.43) | 45.49 s (41.44-45.63) |

## 5. Throughput, A and B alternated, five each - figures

`tools/throughput5.sh r5/c5 5`, the build `tp5/build.ps1` (below): Alpine's netboot tarball, the pins' HTTPS file
(417439826 bytes), over one connection, then 8 at once (`curl.exe --parallel`), MiB/s from the guest's
stopwatch. No `upstream_allow`, nothing listening on the host. Every build exit 0, every `warden inspect` exit 0
(`payload verified`, `COMPLETENESS: ✅ All channels closed`).

```
A1 exit 0 128004 ms; inspect exit 0; tp https-1 417439826 8.604 46.3;tp https-8 3339518608 32.477 98.1;
B1 exit 0 83000 ms; inspect exit 0; tp https-1 417439826 4.943 80.5;tp https-8 3339518608 32.425 98.2;
A2 exit 0 144606 ms; inspect exit 0; tp https-1 417439826 8.463 47.0;tp https-8 3339518608 32.432 98.2;
B2 exit 0 83027 ms; inspect exit 0; tp https-1 417439826 4.703 84.6;tp https-8 3339518608 32.433 98.2;
A3 exit 0 144717 ms; inspect exit 0; tp https-1 417439826 8.636 46.1;tp https-8 3339518608 32.566 97.8;
B3 exit 0 83417 ms; inspect exit 0; tp https-1 417439826 4.726 84.2;tp https-8 3339518608 32.564 97.8;
A4 exit 0 144753 ms; inspect exit 0; tp https-1 417439826 8.592 46.3;tp https-8 3339518608 32.449 98.1;
B4 exit 0 79059 ms; inspect exit 0; tp https-1 417439826 4.807 82.8;tp https-8 3339518608 32.502 98.0;
A5 exit 0 144651 ms; inspect exit 0; tp https-1 417439826 8.670 45.9;tp https-8 3339518608 32.492 98.0;
B5 exit 0 82685 ms; inspect exit 0; tp https-1 417439826 4.413 90.2;tp https-8 3339518608 32.507 98.0;
```

| MiB/s, median (range) | A (driver's disk, Go relay) | B (this disk, Rust relay) |
|---|---|---|
| HTTPS, 1 connection | 46.3 (45.9-47.0) | 84.2 (80.5-90.2) |
| HTTPS, 8 connections | 98.1 (97.8-98.2) | 98.0 (97.8-98.2) |

Both disks reach ~98 MiB/s (~820 Mbit/s) over 8 connections, with almost no spread: that is the internet link's
cap, not either relay's. Over one connection B is 1.8x A.

### The first case 5 run, and a finding

The first run used `curl -w '%{size_download}\n'` to count bytes (as rounds 3 and 4's script). All five A builds
passed (A: https-1 median 46.1 MiB/s, https-8 98.1). **All five B builds exited 1 at once**: `curl: (43) A libcurl
function was given a bad argument`, the ledgers still verifying. Three diagnostic builds through B (kept in
`r5/diag*`) narrowed it: through this relay, curl 8.8.0 (Windows, Schannel), with **any** `--write-out` (even
`-w x`) on **any** HTTPS URL (`https://example.com/` too), fails at once with (43); the same fetch without `-w`,
or over HTTP with `-w`, succeeds; `--no-sessionid` and `--ssl-no-revoke` don't change it; `-v` shows a
normal TLS handshake and `schannel: remote party requests renegotiation` (a TLS 1.3 post-handshake message). The
build's root store holds `CN=BuildWarden Ephemeral CA, O=BuildWarden` (sha256ECDSA). The same command through A's Go
relay works. The cause is presumably something in the certificates the Rust relay presents (with `-w`, curl also asks
Schannel for the certificate chain), so a Windows client that reads the chain fails where it does through the Go relay.
Not this case's own check: the case's method was changed to read the bytes from each 200's `Content-Length` with
`-D` (curl's `-f` and its exit 18 on a short body make exit 0 mean whole bodies), which is the figures above,
and the finding is reported for the relay.

## Files, verbatim

`tools/round.sh` (its case 5 line runs `throughput5.sh`):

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
sh "$M/tools/throughput5.sh" "$R/c5" 5
```

`tools/throughput5.sh`:

```sh
#!/bin/sh
# throughput5.sh <out> <rounds>: case 5. The throughput build (tp5/build.ps1),
# A and B alternated, the relay console read by pipelog, each ledger inspected.
# No server on the host and no upstream_allow.
M=/c/Users/jeff/buildwarden-loop/.scratch/mvh
OUT=$1; N=${2:-5}
mkdir -p "$OUT"
for i in $(seq 1 "$N"); do
  for d in A B; do
    R="$OUT/$d$i"; mkdir -p "$R"
    ("$M/tools/pipelog/pipelog.exe" -out "$(cygpath -w "$R")" &)
    s=$(date +%s%3N)
    (cd "$R" && "$M/$d/warden.exe" build --driver hyperv --network warden-dev -o out "$(cygpath -w "$M/tp5/build.ps1")") > "$R/warden.log" 2>&1
    rc=$?; e=$(date +%s%3N)
    echo "exit $rc ms $((e - s))" > "$R/time"
    sleep 2; touch "$R/stop"; sleep 1
    "$M/$d/warden.exe" inspect "$(cygpath -w "$R/out")" > "$R/inspect.txt" 2>&1
    irc=$?
    echo "$d$i exit $rc $((e - s)) ms; inspect exit $irc; $(grep -E '^tp https' "$R/warden.log" | tr '\n' ';')"
  done
done
```

`tp5/build.ps1`, as the figures were taken:

```powershell
# Throughput (case 5): through the relay, Alpine's netboot tarball (the pins'
# HTTPS file) over one connection and over 8 at once. Prints
# "tp <name> <bytes> <seconds> <MiB/s>"; the guest's own times.
# No -w: through the Rust relay, any curl --write-out on HTTPS fails at once
# with curl (43) (round 5's first case 5 run). Bytes are the Content-Length of
# each 200 response from the dumped headers; -f and curl's own check of a
# short body (exit 18) make exit 0 mean every body arrived whole.
$ErrorActionPreference = 'Stop'
$https = 'https://dl-cdn.alpinelinux.org/alpine/v3.25/releases/x86_64/alpine-netboot-3.25.0-x86_64.tar.gz'
function Fetch([string]$name, [string]$url, [int]$n) {
  $h = Join-Path $env:TEMP "tp-$name.headers"
  Remove-Item -ErrorAction SilentlyContinue $h
  $a = @('-s', '-S', '-f', '-D', $h)
  if ($n -gt 1) { $a += @('--parallel', '--parallel-immediate', '--parallel-max', "$n") }
  for ($i = 1; $i -le $n; $i++) { $a += @('-o', 'NUL', "$url`?n=$i") }
  $sw = [Diagnostics.Stopwatch]::StartNew()
  & curl.exe @a
  $sw.Stop()
  if ($LASTEXITCODE -ne 0) { throw "curl.exe exited $LASTEXITCODE for $name" }
  $lens = @(Get-Content $h | Where-Object { $_ -match '^Content-Length:\s*(\d+)' } | ForEach-Object { [int64]($_ -replace '^Content-Length:\s*', '') })
  if ($lens.Count -ne $n) { throw "$name`: $($lens.Count) Content-Length headers for $n fetches" }
  $bytes = ($lens | Measure-Object -Sum).Sum
  $s = $sw.Elapsed.TotalSeconds
  Write-Output ("tp {0} {1} {2:F3} {3:F1}" -f $name, $bytes, $s, ($bytes / 1MB / $s))
}
Write-Output ("tp curl " + ((& curl.exe --version) | Select-Object -First 1))
Fetch 'https-1' $https 1
Fetch 'https-8' $https 8
```

`clockproj/build.ps1`, `one/build.ps1`, `tools/timing.sh`, `tools/claimwait.py`, `tools/clock.py`,
`tools/pipelog/main.go`: as in `windows-hyperv-3241358abef0.md`.

## Addendum, 02:40Z: the curl (43) is curl 8.8.0's, not the relay's

With no relay in the path, the build image's own `curl.exe` gives the same error. That copy reports `curl 8.8.0 (Windows) libcurl/8.8.0 Schannel zlib/1.3 WinIDN`, sha256 730a34ae4cf82e32f676f0bcd81a418967a641b6e9b88d2ec5d8e668ff4d7838. I copied it out by one B build that base64-printed it, and ran it from `.scratch` on the host. With `-w x` it gives (43) against ECDSA-signed sites and works against RSA-signed ones. Signature algorithms were read with `openssl s_client -showcerts` and `openssl x509 -text`:

- https://example.com/: leaf ecdsa-with-SHA256, intermediate ecdsa-with-SHA384. **43**
- https://github.com/: leaf ecdsa-with-SHA256, intermediate ecdsa-with-SHA384. **43**
- https://www.cloudflare.com/: both ecdsa-with-SHA384. **43**
- https://www.google.com/: both sha256WithRSAEncryption. 0
- https://www.microsoft.com/: both sha384WithRSAEncryption. 0

Every site gives 0 without `-w`. The host's curl 8.23.0 gives 0 for every site, with `-w x` too. The Rust relay's CA is sha256ECDSA, so the first case 5 run's failure was this curl bug, and the guess above that the relay's certificates were the cause is wrong. Case 5's figures, counted from Content-Length, stand.

---

## Correction, added 2026-12-25 by the cloud loop: the curl (43) failure is curl's

Case 5's text above presumes that the certificates the Rust relay presents cause curl's error 43.
They do not. A later check on windows-desktop, with no relay in the path, gave the same error with
the image's curl 8.8.0 and `-w x` on sites with ECDSA-signed certificates (example.com, github.com,
www.cloudflare.com), and none on RSA-signed ones; curl 8.23.0 works on all. The cause and the
choices are in items/relay-ecdsa-ca-windows-curl.md. No result of this round changes.
