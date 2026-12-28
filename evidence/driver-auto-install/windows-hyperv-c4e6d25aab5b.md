# driver-auto-install: validate/windows-hyperv at buildwarden c4e6d25aab5b: pass

Session `windows-desktop.attended-20261228T231041Z`, 2026-12-28 23:10 to 23:25Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11
Pro 10.0.26300, Git Bash). Worktree detached at c4e6d25aab5b6980dc1d701bf40aa3426b0a4616 (PR 223). `make build`: exit 0,
`go test ./...`: exit 0. `warden.exe` was copied alone to an empty directory; no `warden-driver-*` on `PATH`;
`WARDEN_DRIVER_DIR` an empty directory of the round. `BuildWardenHyperVService` was installed and running (protocol 3,
version dev, from the driver's own earlier round). The registry is the published one.

**One setting beside the cases': `--network warden-dev` on each build.** This host has the durable network `warden-dev`,
made by `warden setup`. Without the setting the downloaded driver refuses, naming the NAT and the fix, exit 1: the first
build below, c1. That is the driver's own rule and this host's state, not the download, which had passed.

## Result: cases 1 to 6, 13 and 14 pass

1. `driver which`: hyperv `fits (would download 1.0.0-dev.1 from https://buildwarden.github.io/buildwarden-registry)`.
   `doctor`: exit 1 with `warden driver install hyperv`. `clean`: exit 0. The folder is empty after each. The build
   downloads, installs and passes (c1n). The file's SHA-256 is the entry's, 9759fc85..., and `driver.json` has
   `installed_from` with the registry, the address and the digest.
2. `WARDEN_REGISTRIES=https://registry.invalid`, installed: passes, no `registry:` line, no `installed_from`.
3. `install = "never"`: exit 1 with `warden driver install hyperv`, the folder empty. That line installs it, and the build
   then passes with the setting still there.
4. The folder empty and the registry of 2: exit 1 with `https://registry.invalid/drivers/vz.json: no such host` and the
   fix. The folder is empty. The address is vz's, the first name in the order.
5. A directory with the published entry, its digest's first digit changed: exit 1 with both digests. The folder holds
   only `.lock`. The directory also had the published `vz.json`, unchanged.
6. Two builds at once: one `downloading` line, the other waits and says `is installed now, by another warden: using it`.
   Both pass.
13. hyperv is picked. A watcher saw the file run from `.install-<n>\\`, then the name `warden-driver-hyperv.exe` appear in the
    folder, then the run from there: 23:16:07.233, .259 and .270 (local time 15:16) in case 1, and the same order in case
    6. The process is taken to be `describe`: the watcher has its path, not its arguments, and `checkFetched` in
    `driverinstall.go` runs describe there.
14. `driver which --guest linux`: exit 1 with a reason for each of the seven drivers.

After the round: no VM, switch or process of it is left, and the user's own drivers folder does not exist, as before.

## lib.sh

```
O=/c/Users/jeff/buildwarden-loop/.scratch/r33; OW=$(cygpath -m $O); A=$O/A
export WARDEN_DRIVER_DIR=$(cygpath -w $O/D); unset WARDEN_REGISTRIES WARDEN_DRIVER_INSTALL WARDEN_CONFIG; cd $O/p
# r <name> <command...>: command, output, exit code and seconds
r() { local n=$1 s; shift; s=$(date +%s); echo "== $n: $(echo "$*" | sed "s|$OW|R|g; s|$O|R|g")"; "$@" 2>&1 | tr -d '\r' | sed 's/\x1b\[[0-9;]*m//g'; echo "exit ${PIPESTATUS[0]} in $(( $(date +%s)-s ))s"; }
d() { echo "D: [$(cd $O/D && find . -mindepth 1 | sort | tr '\n' ' ')]"; }
empty() { rm -rf $O/D; mkdir $O/D; d; }
dj() { echo "-- out/$1/driver.json"; cat $O/out/$1/driver.json 2>/dev/null || echo "none"; echo; }
b() { local n=$1; shift; r $n $A/warden.exe build --script build.ps1 -o $OW/out/$n "$@"; }
```

## lib2.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r33/lib.sh
b() { local n=$1; shift; r $n $A/warden.exe build --network warden-dev --script build.ps1 -o $OW/out/$n "$@"; }
watch() { rm -f $O/stopw; powershell -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w $O/watch.ps1)" -Dir "$WARDEN_DRIVER_DIR" -Out "$(cygpath -w $O/$1)" -Stop "$(cygpath -w $O/stopw)" & sleep 2; }
unwatch() { touch $O/stopw; wait; }
```

## watch.ps1

```
param($Dir,$Out,$Stop)
# files by one loop; processes by name, quickly, in the same loop
$last=''; $seen=@{}; $sw=[Diagnostics.Stopwatch]::StartNew(); $rows=New-Object Collections.ArrayList
while (-not [IO.File]::Exists($Stop) -and $sw.Elapsed.TotalSeconds -lt 900) {
  foreach ($p in [Diagnostics.Process]::GetProcessesByName('warden-driver-hyperv')) { if (-not $seen[$p.Id]) { $seen[$p.Id]=1
    $t=(Get-Date).ToString('HH:mm:ss.fff'); $f=''; try { $f=$p.MainModule.FileName } catch { $f='?' }; [IO.File]::AppendAllText($Out,"$t process $($p.Id): $f`n") } }
  $now=''; try { $now=([IO.Directory]::GetFileSystemEntries($Dir,'*',[IO.SearchOption]::AllDirectories) | ForEach-Object { $_.Substring($Dir.Length) }) -join ' ' } catch {}
  if ($now -ne $last) { [IO.File]::AppendAllText($Out,"$((Get-Date).ToString('HH:mm:ss.fff')) files: [$now]`n"); $last=$now }
}
```

## Output: c1a

```
== c1-which: R/A/warden.exe driver which
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
  vz           runs on darwin/arm64, not windows/amd64
  hyperv       fits (would download 1.0.0-dev.1 from https://buildwarden.github.io/buildwarden-registry)
  firecracker  not considered
  qemu         not considered
  finch        not considered
  podman       not considered
  docker       not considered
exit 0 in 1s
D: []
== c1-doctor: R/A/warden.exe doctor
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: doctor checks an installed driver, and hyperv is not installed: a build here would download hyperv 1.0.0-dev.1
  To fix: `warden driver install hyperv`, then `warden doctor`
exit 1 in 0s
D: []
== c1-clean: R/A/warden.exe clean
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] no installed driver fits vm:windows/amd64 (this machine's own), so there are no builds to clean up after; name a driver to clean up after its builds
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 0s
D: []
== c14-which-linux: R/A/warden.exe driver which --guest linux
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: none for vm:linux/amd64 (driver: first that fits; guest: --guest)
  vz           runs on darwin/arm64, not windows/amd64
  hyperv       runs vm:windows/amd64, not vm:linux/amd64
  firecracker  runs on linux/amd64, not windows/amd64
  qemu         runs on darwin/arm64, linux/amd64, linux/arm64, not windows/amd64
  finch        runs container:linux/amd64, not vm:linux/amd64
  podman       runs container:linux/amd64, not vm:linux/amd64
  docker       runs container:linux/amd64, not vm:linux/amd64
[warden] ERROR: no driver fits vm:linux/amd64 (--guest):
  vz: runs on darwin/arm64, not windows/amd64
  hyperv: runs vm:windows/amd64, not vm:linux/amd64
  firecracker: runs on linux/amd64, not windows/amd64
  qemu: runs on darwin/arm64, linux/amd64, linux/arm64, not windows/amd64
  finch: runs container:linux/amd64, not vm:linux/amd64
  podman: runs container:linux/amd64, not vm:linux/amd64
  docker: runs container:linux/amd64, not vm:linux/amd64
  To fix: install what one of them lacks, ask for another guest with --guest, or name a driver with --driver; a container build is --guest container:linux
exit 1 in 1s
D: []

```

## Output: c1b

```
== c1: R/A/warden.exe build --script build.ps1 -o R/out/c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
[warden] input: script build.ps1 (--script)
[warden] driver hyperv: this host already has the NAT warden-dev-nat, and no durable network is configured, so the service's own NAT cannot be made
[warden] ERROR: this host already has the NAT warden-dev-nat, and no durable network is configured, so the service's own NAT cannot be made
  To fix: if warden setup made it, set [driver.hyperv] network = "<its name without -nat>" (or pass --network); otherwise remove it from an elevated shell (Remove-NetNat -Name warden-dev-nat) once nothing uses it
exit 1 in 3s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c1/driver.json
none

9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13 */c/Users/jeff/buildwarden-loop/.scratch/r33/D/warden-driver-hyperv.exe
      "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe#sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
== c1-inspect: R/A/warden.exe inspect R/out/c1
error: open C:/Users/jeff/buildwarden-loop/.scratch/r33/out/c1: The system cannot find the path specified.
exit 1 in 0s
== c1-doctor-after: R/A/warden.exe doctor
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
host CA certificates: 177 to send (31 from the user's ROOT store, 146 from Windows' full list); 375 left out
build link 100.127.255.252/30 (default)
build link: no host interface overlaps it
Hyper-V hypervisor present ........... yes
Hyper-V feature enabled .............. yes
Token read ........................... current process (non-elevated)
Hyper-V Administrators ............... yes (covers: New-VM, Start-VM, Remove-VM, adapters, VHDX)
Full Administrator ................... no  (needed for: warden setup only)
Network service ...................... BuildWardenHyperVService answering, protocol 3, version dev
Earlier service WardenHyperV ......... registered (running); not used by this driver. Both can stay installed; on a host that runs both, run warden setup once and configure the durable network
Relay ................................ hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ (by the driver's default), check none, 4 CPUs, the release's memory
Guest executor ....................... embedded, buildwarden v0.7.0-dev.10
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 2.8d old, evaluation grace ends 2027-01-05 04:48Z (7.2d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ BLOCKED: this host already has the NAT warden-dev-nat, and no durable network is configured, so the service's own NAT cannot be made
    -> if warden setup made it, set [driver.hyperv] network = "<its name without -nat>" (or pass --network); otherwise remove it from an elevated shell (Remove-NetNat -Name warden-dev-nat) once nothing uses it

Not ready: this host already has the NAT warden-dev-nat, and no durable network is configured, so the service's own NAT cannot be made
exit 1 in 2s

```

## Output: c1c

```
## case 1 again, the network of this machine named
== c1n: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c1n
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r33/out/c1n)
exit 0 in 50s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c1n/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r33\\D\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe",
    "digest": "sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
  }
}

9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13 */c/Users/jeff/buildwarden-loop/.scratch/r33/D/warden-driver-hyperv.exe
== c1n-inspect: R/A/warden.exe inspect R/out/c1n
════════════════════════════════════════════════════════════════════════════════
  LEDGER  scheme=ed25519-sha512  hashes=[blake2b_256 sha256 sha1 md5]  ✅
  ENVIRONMENT  vm-disk-chain/v1  payload verified
    hyperv windows/amd64 gen2
    disk     26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx  10.9 GB  sha256:2d175924c8e6  url https://software-static.download.prss.microsoft.com/dbazure/888969d5-f34g-4e03-ac9d-1f9786c66749/26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx
    disk     windows-server-2025-20261226T044714Z.vhdx  2.3 GB  sha256:56272f055219  prepared by warden 2417d7c from 3 input(s)
    seed     3 per-build files
════════════════════════════════════════════════════════════════════════════════
✅ ENVIRONMENT  (1791 bytes)
✅ GET /bootstrap (39 bytes)
✅ GET /build-script (92 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 6 records, 3 requests, 1.9 KB audited
  SIGNATURES: ✅ All 7 signatures valid
  COMPLETENESS: ✅ All channels closed
════════════════════════════════════════════════════════════════════════════════
exit 0 in 1s

```

## Output: watch1

```
15:16:06.786 files: [\.install-1015790634 \.lock]
15:16:06.875 files: [\.install-1015790634 \.lock \.install-1015790634\warden-driver-hyperv.exe]
15:16:07.233 process 67776: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\.install-1015790634\warden-driver-hyperv.exe
15:16:07.259 files: [\.lock \warden-driver-hyperv.exe]
15:16:07.270 process 68648: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:16:07.345 process 68240: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:16:09.404 process 16280: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe

```

## Output: c2-5

```
## 2
D: [./.lock ./warden-driver-hyperv.exe ]
== c2: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c2
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r33/out/c2)
exit 0 in 49s
D: [./.lock ./warden-driver-hyperv.exe ]
0
-- out/c2/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r33\\D\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": []
}

## 3
D: []
[drivers]
install = "never"
== c3-never: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c3-never
[warden] ERROR: no installed driver fits vm:windows/amd64 (this machine's own), and [drivers] install is "never" in C:\Users\jeff\buildwarden-loop\.scratch\r33\p\warden.toml:
  vz: not installed
  hyperv: not installed
  firecracker: not installed
  qemu: not installed
  finch: not installed
  podman: not installed
  docker: not installed
  To fix: `warden driver install hyperv`, which runs vm:windows/amd64
exit 1 in 0s
D: []
ls: cannot access '/c/Users/jeff/buildwarden-loop/.scratch/r33/out/c3-never': No such file or directory
== c3-line: R/A/warden.exe driver install hyperv
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r33\p\warden.toml (found in the working directory)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
exit 0 in 1s
D: [./.lock ./warden-driver-hyperv.exe ]
== c3-after: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c3-after
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r33\p\warden.toml (found in the working directory)
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r33/out/c3-after)
exit 0 in 48s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c3-after/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r33\\D\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": []
}

## 4
D: []
build.ps1
== c4: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c4
[warden] ERROR: no installed driver fits vm:windows/amd64 (this machine's own): https://registry.invalid/drivers/vz.json: no such host
  To fix: connect this machine to the network, set WARDEN_REGISTRIES to a registry it can reach, which can be a directory, or install the driver ahead of time with `warden driver install`
exit 1 in 0s
D: []
ls: cannot access '/c/Users/jeff/buildwarden-loop/.scratch/r33/out/c4': No such file or directory
## 5
D: []
#sha256:8759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
published entry for vz: 200
the directory: hyperv.json vz.json 
== c5: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c5
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: C:\Users\jeff\buildwarden-loop\.scratch\r33\reg
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] ERROR: hyperv 1.0.0-dev.1 for windows/amd64: https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe: its SHA-256 is 9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13, and the registry lists 8759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13
  To fix: tell the registry's operator; nothing was installed
exit 1 in 1s
D: [./.lock ]
ls: cannot access '/c/Users/jeff/buildwarden-loop/.scratch/r33/out/c5': No such file or directory

```

## Output: c6

```
D: []
## 6
== c6a: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c6a
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] another warden is changing C:\Users\jeff\buildwarden-loop\.scratch\r33\D: waiting for it
[warden] hyperv 1.0.0-dev.1 is installed now, by another warden: using it
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r33/out/c6a)
exit 0 in 53s
== c6b: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c6b
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r33/out/c6b)
exit 0 in 61s
downloading lines: 1
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c6a/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r33\\D\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": []
}

-- out/c6b/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r33\\D\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe",
    "digest": "sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
  }
}


```

## Output: watch6

```
15:18:55.138 files: [\.lock]
15:18:56.610 files: []
15:18:57.669 files: [\.install-2065725035 \.lock]
15:18:57.749 files: [\.install-2065725035 \.lock \.install-2065725035\warden-driver-hyperv.exe]
15:18:58.103 process 66960: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\.install-2065725035\warden-driver-hyperv.exe
15:18:58.119 files: [\.install-2065725035 \.lock \warden-driver-hyperv.exe]
15:18:58.130 process 50332: 
15:18:58.135 files: [\.lock \warden-driver-hyperv.exe]
15:18:58.220 process 38452: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:18:58.221 process 48124: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:18:58.258 process 66852: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:18:58.338 process 59804: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:19:00.279 process 68720: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe
15:19:00.369 process 15864: C:\Users\jeff\buildwarden-loop\.scratch\r33\D\warden-driver-hyperv.exe

```

## Output: clean

```
== clean-after: R/A/warden.exe clean --driver hyperv
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 1s

```
