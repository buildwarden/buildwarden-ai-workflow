# executor-initialize-conformance: validate/windows-hyperv at buildwarden 084d2fbc738a: pass

Session `windows-desktop.attended-20261230T164433Z`, 2026-12-30 16:44 to 16:55Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11 Pro
10.0.26300, Git Bash). buildwarden at 084d2fbc738a2b3c090a9b65ff284b3884179388 (PR 226), buildwarden-specs at
144c4ab696eec161fa356505f531a01e1988b41c (PR 37, read only). `make build` and `make test` in buildwarden: exit 0.

The driver is buildwarden-driver-hyperv 2818df5, built in scratch folders with a `go.work` that takes the kit and the
agent from the buildwarden checkout; all copies carry the same agent, SHA-256 8b4c32a18138.... Nothing was committed.
Each build has `--network warden-dev`, this host's durable network.

## Result: cases 1 and 2 pass

1. The build passes, exit 0, all signatures valid, all channels closed. The relay's certificate is in
   `LocalMachine\Root`; HTTPS to example.com through the system's trust gives 200. The hosts file has the two relay
   lines and no added empty line; in a further build whose boot script first copied the file, it is that copy but for the
   agent's two lines, by SHA-256. **This is the second run of the case**: see below.
2. The hosts file read-only before the agent ran: the build stops, exit 1, no script fetched, and **its output now names
   the step** (it did not at 75a13f36e242):

       warden-io: network config: C:\Windows\System32\drivers\etc\hosts: Access is denied.
       warden: build FAILED (exit code 1)

   The same line is in `build-output.log`, which now exists.

Beyond the cases, a certificate that cannot be written: `warden-io: setup: CA install:
C:\ProgramData\warden\warden-ca.pem: The system cannot find the path specified.`, exit 1, no script fetched. No failing DNS
step was tried.

## Case 1's first run failed in the driver, before its guest started

Cases 1 and 2 first ran side by side. Case 1 stopped, exit 1, at `attaching and starting the build VM`:
`Get-VMNetworkAdapter : Hyper-V encountered an error trying to access an object on computer 'BALROG' because the object
was not found. The object might have been deleted.` The whole message is in the output "case1-first" below. The agent
never ran, so this says nothing of this item. The case was repeated alone and passed; the later builds ran one at a time.

Likely cause, not reproduced: `segmentScript` (`internal/hyperv/provision.go`, near line 361) runs
`Get-VMNetworkAdapter -All`, over every VM of the host, and stops on any error, so a VM of another build that is deleted
meanwhile ends this build. Case 2's build completed at 16:47:44Z and was cleaned up by 16:47:52Z; case 1 had claimed its
relay at about 16:47:38Z. The code is the driver's trunk, which this item does not change.

After the round `clean` finds nothing, and no VM, switch or process of it is left.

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

## lib.sh

```
O=/c/Users/jeff/buildwarden-loop/.scratch/r37; OW=$(cygpath -m $O); A=$O/A; Q=https://registry.invalid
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
O=/c/Users/jeff/buildwarden-loop/.scratch/r37; d=$1
printf 'go 1.26.3\n\nuse (\n\t../%s\n\t../../buildwarden/buildwarden/executor-initialize-conformance\n)\n' $d > $O/ws-$d/go.work
(cd $O/$d && make driver GOWORK="$(cygpath -m $O)/ws-$d/go.work" VERSION=scratch-$d) > $O/mk-$d.log 2>&1; echo "$d $?"; tail -2 $O/mk-$d.log
```

## t.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r37/lib.sh; use $1; b $1 $2; ls -la $O/out/$1; r inspect $A/warden.exe inspect $OW/out/$1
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

## Output: case1-first

```
== case1: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r37\drv\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/case1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
[warden] driver hyperv: attaching and starting the build VM warden-build-rlfl9d2q: powershell: Get-VMNetworkAdapter : Hyper-V encountered an error trying to access an object on computer 'BALROG' because the object 
was not found. The object might have been deleted. Verify that the Virtual Machine Management service on the computer 
is running.
At line:17 char:17
+         $on = @(Get-VMNetworkAdapter -All |
+                 ~~~~~~~~~~~~~~~~~~~~~~~~~
    + CategoryInfo          : ObjectNotFound: (:) [Get-VMNetworkAdapter], VirtualizationException
    + FullyQualifiedErrorId : ObjectNotFound,Microsoft.HyperV.PowerShell.Commands.GetVMNetworkAdapter
warden: build FAILED
[warden] ERROR: driver "hyperv" (C:\Users\jeff\buildwarden-loop\.scratch\r37\drv\dist\warden-driver-hyperv.exe): attaching and starting the build VM warden-build-rlfl9d2q: powershell: Get-VMNetworkAdapter : Hyper-V encountered an error trying to access an object on computer 'BALROG' because the object 
was not found. The object might have been deleted. Verify that the Virtual Machine Management service on the computer 
is running.
At line:17 char:17
+         $on = @(Get-VMNetworkAdapter -All |
+                 ~~~~~~~~~~~~~~~~~~~~~~~~~
    + CategoryInfo          : ObjectNotFound: (:) [Get-VMNetworkAdapter], VirtualizationException
    + FullyQualifiedErrorId : ObjectNotFound,Microsoft.HyperV.PowerShell.Commands.GetVMNetworkAdapter

  This is a bug in the driver "hyperv" (C:\Users\jeff\buildwarden-loop\.scratch\r37\drv\dist\warden-driver-hyperv.exe) version scratch-drv; report it at https://github.com/buildwarden/buildwarden-driver-hyperv/issues/new

exit 1 in 57s
total 510
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:47 .
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:47 ..
-rw-r--r-- 1 jeff 197611    922 Dec 30 08:47 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    284 Dec 30 08:47 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 30 08:47 environment.json
-rw-r--r-- 1 jeff 197611    618 Dec 30 08:47 ledger.zst
-rw-r--r-- 1 jeff 197611  14157 Dec 30 08:47 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 30 08:47 upstream-roots.pem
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

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 2 records, 1 requests, 1.8 KB audited
  SIGNATURES: ✅ All 3 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 1s
```

## Output: case1

```
== case1: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r37\drv\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/case1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
ran on WIN-BKPQCTHG4JB
relay CA: CN=BuildWarden Ephemeral CA, O=BuildWarden 37D3FA97652017B7D920CD880CF3DDFA8D54E950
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
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r37/out/case1)
exit 0 in 47s
total 517
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:48 .
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:48 ..
-rw-r--r-- 1 jeff 197611   1362 Dec 30 08:48 build-output.log
-rw-r--r-- 1 jeff 197611    929 Dec 30 08:48 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    284 Dec 30 08:48 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 30 08:48 environment.json
-rw-r--r-- 1 jeff 197611   1984 Dec 30 08:48 ledger.zst
-rw-r--r-- 1 jeff 197611  14441 Dec 30 08:48 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 30 08:48 upstream-roots.pem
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
== case2: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r37\drv2\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/case2
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
warden-io: network config: C:\Windows\System32\drivers\etc\hosts: Access is denied.
warden: build FAILED (exit code 1)
exit 1 in 51s
total 511
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:47 .
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:47 ..
-rw-r--r-- 1 jeff 197611     84 Dec 30 08:47 build-output.log
-rw-r--r-- 1 jeff 197611    921 Dec 30 08:47 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 30 08:47 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 30 08:47 environment.json
-rw-r--r-- 1 jeff 197611    618 Dec 30 08:47 ledger.zst
-rw-r--r-- 1 jeff 197611  14279 Dec 30 08:47 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 30 08:47 upstream-roots.pem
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
== snapshot: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r37\drv3\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/snapshot
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
ran on WIN-BKPQCTHG4JB
relay CA: CN=BuildWarden Ephemeral CA, O=BuildWarden B252E132421FA251D563D4B084671B3B1428B632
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
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r37/out/snapshot)
exit 0 in 48s
total 517
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:49 .
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:49 ..
-rw-r--r-- 1 jeff 197611   1471 Dec 30 08:49 build-output.log
-rw-r--r-- 1 jeff 197611    920 Dec 30 08:49 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 30 08:49 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 30 08:49 environment.json
-rw-r--r-- 1 jeff 197611   1998 Dec 30 08:49 ledger.zst
-rw-r--r-- 1 jeff 197611  14442 Dec 30 08:49 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 30 08:49 upstream-roots.pem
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
== castep: R/A/warden.exe build --driver C:\Users\jeff\buildwarden-loop\.scratch\r37\drv4\dist\warden-driver-hyperv.exe --network warden-dev --script build.ps1 -o R/out/castep
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: --driver; guest: the driver's first)
[warden] input: script build.ps1 (--script)
warden-io: setup: CA install: C:\ProgramData\warden\warden-ca.pem: The system cannot find the path specified.
warden: build FAILED (exit code 1)
exit 1 in 47s
total 514
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:50 .
drwxr-xr-x 1 jeff 197611      0 Dec 30 08:49 ..
-rw-r--r-- 1 jeff 197611    110 Dec 30 08:50 build-output.log
-rw-r--r-- 1 jeff 197611    928 Dec 30 08:50 ca.cert.pem.zst
-rw-r--r-- 1 jeff 197611    286 Dec 30 08:49 driver.json
-rw-r--r-- 1 jeff 197611   1793 Dec 30 08:50 environment.json
-rw-r--r-- 1 jeff 197611    938 Dec 30 08:50 ledger.zst
-rw-r--r-- 1 jeff 197611  14279 Dec 30 08:50 relay.log
-rw-r--r-- 1 jeff 197611 487745 Dec 30 08:50 upstream-roots.pem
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

## Output: after

```
== clean: R/A/warden.exe clean --driver C:\Users\jeff\buildwarden-loop\.scratch\r37\drv\dist\warden-driver-hyperv.exe
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 1s
VMs: podman-machine-default
Switches: warden-dev-0, warden-dev-1, Default Switch, WSL (Hyper-V firewall), warden-dev-nat
warden processes: 53328
```
