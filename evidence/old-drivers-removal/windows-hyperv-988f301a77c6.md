# old-drivers-removal: validate/windows-hyperv at buildwarden 988f301a77c6: pass

Session `windows-desktop.attended-20261229T023732Z`, 2026-12-29 from 02:37Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11 Pro
10.0.26300, Git Bash). Worktree detached at 988f301a77c6bf8e68d8e471872b7afc4c528703 (PR 224). `warden.exe` was copied
alone to an empty folder, with an empty `WARDEN_DRIVER_DIR` and no `warden-driver-*` on `PATH`. The build has
`--network warden-dev`, this host's durable network. buildwarden-specs PR 35 and buildwarden-relay PR 35 are not run by
these cases: the driver carries the released relay 1.0.0-dev.1 and agent v0.7.0-dev.10.

1. `make build`: exit 0. `make test`: exit 0, no failure.
2. `build --script build.ps1`: downloads the separate Hyper-V driver 1.0.0-dev.1 and passes; all 7 signatures valid;
   `clean` then finds nothing, and no VM, switch or process of the build is left.
3. `hyperv service`: with no driver, `unknown command "hyperv" for "warden"`; with the separate driver, `the driver
   "hyperv" has no commands of its own`. Exit 1 for both, as the design says.
4. Jeff ran `sc.exe stop WardenHyperV` and `sc.exe delete WardenHyperV` in an elevated shell on 2026-12-29, before 14:25Z.
   `sc.exe query WardenHyperV` now says 1060, no such service, and the driver's `doctor`, which showed `Earlier service
   WardenHyperV ... registered (running)` before, no longer has that line and says `ok`. `BuildWardenHyperVService` runs,
   and the network `warden-dev` with its NAT is still there.

After the removal, a second build (c4, beyond the cases) passes: exit 0, all 9 signatures valid, nothing left running.
Its ledger has one channel left open, so `inspect` says `COMPLETENESS: 1 unclosed channels`: a request of the guest's own
Windows, to displaycatalog.mp.microsoft.com for Microsoft.DesktopAppInstaller, that had no answer in the ledger when the
build ended. The script makes no request. The build before the removal had no such request.

Beside the cases: `image list` shows the driver's base and prepared images, exit 0.

## sc.exe, before

```

SERVICE_NAME: WardenHyperV 
        TYPE               : 10  WIN32_OWN_PROCESS  
        STATE              : 4  RUNNING 
                                (STOPPABLE, NOT_PAUSABLE, ACCEPTS_SHUTDOWN)
        WIN32_EXIT_CODE    : 0  (0x0)
        SERVICE_EXIT_CODE  : 0  (0x0)
        CHECKPOINT         : 0x0
        WAIT_HINT          : 0x0

SERVICE_NAME: BuildWardenHyperVService 
        TYPE               : 10  WIN32_OWN_PROCESS  
        STATE              : 4  RUNNING 
                                (STOPPABLE, NOT_PAUSABLE, ACCEPTS_SHUTDOWN)
        WIN32_EXIT_CODE    : 0  (0x0)
        SERVICE_EXIT_CODE  : 0  (0x0)
        CHECKPOINT         : 0x0
        WAIT_HINT          : 0x0
```

## lib.sh

```
O=/c/Users/jeff/buildwarden-loop/.scratch/r35; OW=$(cygpath -m $O); A=$O/A; Q=https://registry.invalid
unset WARDEN_REGISTRIES WARDEN_DRIVER_INSTALL WARDEN_CONFIG
# use <track>: the track's own driver folder $D and working directory, with build.ps1
use() { D=$O/D-$1; mkdir -p $D $O/p-$1; cp $O/p/build.ps1 $O/p-$1/; cd $O/p-$1; export WARDEN_DRIVER_DIR=$(cygpath -w $D); }
# r <name> <command...>: command, output, exit code and seconds
r() { local n=$1 s; shift; s=$(date +%s); echo "== $n: $(echo "$*" | sed "s|$OW|R|g; s|$O|R|g")"; "$@" 2>&1 | tr -d '\r' | sed 's/\x1b\[[0-9;]*m//g'; echo "exit ${PIPESTATUS[0]} in $(( $(date +%s)-s ))s"; }
d() { echo "D: [$(cd $D && find . -mindepth 1 | sort | tr '\n' ' ')]"; }
empty() { rm -rf $D; mkdir $D; d; }
dj() { echo "-- out/$1/driver.json"; cat $O/out/$1/driver.json 2>/dev/null || echo "none"; echo; }
b() { local n=$1; shift; r $n $A/warden.exe build --network warden-dev --script build.ps1 -o $OW/out/$n "$@"; }
watch() { rm -f $O/stopw; powershell -NoProfile -ExecutionPolicy Bypass -File "$(cygpath -w $O/watch.ps1)" -Dir "$WARDEN_DRIVER_DIR" -Out "$(cygpath -w $O/$1)" -Stop "$(cygpath -w $O/stopw)" & W=$!; sleep 2; }
unwatch() { touch $O/stopw; wait $W; }
```

## t.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r35/lib.sh; use 1; empty
echo "## 3, no driver installed"; r hyperv-service $A/warden.exe hyperv service; d
echo "## 2"; b c2; d; dj c2; r inspect $A/warden.exe inspect $OW/out/c2
echo "## 3, the separate driver installed"; r hyperv-service-2 $A/warden.exe hyperv service
echo "## 4, before"; r doctor $A/warden.exe doctor --network warden-dev; r image-list $A/warden.exe image list; r clean $A/warden.exe clean --driver hyperv
```

## Output

```
D: []
## 3, no driver installed
== hyperv-service: R/A/warden.exe hyperv service
[warden] ERROR: unknown command "hyperv" for "warden"
  To fix: see 'warden --help'
exit 1 in 0s
D: []
## 2
== c2: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c2
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r35\D-1\warden-driver-hyperv.exe
[warden] input: script build.ps1 (--script)
old-drivers-removal ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r35/out/c2)
exit 0 in 56s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c2/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r35\\D-1\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe",
    "digest": "sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
  }
}

== inspect: R/A/warden.exe inspect R/out/c2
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
exit 0 in 0s
## 3, the separate driver installed
== hyperv-service-2: R/A/warden.exe hyperv service
[warden] ERROR: the driver "hyperv" has no commands of its own
exit 1 in 0s
## 4, before
== doctor: R/A/warden.exe doctor --network warden-dev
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
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 2.9d old, evaluation grace ends 2027-01-05 04:48Z (7.1d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
exit 0 in 2s
== image-list: R/A/warden.exe image list
hyperv  windows  base     C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx (UNPINNED)
hyperv  windows  prepared windows-server-2025-20261226T044714Z.vhdx, 2.9d old, evaluation grace ends 2027-01-05 04:48Z (7.1d left)
hyperv  windows  older    C:\Users\jeff\AppData\Local\buildwarden\hyperv\images\prepared\windows-server-2025-20261218T204310Z.vhdx (deleted by the next prepare)
exit 0 in 1s
== clean: R/A/warden.exe clean --driver hyperv
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 1s
```

## t4.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r35/lib.sh; D=$O/D-1; cd $O/p-1; export WARDEN_DRIVER_DIR=$(cygpath -w $D); export MSYS_NO_PATHCONV=1
echo "## 4, after"; r sc-old sc.exe query WardenHyperV; r sc-new sc.exe query BuildWardenHyperVService; unset MSYS_NO_PATHCONV
r doctor $A/warden.exe doctor --network warden-dev
b c4; r inspect $A/warden.exe inspect $OW/out/c4; r clean $A/warden.exe clean --driver hyperv
powershell -NoProfile -Command "'VMs: ' + ((Get-VM).Name -join ', '); 'Switches: ' + ((Get-VMSwitch).Name -join ', '); 'NATs: ' + ((Get-NetNat).Name -join ', '); 'warden processes: ' + ((Get-Process -Name '*warden*').Id -join ', ')"
```

## Output: case 4, after the removal

```
## 4, after
== sc-old: sc.exe query WardenHyperV
[SC] EnumQueryServicesStatus:OpenService FAILED 1060:

The specified service does not exist as an installed service.

exit 36 in 0s
== sc-new: sc.exe query BuildWardenHyperVService

SERVICE_NAME: BuildWardenHyperVService 
        TYPE               : 10  WIN32_OWN_PROCESS  
        STATE              : 4  RUNNING 
                                (STOPPABLE, NOT_PAUSABLE, ACCEPTS_SHUTDOWN)
        WIN32_EXIT_CODE    : 0  (0x0)
        SERVICE_EXIT_CODE  : 0  (0x0)
        CHECKPOINT         : 0x0
        WAIT_HINT          : 0x0
exit 0 in 0s
== doctor: R/A/warden.exe doctor --network warden-dev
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
Relay ................................ hyperv-vm/v1 from https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/ (by the driver's default), check none, 4 CPUs, the release's memory
Guest executor ....................... embedded, buildwarden v0.7.0-dev.10
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 3.4d old, evaluation grace ends 2027-01-05 04:48Z (6.6d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
exit 0 in 3s
== c4: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c4
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] input: script build.ps1 (--script)
old-drivers-removal ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r35/out/c4)
exit 0 in 57s
== inspect: R/A/warden.exe inspect R/out/c4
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
✅ UNCLOSED GET https://displaycatalog.mp.microsoft.com/v7.0/products/lookup?fieldsTemplate=InstallAgent&market=US&languages=en-US,en,neutral&alternateId=PackageFamilyName&value=Microsoft.DesktopAppInstaller_8wekyb3d8bbwe (0 bytes)

════════════════════════════════════════════════════════════════════════════════
  SUMMARY: 8 records, 4 requests, 2.2 KB audited
  SIGNATURES: ✅ All 9 signatures valid
  COMPLETENESS: ❌ 1 unclosed channels
════════════════════════════════════════════════════════════════════════════════
exit 0 in 0s
== clean: R/A/warden.exe clean --driver hyperv
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 1s
VMs: podman-machine-default
Switches: warden-dev-0, warden-dev-1, Default Switch, WSL (Hyper-V firewall), warden-dev-nat
NATs: warden-dev-nat
warden processes: 53328
```
