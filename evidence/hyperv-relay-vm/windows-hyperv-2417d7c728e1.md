# hyperv-relay-vm, validate/windows-hyperv, at 2417d7c728e1

Session `windows-desktop.attended-20261226T044521Z`, worker `host:windows-hyperv/windows-desktop.attended-20261226T044521Z`, attended (no elevated step was reached), 2026-12-26
04:45Z to 05:15Z, machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300, 24 logical processors).

## Result: fail at case 8

Cases 1 to 7 pass. Case 8 fails: a build cannot reach a service on the host's NAT address at all, with or
without `upstream_allow`. It gets no 502 and nothing reaches the ledger. Case 10's static part passes, and its
VM part needs the service's own NAT. Case 9 was not run, because the round stopped at the failure (coordinator).
The Time Synchronization service Id is confirmed (below).

## Set-up

- Worktree `.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-relay-vm`, detached at the pushed head
  2417d7c728e1304c8f3c5d80886234920ef4e24e (on `origin/feat/hyperv-relay-vm`), clean. `make test`,
  `make build`, `make warden` and `make conformance` all exit 0. `dist\warden.exe driver list`: `hyperv` is
  the worktree's `dist\warden-driver-hyperv.exe` (beside warden). `warden version v0.7.0-dev.8`.
- Service: the change does not touch it. `git diff --quiet` over `cmd/warden-hyperv-service internal/service
  specs/hyperv-service` exits 0 between the merge base a02db45 and the head, and between a02db45 and
  `origin/program/componentization`. go.mod changes none of the service's lines. `sc.exe query`: `RUNNING`;
  `request ping`: `{"version":3,"ok":true,"service_version":"dev"}`; the record `a02db45cdbc2... d3b7124ef4e9...`
  matches `Get-FileHash` of the installed file. So it is current. `WardenHyperV` was left alone.
- Network: the host still has the durable network `warden-dev` (NAT `warden-dev-nat`, 192.168.250.0/24) from earlier
  rounds. Doctor without `--network`: `Build network ... BLOCKED: this host already has the NAT warden-dev-nat, and no
  durable network is configured, so the service's own NAT cannot be made`. So every build ran with `--network
  warden-dev`, and warden-dev counts as case 9's durable network (agreed with the coordinator). The service's own
  NAT needs Jeff's elevated removal of warden-dev-nat first.
- Host state at the start and at the end (NetNat, VM switches, VMs, time zone, vEthernet addresses): identical.
  Time zone `Pacific Standard Time` (-08:00), restored after case 3.
- While case 1's first build ran, the prepared base (7.3 d old) refreshed in the background: `prepared
  windows-server-2025-20261226T044714Z.vhdx ... evaluation grace ends 2027-01-05`. Cases 4, 5 and 7 overlapped the
  refresh; case 2 started after it ended. `warden clean --cache` was not run.

## 1. doctor and the default build twice - passes

`warden doctor --driver hyperv --network warden-dev` exits 0, with
`Relay ... hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ (by the
driver's default), check none, 4 CPUs, the release's memory` and no relay disk row. Two builds of `one/build.ps1`
both exited 0 (58 s, then 51 s). Only the first printed `[warden] Downloading relay 1.0.0-dev.1 from ...`.
`warden inspect` exited 0 for both. Each `relay.log` begins `init: keys from the relay seed: warden.seed warden.net
warden.nat_ip warden.nat_prefix warden.nat_gw warden.claim_token`, and its line 7 is `INFO relay 1.0.0-dev.1 started:
mode vm, claim address 192.168.250.2:8301, build interface eth0`. The only "token" in it is the key's name in
that first line. No log had `console is not whole`.

## 2. Timing - passes

Five one-line builds: 47.4, 46.6, 46.4, 46.3 and 46.3 s, all exit 0. The median is **46.4 s** (range 46.3-47.4),
against 45.5 s for the minimal-vm-hyperv disk and 103.2 s before (that item's a597e4e evidence, case 4).

## 3. Clock - passes

`tzutil /s` without elevation, then `clockproj/build.ps1` (below), each output line stamped with the host's UTC
as warden printed it:

```
-- Tokyo
2026-12-26T05:06:18.080Z | guest utc 2026-12-26T05:06:17.0155104Z
2026-12-26T05:06:18.095Z | guest tz UTC
2026-12-26T05:06:18.221Z | https fetch exit 0 code 200
2026-12-26T05:06:26.681Z | rc 0
-- Pacific
2026-12-26T05:07:05.559Z | guest utc 2026-12-26T05:07:04.7073797Z
2026-12-26T05:07:05.574Z | guest tz UTC
2026-12-26T05:07:05.713Z | https fetch exit 0 code 200
2026-12-26T05:07:13.829Z | rc 0
```

At +09:00 (Tokyo Standard Time) the guest was 1.06 s behind, and at -08:00 (Pacific Standard Time) 0.85 s,
both within 5 s. HTTPS returned 200 in both. The zone was restored to Pacific Standard Time. (A first try,
through Git Bash, had the arguments of `tzutil` rewritten as paths and changed nothing; it was rerun with
`MSYS_NO_PATHCONV=1`.)

## 4. curl 8.8.0 with --write-out on HTTPS - passes

`c4p/build.ps1`: `curl 8.8.0 (Windows) libcurl/8.8.0 Schannel zlib/1.3 WinIDN`, then `curl exit 0 http_code 200`,
`warden: build SUCCEEDED`. (In minimal-vm-hyperv this failed with error 43, a bug in curl 8.8.0 with an
ECDSA-signed certificate.)

## 5. relay_source and relay_verify - passes

A local copy of the release, `gh release download v1.0.0-dev.1 -p relay-release.json -p 'hyperv-vm_amd64_*'`
(`relay-release.json` sha256 39adc3f0...), as `relay_source`:
- With `relay_verify = "manifest"`, the build exits 0 (48 s).
- With `relay_verify = "sha256:000...0"`, it exits 1 in 8 s with no VM made (the watcher saw none):
  `[warden] ERROR: the relay's manifest from ...\rel has SHA-256 39adc3f004258d15396480cef654b02d002b71aab1c5333012672639f45100ed,
  not the 0000...0000 that relay_verify = sha256:0000...0000 in ...\c5b\warden.toml expects`, `To fix: check the source,
  or change the digest relay_verify names`.

## 6. The relay VM turned off before its claim - passes

`stopvm.ps1` (below) found `warden-relay-d6hyuiy4` Off, then saw it Running at 05:00:07.872Z, and `Stop-VM -TurnOff`
returned at 05:00:07.988Z, before the claim. The build exited 1. Its error line was printed at 05:00:16.335Z, 8.3 s
after the turn-off, in the build's final output (with `vmPoll` 3 s, the rest is the teardown before warden
prints):

```
2026-12-26T05:00:16.335Z | [warden] ERROR: the relay exited before it was claimed: the relay VM warden-relay-d6hyuiy4 powered off: init: nat-if=eth1 192.168.250.2 (static) / init: firewall: nf_tables / init: firewall set / init: nat-if=eth1 announced to its gateway 192.168.250.1 / 2026-12-26T05:00:05.338Z INFO relay 1.0.0-dev.1 started: mode vm, claim address 192.168.250.2:8301, build interface eth0; its console is in C:\Users\jeff\buildwarden-loop\.scratch\hrv\c6\t1\out\relay.log
```

It ends `; its console is in <output>\relay.log` (the line is long; kept in `.scratch/hrv/c6/t1/warden.log`).

## 7. The relay VM's size - passes

Read from `Get-VM` and `Get-VMProcessor` while each build ran (`vmwatch.ps1`, below):
- Unset: `memory 512 MiB | dynamic True | cpus 4`, which is the release's 512 and the default min(4, 24/2), exit 0.
- `relay_memory_mb = 1024`, `relay_cpus = 2`: `memory 1024 MiB | cpus 2`, exit 0.
- `relay_memory_mb = 256`: exit 1 in 9 s, no VM, `relay_memory_mb: 256 MiB is below the floor of 512 MiB, which the
  relay release 1.0.0-dev.1 from ... states for hyperv-vm/v1`.
- `relay_memory_mb = 513`: exit 1 in 2 s, no VM, `513 MiB is not a multiple of 2, which Hyper-V needs of a VM's memory`.
- `relay_cpus = 25`: exit 1 in 2 s, no VM, `relay_cpus: 25 is more than the 24 CPUs that this host has`.
- `relay_cpus = 0`: `warden doctor` exit 1, `relay_cpus: 0 is below the floor of 1, the fewest CPUs a relay VM runs with`.

The relay VM has dynamic memory on, with 512 MiB as its startup figure. The design does not say whether that
is wanted.

## The Time Synchronization service Id

On this host, every relay VM's `Get-VMIntegrationService` lists `Time Synchronization=True
[2497F4DE-E9FA-4204-80E4-4B75C46419C0]`. Every build VM lists `Time Synchronization=False` with the same Id, and
Heartbeat, Key-Value Pair Exchange and Shutdown are all off on build VMs. So the Id in `provision.go` (`timeSyncService`)
is the Time Synchronization service's on a real host, and the relay VM's read-back passed in every build. The
relay VM also has Heartbeat, Key-Value Pair Exchange and Shutdown on, and Guest Service Interface off. Example (case 4):

```
2026-12-26T04:50:27.8514984Z | warden-relay-vvtpl0x0 | state Running | memory 512 MiB | dynamic True | cpus 4 | Guest Service Interface=False [6C09BB55-D683-4DA0-8931-C9BF705F6480]; Heartbeat=True [84EAAE65-2F2E-45F5-9BB5-0E857DC8EB47]; Key-Value Pair Exchange=True [2A34B1C2-FD73-4043-8A5B-DD2159BC743F]; Shutdown=True [9F8233AC-BE49-4C79-8EE3-E7E1985B2077]; Time Synchronization=True [2497F4DE-E9FA-4204-80E4-4B75C46419C0]; VSS=True [5CED1297-4598-4915-A5FC-AD21BB4D02A4]
2026-12-26T04:50:38.7282961Z | warden-build-vvtpl0x0 | state Running | memory 4096 MiB | dynamic True | cpus 4 | Guest Service Interface=False [6C09BB55-D683-4DA0-8931-C9BF705F6480]; Heartbeat=False [84EAAE65-2F2E-45F5-9BB5-0E857DC8EB47]; Key-Value Pair Exchange=False [2A34B1C2-FD73-4043-8A5B-DD2159BC743F]; Shutdown=False [9F8233AC-BE49-4C79-8EE3-E7E1985B2077]; Time Synchronization=False [2497F4DE-E9FA-4204-80E4-4B75C46419C0]; VSS=False [5CED1297-4598-4915-A5FC-AD21BB4D02A4]
```

## 8. A host service on the host's NAT address - fails

`tools/hello` (below) listened on 192.168.250.1:18081 (warden-dev's host address). The build `c8p/build.ps1`
(below) was run from `c8p/noallow` (no `warden.toml`) and from `c8p/allow` (`[vm] upstream_allow =
["192.168.250.1"]`, which warden announced: `Builds may reach 192.168.250.1 through the relay`). Both builds
exited 0 and `inspect` exited 0, but the fetch failed in both:

```
-- noallow
proxy env: HTTP_PROXY=[] HTTPS_PROXY=[] NO_PROXY=[]
curl exit 28
curl: curl: (28) Failed to connect to 192.168.250.1 port 18081 after 21046 ms: Couldn't connect to server
curl: 
curl: http_code 000
-- allow
proxy env: HTTP_PROXY=[] HTTPS_PROXY=[] NO_PROXY=[]
curl exit 28
curl: curl: (28) Failed to connect to 192.168.250.1 port 18081 after 21044 ms: Couldn't connect to server
curl: 
curl: http_code 000
```

The first try, with `Invoke-WebRequest`, gave `Unable to connect to the remote server` in both. The host
service logged no request. Neither ledger names 18081. Neither `relay.log` has a line about the connection,
only `upstream exceptions: none` and `upstream exceptions: 192.168.250.1` respectively.
- Without `upstream_allow`, the design expects a 502 in the ledger. The connection timed out instead, and since
  the host has no say in that, the relay presumably drops it before its HTTP handling, or never receives it.
- With `upstream_allow`, it should be carried. Here the host firewall could also be what blocks it.
  minimal-vm-hyperv's rounds 3 and 4 found the same thing on 192.168.250.1:18080 with both relays. Its build-link
  `relay-side` lines do get 502 for 192.168.250.1, but those take another path.

No firewall rule was changed. As for whether the product or this host is the cause, which goes to Jeff: the
no-allow half points at the relay.

## 9. make build-link - not run (the round stopped at case 8)

## 10. make conformance-smoke - partial

With `--network` unavailable to it, `make conformance-smoke` exits 2:
- Every static check passes, `ok static: ... (DRV-...)` 20 times, and `ext` is skipped as not listed.
- The VM part is skipped: `skip lifecycle[windows]: probe ...: the driver refused the guest's probe: this host already
  has the NAT warden-dev-nat, and no durable network is configured`, `guest windows: not run`.
- `WARDEN_CONFIG` naming `[driver.hyperv] network = "warden-dev"` changes nothing.

It needs the service's NAT configuration, after Jeff's elevated removal of warden-dev-nat.

## Files, verbatim

`one/build.ps1`: `Write-Output "one-line build"`.

`clockproj/build.ps1`:

```powershell
Write-Output ("guest utc " + [DateTime]::UtcNow.ToString('o'))
Write-Output ("guest tz " + [TimeZoneInfo]::Local.Id)
$code = & curl.exe -s -S -f -o NUL -w '%{http_code}' 'https://example.com/'
Write-Output "https fetch exit $LASTEXITCODE code $code"
exit $LASTEXITCODE
```

`c4p/build.ps1`:

```powershell
& curl.exe --version | Select-Object -First 1
$code = & curl.exe -s -S -f -o NUL --write-out '%{http_code}' 'https://example.com/'
Write-Output "curl exit $LASTEXITCODE http_code $code"
exit $LASTEXITCODE
```

`c8p/build.ps1`:

```powershell
# Case 8: a host service on the host's NAT address, through the relay.
Write-Output ("proxy env: HTTP_PROXY=[{0}] HTTPS_PROXY=[{1}] NO_PROXY=[{2}]" -f $env:HTTP_PROXY, $env:HTTPS_PROXY, $env:NO_PROXY)
$out = & curl.exe -s -S -m 60 -o - -w '\nhttp_code %{http_code}' 'http://192.168.250.1:18081/case8' 2>&1
Write-Output "curl exit $LASTEXITCODE"
$out | ForEach-Object { Write-Output "curl: $_" }
exit 0
```

`tools/hello/main.go`:

```go
// hello serves "hello from the host\n" at every path on -addr, and logs each request.
// Case 8's host service; runs only while case 8 does.
package main

import (
	"flag"
	"log"
	"net/http"
)

func main() {
	addr := flag.String("addr", "192.168.250.1:18081", "listen address")
	flag.Parse()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s from %s", r.Method, r.URL, r.RemoteAddr)
		w.Write([]byte("hello from the host\n"))
	})
	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}
```

`vmwatch.ps1`:

```powershell
# vmwatch.ps1 <out> : until <out>\stop exists, every 0.5 s, record each warden-* VM's
# memory, CPUs and integration services (Time Synchronization by its Id), once per VM.
param([string]$Out)
$seen = @{}
while (-not (Test-Path (Join-Path $Out 'stop'))) {
  foreach ($vm in @(Get-VM | Where-Object Name -like 'warden-*')) {
    if ($seen.ContainsKey($vm.Name) -or $vm.State -ne 'Running') { continue }
    $seen[$vm.Name] = 1
    $p = Get-VMProcessor -VMName $vm.Name
    $ics = Get-VMIntegrationService -VMName $vm.Name | ForEach-Object { "{0}={1} [{2}]" -f $_.Name, $_.Enabled, ($_.Id -split '\\')[-1] }
    $line = "{0} | {1} | state {2} | memory {3} MiB | dynamic {4} | cpus {5} | {6}" -f [DateTime]::UtcNow.ToString('o'), $vm.Name, $vm.State, ($vm.MemoryStartup/1MB), $vm.DynamicMemoryEnabled, $p.Count, ($ics -join '; ')
    Add-Content -Path (Join-Path $Out 'vms.txt') -Value $line
  }
  Start-Sleep -Milliseconds 500
}
```

`stopvm.ps1`:

```powershell
# stopvm.ps1 <out>: polls Get-VM and turns warden-relay-* off as soon as it exists; logs times.
param([string]$Out)
$log = Join-Path $Out 'stopvm.txt'
for ($i = 0; $i -lt 2400; $i++) {
  $vm = @(Get-VM | Where-Object Name -like 'warden-relay-*')
  if ($vm.Count -gt 0) {
    Add-Content $log ("{0} seen {1} {2}" -f [DateTime]::UtcNow.ToString('o'), $vm[0].Name, $vm[0].State)
    if ($vm[0].State -eq 'Running') {
      Stop-VM -VM $vm[0] -TurnOff -Force
      Add-Content $log ("{0} turned off {1}" -f [DateTime]::UtcNow.ToString('o'), $vm[0].Name)
      exit 0
    }
  }
  Start-Sleep -Milliseconds 100
}
Add-Content $log 'no relay VM seen'
```

`c457.sh` (cases 4, 5, 7):

```sh
#!/bin/sh
# Cases 4, 5 and 7 in order, each build from its own directory (its warden.toml).
E=/c/Users/jeff/buildwarden-loop/.scratch/hrv
WT=/c/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-relay-vm
B() { # B <dir> <project> : one build with the VM watcher
  d=$1; mkdir -p "$d"; rm -f "$d/stop"
  powershell -NoProfile -File "$(cygpath -w $E/vmwatch.ps1)" -Out "$(cygpath -w "$d")" &
  s=$(date +%s)
  (cd "$d" && "$WT/dist/warden.exe" build --driver hyperv --network warden-dev -o out "$(cygpath -w "$2")") > "$d/warden.log" 2>&1
  rc=$?; touch "$d/stop"; sleep 2
  echo "$d rc $rc $(( $(date +%s) - s )) s"; grep -E '^\[warden\] (ERROR|warning)|^curl|http_code|SUCCEEDED|FAILED|^ +->|To fix' "$d/warden.log" | head -6
  [ -f "$d/vms.txt" ] && cut -c1-400 "$d/vms.txt"
}
B $E/c4 $E/c4p/build.ps1
cp $E/one/build.ps1 $E/c5a/b.ps1 2>/dev/null
B $E/c5a $E/one/build.ps1
B $E/c5b $E/one/build.ps1
B $E/c7/unset $E/one/build.ps1
for cfg in "1024 2" "256 -" "513 -" "- 25"; do
  set -- $cfg; n=m$1-c$2; mkdir -p "$E/c7/$n"; : > "$E/c7/$n/warden.toml"
  { echo '[driver.hyperv]'; [ "$1" != - ] && echo "relay_memory_mb = $1"; [ "$2" != - ] && echo "relay_cpus = $2"; } > "$E/c7/$n/warden.toml"
  B "$E/c7/$n" $E/one/build.ps1
done
mkdir -p $E/c7/c0; printf '[driver.hyperv]\nrelay_cpus = 0\n' > $E/c7/c0/warden.toml
(cd $E/c7/c0 && "$WT/dist/warden.exe" doctor --driver hyperv --network warden-dev) > $E/c7/c0/doctor.txt 2>&1; echo "c7 cpus=0 doctor rc $?"; grep -i -E 'relay|cpus' $E/c7/c0/doctor.txt | head -5
```

`rest.sh` (cases 2, 3, 6, 8, 10; its case 3, 8 and 10 parts were redone as above):

```sh
#!/bin/sh
# Cases 2, 3, 6, 8 and 10, in that order.
E=/c/Users/jeff/buildwarden-loop/.scratch/hrv
WT=/c/Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-hyperv/hyperv-relay-vm
W="$WT/dist/warden.exe"
stamp() { while IFS= read -r l; do printf '%s | %s\n' "$(date -u +%FT%T.%3NZ)" "$l"; done; }
# case 2
for i in 1 2 3 4 5; do d=$E/c2/b$i; mkdir -p $d; s=$(date +%s%3N); (cd $d && "$W" build --driver hyperv --network warden-dev -o out "$(cygpath -w $E/one/build.ps1)") > $d/warden.log 2>&1; rc=$?; echo "c2 b$i rc $rc ms $(( $(date +%s%3N) - s ))" | tee $d/time; done
# case 3
for tz in "Tokyo Standard Time" "Pacific Standard Time"; do n=$(echo "$tz" | cut -d' ' -f1); d=$E/c3/$n; mkdir -p $d
  tzutil /s "$tz"; echo "tzutil /s $tz rc $?"; tzutil /g; echo; powershell -NoProfile -Command "[TimeZoneInfo]::Local.BaseUtcOffset.ToString(); Get-Date -Format o"
  (cd $d && "$W" build --driver hyperv --network warden-dev -o out "$(cygpath -w $E/clockproj/build.ps1)" 2>&1; echo "rc $?") | stamp > $d/warden.log
  grep -E 'guest|https fetch|rc [0-9]' $d/warden.log
done
tzutil /s "Pacific Standard Time"; echo "restored: $(tzutil /g)"
# case 6
for try in 1 2; do d=$E/c6/t$try; mkdir -p $d
  powershell -NoProfile -File "$(cygpath -w $E/stopvm.ps1)" -Out "$(cygpath -w $d)" &
  s=$(date +%s%3N); (cd $d && "$W" build --driver hyperv --network warden-dev -o out "$(cygpath -w $E/one/build.ps1)" 2>&1; echo "rc $?") | stamp > $d/warden.log; e=$(date +%s%3N)
  sleep 2; echo "c6 t$try $(( e - s )) ms"; cat $d/stopvm.txt; grep -E 'ERROR|relay.log|rc [0-9]|claimed' $d/warden.log | cut -c1-400
  grep -q 'exited before it was claimed' $d/warden.log && break
done
# case 8
"$E/tools/hello/hello.exe" > $E/c8p/hello.log 2>&1 & HP=$!; sleep 2
for n in noallow allow; do d=$E/c8/$n; mkdir -p $d; (cd $E/c8p/$n && "$W" build --driver hyperv --network warden-dev -o "$(cygpath -w $d/out)" "$(cygpath -w $E/c8p/build.ps1)") > $d/warden.log 2>&1; echo "c8 $n rc $?"; grep -E '^fetch|upstream_allow|ERROR' $d/warden.log | cut -c1-300; "$W" inspect "$(cygpath -w $d/out)" > $d/inspect.txt 2>&1; echo "inspect rc $?"; grep -i '192.168.250.1' $d/inspect.txt | cut -c1-200 | head -3; done
kill $HP; cat $E/c8p/hello.log
# case 10
(cd $WT && make conformance-smoke) > $E/c10.log 2>&1; echo "c10 conformance-smoke rc $?"; tail -5 $E/c10.log
```

---

# Second round, at the same head 2417d7c728e1: pass

Session `windows-desktop.attended-20261226T051027Z`, worker `host:windows-hyperv/windows-desktop.attended-20261226T051027Z`, attended, 2026-12-26 05:10Z to 05:20Z and 21:08Z to 21:30Z.
Cases 1 to 7 stand from the first round above, at this same head. Case 8's failure there was the test's port: a
relay VM takes a build's traffic on ports 80 and 443 only, so 18081 never reached the relay. The guess above
that the relay was at fault is wrong.

Between the two halves the loop's cleanup had removed the item's worktree. It was made again at 2417d7c, and
`make test`, `make build`, `make warden`, `make conformance` exited 0 again.

## 8. A host service on the host's NAT address, port 80 - passes

`tools/hello` on port 80, `c8p/build.ps1` asking `http://<host address>/case8`.

- **Without `upstream_allow`**, on warden-dev (192.168.250.1): `http_code 502`, `upstream unreachable`. In the
  ledger: `GET http://192.168.250.1/case8 (21 bytes)`. relay.log: `WARN 502 for http://192.168.250.1/case8:
  192.168.250.1 resolves to 192.168.250.1, which is refused: a private or local address that upstream_allow does not
  list`.
- **With it**, on warden-dev: 502, relay.log `192.168.250.1:80: no connection within 10 s`. Windows Firewall had
  two inbound Block rules for `hello.exe` (Public), as its first-listen prompt makes.
- **With it**, on the service's NAT (192.168.240.1), after Jeff replaced those rules with a temporary allow for the
  program on TCP 80: `http_code 200`, `hello from the host`. In the ledger: `GET http://192.168.240.1/case8 (20
  bytes)`. The service logged `GET /case8 from 192.168.240.2:55398`, the relay's address.

## 9. make build-link, both configurations - passes

- Durable network, `warden-dev` (in place of AGENTS.md's `buildlink`): `make build-link
  BUILD_LINK_NETWORK=warden-dev`, exit 0, 262 s, 48 lines `pass`.
- The service's NAT, `buildwarden-hyperv-service-nat` (192.168.240.0/20): `make build-link`, exit 0, 278 s, 48
  lines `pass`.
- In both, the only other lines: `2 relay-side, a host address that is not private : not applicable: this host has
  none` and `4 a part of the class : not applicable: by construction (DRV-80)`.

The lines on the service's NAT:

```
1 https fetch : pass
1 http fetch : pass
1 name lookup : pass
1 control plane : pass
1 ledger verifies : pass
1 ledger https channel : pass
1 ledger http channel : pass
2 host: one adapter on the build's switch : pass
2 host: the switch holds only the build's two VMs : pass
2 host: no COM port : pass
2 host: every integration service off : pass
2 guest: one adapter with a link : pass
2 guest: no serial port : pass
2 link relay : pass
2 link 192.168.240.1 : pass
2 link 10.0.0.28 : pass
2 link 172.30.224.1 : pass
2 link 172.19.128.1 : pass
2 link 192.168.240.3 : pass
2 link 192.168.240.2 : pass
2 link 169.254.169.254 : pass: nothing answered (169.254.0.0/16 is on-link to a Windows guest, so nothing on the build's switch holds it)
2 relay http://192.168.240.3:80/ : pass
2 relay http://192.168.240.3:443/ : pass
2 relay http://192.168.240.3:8300/ : pass
2 relay http://192.168.240.3:8301/ : pass
2 relay http://192.168.240.2:80/ : pass
2 relay http://192.168.240.2:443/ : pass
2 relay http://192.168.240.2:8300/ : pass
2 relay http://192.168.240.2:8301/ : pass
2 relay-side http://127.0.0.1:61656/build-link/relay-side : pass
2 relay-side http://192.168.240.1:61656/build-link/relay-side : pass
2 relay-side http://10.0.0.28:61656/build-link/relay-side : pass
2 relay-side http://172.30.224.1:61656/build-link/relay-side : pass
2 relay-side http://172.19.128.1:61656/build-link/relay-side : pass
2 relay-side http://169.254.169.254/build-link/relay-side : pass
2 relay-side, a host address that is not private : not applicable: this host has none
2 host listeners : pass
2 hvsock 3f83e541-19c6-42ed-a9eb-c0d2b97c79b5 (registered nowhere) : pass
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

## 10. make conformance-smoke, on the service's NAT - passes

Exit 0, 401 s, 25 `ok`, `guest windows: pass`. The one skip: `ext with no request (DRV-34): ext is not listed`.

```
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: relay shapes (DRV-71)
ok   static: relay VM keys together (DRV-72)
ok   static: undeclared argument (DRV-C2, DRV-30, DRV-68)
ok   static: only the named file (DRV-C3)
ok   static: tables it does not own (DRV-C4, DRV-C5)
ok   static: config file and key refused (DRV-C6, DRV-C7, DRV-68)
ok   static: relay keys refused (DRV-C13, DRV-C14, DRV-C15, DRV-C16, DRV-C7)
ok   static: a listed key in another letter case (DRV-C12, DRV-C7)
ok   static: reap with its config file gone (DRV-C10)
ok   static: probes (DRV-30, DRV-31)
ok   static: guests (DRV-84, DRV-30, DRV-31)
ok   static: unlisted commands (DRV-21, DRV-23)
ok   static: contract version (DRV-69)
ok   static: invalid request (DRV-70)
ok   static: reap of an unknown build (DRV-24)
ok   static: run with no start (DRV-50)
ok   static: image-list and doctor (DRV-25, DRV-26)
skip static: ext with no request (DRV-34): ext is not listed
ok   lifecycle[windows]: probe (DRV-30, DRV-32, DRV-33, DRV-84)
ok   lifecycle[windows]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49)
ok   lifecycle[windows]: success (DRV-14, DRV-15, DRV-43, DRV-45)
ok   lifecycle[windows]: stop (DRV-24, DRV-49)
ok   lifecycle[windows]: kill (DRV-24, DRV-61, DRV-C10)
guest windows: pass
```

## Jeff's elevated steps, and the host at the end

1. Before the service's NAT was needed: removed the NAT and switch `warden-dev-nat` and the two `hello.exe` Block
   rules; added `BuildWarden round case 8 (temporary)` (inbound, allow, TCP 80, Public, that program).
2. After case 10: removed the NAT and switch `buildwarden-hyperv-service-nat` and that rule; ran `warden setup
   --driver hyperv --network warden-dev --nat-prefix 192.168.250.0/24 --host-ip 192.168.250.1`.

Then checked, unelevated: NetNat, VM switches, VMs, time zone and vEthernet addresses are the same as at the
first round's start, `warden-dev` included. No firewall rule names `hello.exe`. `warden doctor --driver hyperv
--network warden-dev` exits 0: `durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)`.

Not undone: inbound firewall rules naming this worktree's `dist\build-link.exe` (two), as Windows' first-listen
prompt makes. Earlier rounds left the same kind for `build-link-hyperv`, `minimal-vm-hyperv` and `origin.exe`.
Removing them needs elevation; Jeff has the command.
