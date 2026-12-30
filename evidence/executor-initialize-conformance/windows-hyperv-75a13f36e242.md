# executor-initialize-conformance: validate/windows-hyperv at buildwarden 75a13f36e242: fail (case 2, one of its two points)

Session `windows-desktop.attended-20261230T014229Z`, 2026-12-30 01:42 to 01:55Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11 Pro
10.0.26300, Git Bash). buildwarden at 75a13f36e242936eb556d63e86182ed046836bf6 (PR 226), buildwarden-specs at
5c258e76d5cc5e2d4dbaff53ab2f5a79bc51ef64 (PR 37, read only). `make build` and `make test` in buildwarden: exit 0.

The driver is buildwarden-driver-hyperv 2818df5, built in scratch folders with a `go.work` that takes the kit and the
agent from the buildwarden checkout; all copies carry the same agent, SHA-256 1e128170a96e.... Nothing was committed.
Each build has `--network warden-dev`, this host's durable network. The guest is the prepared Windows Server 2025.

## Result

1. **Pass.** The build passes, exit 0, all signatures valid, all channels closed. The relay's certificate is in
   `LocalMachine\Root`; HTTPS to example.com through the system's trust gives 200. The hosts file has the two relay
   lines and no added empty line. In a second build whose boot script first copied the hosts file, the file without the
   agent's two lines has the SHA-256 of that copy (2D6BDFB3...).
2. **Fails on its second point.** The hosts file was made read-only before the agent ran.
   - The build stops: exit 1, and no script is fetched or run. This holds.
   - **Its output does not name the step.** There is only: `the build environment exited before the build completed: build
     VM "warden-build-7t672z8w" powered off without reporting an exit code; see ...\build-output.log for the last thing
     the guest printed`. **There is no build-output.log** in the output directory, so the message sends the user to a file
     that does not exist.
   - The agent's own line, which only the guest's serial port and disk have (read in a further build whose boot script
     posts its log at the end):

     `warden-io: network config: C:\Windows\System32\drivers\etc\hosts: Access is denied.`

   Why: `runInitialize` configures the network before `waitForRelay`, and reports a failure to the relay only after that
   wait. So no network step's failure is reported, on any system. INIT-43 as written ("with a gateway whose relay has
   answered") allows that; the design's case 2, and its "A failed setup shows its line in the build's output", do not.
   The further build shows that the relay does take a report at that moment: its `POST /v1/output` to the gateway's
   address, after the failed step, arrived.

Beyond the cases, a failure after the relay has answered is named. With `C:\ProgramData\warden` made a file, the output
has `warden-io: setup: CA install: C:\ProgramData\warden\warden-ca.pem: The system cannot find the path specified.`, then
`build FAILED (exit code 1)`, and no script is fetched.

No step stopped the untouched guest: hosts file, DNS and certificate all pass. After the round no VM, switch or process
of it is left.

## The change in scratch driver drv2

```diff
diff --git a/internal/hyperv/winseed.go b/internal/hyperv/winseed.go
index 5372f10..328cccc 100644
--- a/internal/hyperv/winseed.go
+++ b/internal/hyperv/winseed.go
@@ -57,7 +57,7 @@ func stageSeedDir(workDir string, executor []byte, link buildlink.Link,
 		return "", fmt.Errorf("stage warden-io.exe: %w", err)
 	}
 	if err := os.WriteFile(filepath.Join(seedDir, "warden-run.ps1"),
-		[]byte(guestClockPS1(now)+winguest.WardenRunPS1(link)), 0o644); err != nil {
+		[]byte(guestClockPS1(now)+"Set-ItemProperty -Path \"$env:SystemRoot\\System32\\drivers\\etc\\hosts\" -Name IsReadOnly -Value $true\n"+winguest.WardenRunPS1(link)), 0o644); err != nil {
 		return "", fmt.Errorf("write warden-run.ps1: %w", err)
 	}
 	return seedDir, nil
```

## The change in scratch driver drv3

```diff
diff --git a/internal/hyperv/winseed.go b/internal/hyperv/winseed.go
index 5372f10..32f1108 100644
--- a/internal/hyperv/winseed.go
+++ b/internal/hyperv/winseed.go
@@ -57,7 +57,7 @@ func stageSeedDir(workDir string, executor []byte, link buildlink.Link,
 		return "", fmt.Errorf("stage warden-io.exe: %w", err)
 	}
 	if err := os.WriteFile(filepath.Join(seedDir, "warden-run.ps1"),
-		[]byte(guestClockPS1(now)+winguest.WardenRunPS1(link)), 0o644); err != nil {
+		[]byte(guestClockPS1(now)+"Copy-Item \"$env:SystemRoot\\System32\\drivers\\etc\\hosts\" C:\\hosts-before\n"+winguest.WardenRunPS1(link)), 0o644); err != nil {
 		return "", fmt.Errorf("write warden-run.ps1: %w", err)
 	}
 	return seedDir, nil
```

## The change in scratch driver drv4

```diff
diff --git a/internal/hyperv/winseed.go b/internal/hyperv/winseed.go
index 5372f10..d680752 100644
--- a/internal/hyperv/winseed.go
+++ b/internal/hyperv/winseed.go
@@ -57,7 +57,7 @@ func stageSeedDir(workDir string, executor []byte, link buildlink.Link,
 		return "", fmt.Errorf("stage warden-io.exe: %w", err)
 	}
 	if err := os.WriteFile(filepath.Join(seedDir, "warden-run.ps1"),
-		[]byte(guestClockPS1(now)+winguest.WardenRunPS1(link)), 0o644); err != nil {
+		[]byte(guestClockPS1(now)+"New-Item -ItemType File -Force C:\\ProgramData\\warden | Out-Null\n"+winguest.WardenRunPS1(link)), 0o644); err != nil {
 		return "", fmt.Errorf("write warden-run.ps1: %w", err)
 	}
 	return seedDir, nil
```

## The change in scratch driver drv5

```diff
diff --git a/internal/hyperv/winseed.go b/internal/hyperv/winseed.go
index 5372f10..81c26cb 100644
--- a/internal/hyperv/winseed.go
+++ b/internal/hyperv/winseed.go
@@ -5,6 +5,7 @@ import (
 	"fmt"
 	"os"
 	"path/filepath"
+	"strings"
 	"time"
 
 	"github.com/buildwarden/buildwarden/driver"
@@ -57,7 +58,7 @@ func stageSeedDir(workDir string, executor []byte, link buildlink.Link,
 		return "", fmt.Errorf("stage warden-io.exe: %w", err)
 	}
 	if err := os.WriteFile(filepath.Join(seedDir, "warden-run.ps1"),
-		[]byte(guestClockPS1(now)+winguest.WardenRunPS1(link)), 0o644); err != nil {
+		[]byte(guestClockPS1(now)+"Set-ItemProperty -Path \"$env:SystemRoot\\System32\\drivers\\etc\\hosts\" -Name IsReadOnly -Value $true\n"+strings.Replace(winguest.WardenRunPS1(link), "Emit 'powering off'", "Invoke-WebRequest -UseBasicParsing -Method Post -Uri http://"+link.Relay.String()+":8300/v1/output -Body ('LOG OF THE GUEST: ' + [IO.File]::ReadAllText($log)) | Out-Null\nEmit 'powering off'", 1)), 0o644); err != nil {
 		return "", fmt.Errorf("write warden-run.ps1: %w", err)
 	}
 	return seedDir, nil
```

## lib.sh

```
O=/c/Users/jeff/buildwarden-loop/.scratch/r36; OW=$(cygpath -m $O); A=$O/A; Q=https://registry.invalid
unset WARDEN_REGISTRIES WARDEN_DRIVER_INSTALL WARDEN_CONFIG
# use <track>: the track's own driver folder $D and working directory, with build.ps1
use() { D=$O/D-$1; mkdir -p $D $O/p-$1; cp $O/p/build.ps1 $O/p-$1/; cd $O/p-$1; export WARDEN_DRIVER_DIR=$(cygpath -w $D); }
# r <name> <command...>: command, output, exit code and seconds
r() { local n=$1 s; shift; s=$(date +%s); echo "== $n: $(echo "$*" | sed "s|$OW|R|g; s|$O|R|g")"; "$@" 2>&1 | tr -d '\r' | sed 's/\x1b\[[0-9;]*m//g'; echo "exit ${PIPESTATUS[0]} in $(( $(date +%s)-s ))s"; }
d() { echo "D: [$(cd $D && find . -mindepth 1 | sort | tr '\n' ' ')]"; }
empty() { rm -rf $D; mkdir $D; d; }
dj() { echo "-- out/$1/driver.json"; cat $O/out/$1/driver.json 2>/dev/null || echo "none"; echo; }
b() { local n=$1 v=$2; shift 2; r $n $A/warden.exe build --driver "$(cygpath -w $O/$v/dist/warden-driver-hyperv.exe)" --network warden-dev --script build.ps1 -o $OW/out/$n "$@"; }
watch() { rm -f $O/stopw; powershell -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w $O/watch.ps1)" -Dir "$WARDEN_DRIVER_DIR" -Out "$(cygpath -w $O/$1)" -Stop "$(cygpath -w $O/stopw)" & W=$!; sleep 2; }
unwatch() { touch $O/stopw; wait $W; }
```

## mk.sh

```
# mk.sh <dir>: that copy of the driver, built with this item's buildwarden checkout as kit and agent
O=/c/Users/jeff/buildwarden-loop/.scratch/r36; d=$1
printf 'go 1.26.3\n\nuse (\n\t../%s\n\t../../buildwarden/buildwarden/executor-initialize-conformance\n)\n' $d > $O/ws-$d/go.work
(cd $O/$d && make driver GOWORK="$(cygpath -m $O)/ws-$d/go.work" VERSION=scratch-$d) > $O/mk-$d.log 2>&1; echo "$d $?"; tail -2 $O/mk-$d.log
```

## t.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r36/lib.sh; use $1; b $1 $2; ls -la $O/out/$1; r inspect $A/warden.exe inspect $OW/out/$1
```

## p/build.ps1

```
$ErrorActionPreference = 'Continue'
$h = "$env:SystemRoot\System32\drivers\etc\hosts"
"ran on $env:COMPUTERNAME"
$c = New-Object Security.Cryptography.X509Certificates.X509Certificate2 'C:\ProgramData\warden\warden-ca.pem'
"relay CA: $($c.Subject) $($c.Thumbprint)"
"in LocalMachine\Root: " + [bool](Get-ChildItem Cert:\LocalMachine\Root | Where-Object Thumbprint -eq $c.Thumbprint)
Get-DnsClientServerAddress -AddressFamily IPv4 | ForEach-Object { "dns of $($_.InterfaceAlias): $($_.ServerAddresses -join ',')" }
$t = [IO.File]::ReadAllText($h)
"hosts, escaped: " + $t.Replace("`r", '\r').Replace("`t", '\t').Replace("`n", "\n`n")
"hosts sha256 without the agent's lines: " + (Get-FileHash -InputStream ([IO.MemoryStream]::new([Text.Encoding]::UTF8.GetBytes((($t -split '(?<=\n)' | Where-Object { $_ -notmatch '# warden-io' }) -join ''))))).Hash
if (Test-Path C:\hosts-before) { "hosts sha256 before the agent:             " + (Get-FileHash C:\hosts-before).Hash }
try { $r = Invoke-WebRequest -UseBasicParsing -TimeoutSec 40 https://example.com/; "https through the system's trust: $($r.StatusCode)" } catch { "https through the system's trust: $_" }
```

## Output: case1

```
== case1: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r36\drv\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/case1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
ran on WIN-BKPQCTHG4JB
relay CA: CN=BuildWarden Ephemeral CA, O=BuildWarden 72C253F60102BC6D5C84918FF7F887663E24BC1F
in LocalMachine\Root: True
dns of Ethernet: 100.127.255.253
dns of Loopback Pseudo-Interface 1: 100.127.255.253
hosts, escaped: # Copyright (c) 1993-2009 Microsoft Corp.\r\n
#\r\n
# This is a sample HOSTS file used by Microsoft TCP/IP for Windows.\r\n
#\r\n
# This file contains the mappings of IP addresses to host names. Each\r\n
# entry should be kept on an individual line. The IP address should\r\n
# be placed in the first column followed by the corresponding host name.\r\n
# The IP address and the host name should be separated by at least one\r\n
# space.\r\n
#\r\n
# Additionally, comments (such as these) may be inserted on individual\r\n
# lines or following the machine name denoted by a '#' symbol.\r\n
#\r\n
# For example:\r\n
#\r\n
#      102.54.94.97     rhino.acme.com          # source server\r\n
#       38.25.63.10     x.acme.com              # x client host\r\n
\r\n
# localhost name resolution is handled within DNS itself.\r\n
#\t127.0.0.1       localhost\r\n
#\t::1             localhost\r\n
100.127.255.253\tartifacts # warden-io\n
100.127.255.253\tcwd # warden-io\n

hosts sha256 without the agent's lines: 2D6BDFB341BE3A6234B24742377F93AA7C7CFB0D9FD64EFA9282C87852E57085
https through the system's trust: 200
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r36/out/case1)
exit 0 in 64s
total 517
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:46 .
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:45 ..
-rw-r--r-- 1 jeff 197611   1362 Dec 29 17:46 build-output.log
-rw-r--r-- 1 jeff 197611    927 Dec 29 17:46 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    284 Dec 29 17:45 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 29 17:46 environment.json
-rw-r--r-- 1 jeff 197611   1984 Dec 29 17:46 ledger.zst
-rw-r--r-- 1 jeff 197611  14441 Dec 29 17:46 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 29 17:45 upstream-roots.pem
== inspect: R/A/warden.exe inspect R/out/case1
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    hyperv windows/amd64 gen2
    disk     26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx  10.9 GB  sha256:2d175924c8e6  url https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx
    disk     windows-server-2025-20261226T044714Z.vhdx  2.3 GB  sha256:56272f055219  prepared by warden 2417d7c from 3 input(s)
    seed     3 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (1793 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (1153 bytes)
✅ GET https://example.com/ (577 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 10 records, 4 requests, 4.0 KB audited
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
```

## Output: case2

```
== case2: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r36\drv2\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/case2
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
warden: build FAILED
[warden] ERROR: the build environment exited before the build completed: build VM "warden-build-7t672z8w" powered off without reporting an exit code; see C:\Users\jeff\buildwarden-loop\.scratch\r36\out\case2\build-output.log for the last thing the guest printed
  To fix: see C:\Users\jeff\buildwarden-loop\.scratch\r36\out\case2\build-output.log for the last thing the build printed
exit 1 in 70s
total 510
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:46 .
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:45 ..
-rw-r--r-- 1 jeff 197611    925 Dec 29 17:46 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 29 17:45 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 29 17:45 environment.json
-rw-r--r-- 1 jeff 197611    618 Dec 29 17:46 ledger.zst
-rw-r--r-- 1 jeff 197611  14157 Dec 29 17:45 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 29 17:45 upstream-roots.pem
== inspect: R/A/warden.exe inspect R/out/case2
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    hyperv windows/amd64 gen2
    disk     26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx  10.9 GB  sha256:2d175924c8e6  url https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx
    disk     windows-server-2025-20261226T044714Z.vhdx  2.3 GB  sha256:56272f055219  prepared by warden 2417d7c from 3 input(s)
    seed     3 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (1793 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 2 records, 1 requests, 1.8 KB audited
  SIGNATURES: ✅ All 3 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
```

## Output: snapshot

```
== snapshot: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r36\drv3\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/snapshot
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
ran on WIN-BKPQCTHG4JB
relay CA: CN=BuildWarden Ephemeral CA, O=BuildWarden 73FB2446DC472C42297F6A79658DDF6D2ED7FA4D
in LocalMachine\Root: True
dns of Ethernet: 100.127.255.253
dns of Loopback Pseudo-Interface 1: 100.127.255.253
hosts, escaped: # Copyright (c) 1993-2009 Microsoft Corp.\r\n
#\r\n
# This is a sample HOSTS file used by Microsoft TCP/IP for Windows.\r\n
#\r\n
# This file contains the mappings of IP addresses to host names. Each\r\n
# entry should be kept on an individual line. The IP address should\r\n
# be placed in the first column followed by the corresponding host name.\r\n
# The IP address and the host name should be separated by at least one\r\n
# space.\r\n
#\r\n
# Additionally, comments (such as these) may be inserted on individual\r\n
# lines or following the machine name denoted by a '#' symbol.\r\n
#\r\n
# For example:\r\n
#\r\n
#      102.54.94.97     rhino.acme.com          # source server\r\n
#       38.25.63.10     x.acme.com              # x client host\r\n
\r\n
# localhost name resolution is handled within DNS itself.\r\n
#\t127.0.0.1       localhost\r\n
#\t::1             localhost\r\n
100.127.255.253\tartifacts # warden-io\n
100.127.255.253\tcwd # warden-io\n

hosts sha256 without the agent's lines: 2D6BDFB341BE3A6234B24742377F93AA7C7CFB0D9FD64EFA9282C87852E57085
hosts sha256 before the agent:             2D6BDFB341BE3A6234B24742377F93AA7C7CFB0D9FD64EFA9282C87852E57085
https through the system's trust: 200
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r36/out/snapshot)
exit 0 in 49s
total 517
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:47 .
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:47 ..
-rw-r--r-- 1 jeff 197611   1471 Dec 29 17:47 build-output.log
-rw-r--r-- 1 jeff 197611    925 Dec 29 17:47 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 29 17:47 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 29 17:47 environment.json
-rw-r--r-- 1 jeff 197611   1985 Dec 29 17:47 ledger.zst
-rw-r--r-- 1 jeff 197611  14441 Dec 29 17:47 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 29 17:47 upstream-roots.pem
== inspect: R/A/warden.exe inspect R/out/snapshot
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    hyperv windows/amd64 gen2
    disk     26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx  10.9 GB  sha256:2d175924c8e6  url https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx
    disk     windows-server-2025-20261226T044714Z.vhdx  2.3 GB  sha256:56272f055219  prepared by warden 2417d7c from 3 input(s)
    seed     3 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (1793 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (1153 bytes)
✅ GET https://example.com/ (577 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 10 records, 4 requests, 4.0 KB audited
  SIGNATURES: ✅ All 11 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
```

## Output: castep

```
== castep: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r36\drv4\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/castep
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
warden-io: setup: CA install: C:\ProgramData\warden\warden-ca.pem: The system cannot find the path specified.
warden: build FAILED (exit code 1)
exit 1 in 57s
total 514
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:48 .
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:47 ..
-rw-r--r-- 1 jeff 197611    110 Dec 29 17:47 build-output.log
-rw-r--r-- 1 jeff 197611    927 Dec 29 17:48 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 29 17:47 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 29 17:47 environment.json
-rw-r--r-- 1 jeff 197611    942 Dec 29 17:48 ledger.zst
-rw-r--r-- 1 jeff 197611  14279 Dec 29 17:47 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 29 17:47 upstream-roots.pem
== inspect: R/A/warden.exe inspect R/out/castep
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    hyperv windows/amd64 gen2
    disk     26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx  10.9 GB  sha256:2d175924c8e6  url https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx
    disk     windows-server-2025-20261226T044714Z.vhdx  2.3 GB  sha256:56272f055219  prepared by warden 2417d7c from 3 input(s)
    seed     3 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (1793 bytes)
✅ GET /bootstrap (39 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 4 records, 2 requests, 1.8 KB audited
  SIGNATURES: ✅ All 5 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
```

## Output: case2log

```
== case2log: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r36\drv5\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/case2log
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
LOG OF THE GUEST: [warden-run] 2026-12-30T01:48:38.1510981+00:00 start
[warden-run] 2026-12-30T01:48:38.2010145+00:00 warden-io.exe staged; running initialize --gateway=100.127.255.253
warden-io: configuring network
warden-io: network config: C:\Windows\System32\drivers\etc\hosts: Access is denied.
[warden-run] 2026-12-30T01:48:38.2462147+00:00 warden-io exit=1
warden: build FAILED
[warden] ERROR: the build environment exited before the build completed: build VM "warden-build-k9hn0prm" powered off without reporting an exit code; see C:\Users\jeff\buildwarden-loop\.scratch\r36\out\case2log\build-output.log for the last thing the guest printed
  To fix: see C:\Users\jeff\buildwarden-loop\.scratch\r36\out\case2log\build-output.log for the last thing the build printed
exit 1 in 60s
total 511
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:49 .
drwxr-xr-x 1 jeff 197611      0 Dec 29 17:48 ..
-rw-r--r-- 1 jeff 197611    369 Dec 29 17:48 build-output.log
-rw-r--r-- 1 jeff 197611    921 Dec 29 17:49 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 29 17:48 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 29 17:48 environment.json
-rw-r--r-- 1 jeff 197611    618 Dec 29 17:49 ledger.zst
-rw-r--r-- 1 jeff 197611  14157 Dec 29 17:48 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 29 17:48 upstream-roots.pem
== inspect: R/A/warden.exe inspect R/out/case2log
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    hyperv windows/amd64 gen2
    disk     26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx  10.9 GB  sha256:2d175924c8e6  url https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx
    disk     windows-server-2025-20261226T044714Z.vhdx  2.3 GB  sha256:56272f055219  prepared by warden 2417d7c from 3 input(s)
    seed     3 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (1793 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 2 records, 1 requests, 1.8 KB audited
  SIGNATURES: ✅ All 3 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 1s
```

## Output: after

```
== clean: R/A/warden.exe clean --driver C:\Users\jeff\buildwarden-loop\.scratch\r36\drv\dist\warden-driver-hyperv.exe
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 0s
VMs: podman-machine-default
Switches: warden-dev-0, warden-dev-1, Default Switch, WSL (Hyper-V firewall), warden-dev-nat
warden processes: 53328
```

## relay.log of case2, without the certificates

```
init: keys from the relay seed: warden.seed warden.net warden.nat_ip warden.nat_prefix warden.nat_gw warden.claim_token
init: build-if=eth0 up, with no address: the claim's build_link gives it
init: nat-if=eth1 192.168.250.2 (static)
init: firewall: nf_tables
init: firewall set
init: nat-if=eth1 announced to its gateway 192.168.250.1
2026-12-30T01:45:47.861Z INFO relay 1.0.0-dev.1 started: mode vm, claim address 192.168.250.2:8301, build interface eth0
2026-12-30T01:45:52.820Z INFO claimed: collector the tunnel, capture none
2026-12-30T01:45:52.821Z INFO resolvers from the claim: 8.8.8.8, 8.8.4.4
2026-12-30T01:45:52.963Z INFO relay address 100.127.255.253, build link 100.127.255.252/30
2026-12-30T01:45:52.963Z INFO upstream exceptions: none
2026-12-30T01:45:52.963Z INFO wait at completion: none
2026-12-30T01:45:52.963Z INFO CA: RSA 2048, leaves ECDSA P-256, valid 2026-12-30T00:45:52Z to 2026-12-31T02:45:52Z, SHA-256 1ce21ee819362329860e06728b8e61fc7615ebfe514616b3528143a6e5fff844
```
