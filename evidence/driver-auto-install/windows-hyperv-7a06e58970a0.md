# driver-auto-install: validate/windows-hyperv at buildwarden 7a06e58970a0: pass

Session `windows-desktop.attended-20261228T232602Z`, 2026-12-28 23:26 to 23:35Z, unattended, not elevated. Machine windows-desktop (x86_64, Windows 11
Pro 10.0.26300, Git Bash). Worktree detached at 7a06e58970a005b369f99d32838c94c05181d11b (PR 223, not moved at the end).
`make build`: exit 0, `go test ./...`: exit 0. `warden.exe` was copied alone to an empty directory; no
`warden-driver-*` on `PATH`. `BuildWardenHyperVService` installed and running (protocol 3, version dev). The registry is
the published one. Each build has `--network warden-dev`, this host's durable network, as the note allows.

The whole round was repeated. Cases 1, 2, 13 and 14 ran beside cases 3 to 5, each group with its own empty
`WARDEN_DRIVER_DIR` and working directory; case 6 ran alone.

## Result: cases 1 to 6, 13 and 14 pass

1. `driver which`: hyperv `fits (would download 1.0.0-dev.1 from ...)`. `doctor`: exit 1 with `warden driver install
   hyperv`. `clean`: exit 0. **New: `build -vh` and `build --help=true` print the help, `--version build` prints `warden
   version dev`, each exit 0.** The folder is empty after each. The build downloads, installs and passes; the file's
   SHA-256 is the entry's, 9759fc85..., and `driver.json` has `installed_from`.
2. `WARDEN_REGISTRIES=https://registry.invalid`, installed: passes, no `registry:` line, no `installed_from`.
3. `install = "never"`: exit 1 with `warden driver install hyperv`, the folder empty. That line installs it, and the build
   then passes.
4. The folder empty and the registry of 2: exit 1 with `https://registry.invalid/drivers/vz.json: no such host` and the
   fix. The folder is empty.
5. One digit of the entry's digest changed: exit 1 with both digests. The folder holds only `.lock`.
6. Two builds at once: one `downloading` line, the other waits and uses it. Both pass.
13. hyperv is picked. A watcher saw the file run from its scratch directory, then its final name appear, then the run
    from there: 23:29:42.081, .105 and .116Z in case 1, and the same order in case 6. The watcher has the process's path,
    not its arguments; `checkFetched` in `driverinstall.go` runs `describe` there.
14. `driver which --guest linux`: exit 1 with a reason for each of the seven drivers.

After the round: `clean` finds nothing, no VM, switch or process of it is left, and the user's own drivers folder does
not exist, as before.

## lib.sh

```
O=/c/Users/jeff/buildwarden-loop/.scratch/r34; OW=$(cygpath -m $O); A=$O/A; Q=https://registry.invalid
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

## t1.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r34/lib.sh; use 1; empty
echo "## 1"; r which $A/warden.exe driver which; d; r doctor $A/warden.exe doctor; d; r clean $A/warden.exe clean; d
r help-vh $A/warden.exe build -vh; d; r help-true $A/warden.exe build --help=true; d; r version $A/warden.exe --version build; d
echo "## 14"; r which-linux $A/warden.exe driver which --guest linux; d
echo "## 1, the build; 13"; watch watch1.log; b c1; unwatch; d; dj c1; sha256sum $D/*.exe; curl -fsS https://buildwarden.github.io/buildwarden-registry/drivers/hyperv.json | grep location; r inspect $A/warden.exe inspect $OW/out/c1
echo "## 2"; WARDEN_REGISTRIES=$Q b c2; d; dj c2
```

## t3.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r34/lib.sh; use 3; empty
echo "## 3"; printf '[drivers]\ninstall = "never"\n' > warden.toml; cat warden.toml; b c3-never; d; [ -e $O/out/c3-never ] && echo "output directory left"; r c3-line $A/warden.exe driver install hyperv; d; b c3-after; d; dj c3-after; rm warden.toml
echo "## 4"; empty; ls -A; WARDEN_REGISTRIES=$Q b c4; d; [ -e $O/out/c4 ] && echo "output directory left"
echo "## 5"; empty; mkdir -p $O/reg/drivers; for n in vz hyperv; do curl -fsS https://buildwarden.github.io/buildwarden-registry/drivers/$n.json -o $O/reg/drivers/$n.json; done; sed -i 's/#sha256:9759fc85/#sha256:8759fc85/' $O/reg/drivers/hyperv.json; grep -o '#sha256.*' $O/reg/drivers/hyperv.json; WARDEN_REGISTRIES=$(cygpath -w $O/reg) b c5; d; [ -e $O/out/c5 ] && echo "output directory left"; true
```

## t6.sh

```
. /c/Users/jeff/buildwarden-loop/.scratch/r34/lib.sh; use 6; empty; echo "## 6"; watch watch6.log
b c6a > $O/c6a.log 2>&1 & X=$!; b c6b > $O/c6b.log 2>&1 & Y=$!; wait $X $Y; unwatch
cat $O/c6a.log $O/c6b.log; echo "downloading lines: $(cat $O/c6a.log $O/c6b.log | grep -c '\] downloading ')"; d; dj c6a; dj c6b
r clean-after $A/warden.exe clean --driver hyperv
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

## Output: t1

```
D: []
## 1
== which: R/A/warden.exe driver which
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
  vz           runs on darwin/arm64, not windows/amd64
  hyperv       fits (would download 1.0.0-dev.1 from https://buildwarden.github.io/buildwarden-registry)
  firecracker  not considered
  qemu         not considered
  finch        not considered
  podman       not considered
  docker       not considered
exit 0 in 0s
D: []
== doctor: R/A/warden.exe doctor
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] ERROR: doctor checks an installed driver, and hyperv is not installed: a build here would download hyperv 1.0.0-dev.1
  To fix: `warden driver install hyperv`, then `warden doctor`
exit 1 in 1s
D: []
== clean: R/A/warden.exe clean
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] no installed driver fits vm:windows/amd64 (this machine's own), so there are no builds to clean up after; name a driver to clean up after its builds
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 0s
D: []
== help-vh: R/A/warden.exe build -vh
Run a build with full network auditing, on any driver.

The directory is the build context (default: the working directory).

What to build is named, never found: a Containerfile, which builds only in a
container, or a script, with the image it runs in. A script in a container
needs an image; in a VM it is optional. The first of these that names
anything is used, and nothing below it:
  - --dockerfile, --script and --image
  - WARDEN_DOCKERFILE, WARDEN_SCRIPT and WARDEN_IMAGE
  - dockerfile, script and image in [build.driver.<name>], then
    [build.guest.<os>], then [build] of warden.toml

A VM's image is a file, or a name its driver prepares, such as ubuntu:24.04.
A named image that is not on this machine yet is downloaded and prepared
before the build starts, unless --no-auto-prepare is given.

All network traffic during the build is recorded to a cryptographically
signed ledger. The output directory is printed on completion.

Usage:
  warden build [directory] [flags]

Examples:
  warden build --script build.sh
  warden build --guest container:linux --dockerfile Dockerfile
  warden build --guest container:linux --script build.sh --image alpine:3.21
  warden build --guest linux --script build.sh --image ubuntu:24.04
  warden build --guest windows --script win/build.ps1 --cpus 8 ./win

Flags:
      --auto-update         look for newer media of the build's named or default image first (VM drivers; default: [vm] auto_update)
      --build-link string   advanced: the VM drivers' relay-to-build link, a /30 (default: [vm] build_link, then 100.127.255.252/30)
      --capture string      capture payloads (none, headers, bodies, all)
      --cpus int            build VM vCPUs (VM drivers; default per driver)
      --dockerfile string   Containerfile to build, in a container only (default: WARDEN_DOCKERFILE, then dockerfile in warden.toml)
      --guest string        what the build runs in, [vm:|container:]<os>[/<arch>], such as windows or container:linux (default: WARDEN_GUEST, then [runtime] guest, then a VM of this machine's own system, or the named driver's first guest)
  -h, --help                help for build
      --image string        what the script runs in: an image reference for a container; for a VM, an image the driver prepares, such as ubuntu:24.04, or a disk image file (default: WARDEN_IMAGE, then image in warden.toml)
      --keep-vms            leave VMs, disks and the work dir in place for inspection (VM drivers)
      --memory int          build VM memory in MiB (VM drivers; default per driver)
      --no-auto-prepare     prepare no image: stop when the build's is not prepared on this machine (VM drivers; default: [vm] auto_prepare)
      --no-compress         disable zstd compression of the ledger and CA certificate
  -o, --output string       output directory for build results (default: warden-output)
  -q, --quiet               do not echo the guest build console (still captured to build-output.log)
      --script string       script to run as the build (default: WARDEN_SCRIPT, then script in warden.toml)
      --timeout string      maximum build duration (e.g., 10m, 1h)
      --tmpdir string       directory to create each build's private work dir in (default: the OS temp dir)

Global Flags:
      --color string    color output (auto, always, never)
      --config string   config file to read, the only one that is (default: WARDEN_CONFIG, then ./warden.toml if it exists)
      --driver string   driver to run: finch, podman, docker, qemu, vz, hyperv or firecracker, with @<version> for one version, or the name or path of another driver binary (default: the first installed one that fits the guest and this machine, else the first a build can download; see 'warden driver which')
  -v, --verbose         verbose output

Flags of the driver: not shown: no installed driver fits vm:windows/amd64 (this machine's own); see 'warden driver which'
exit 0 in 0s
D: []
== help-true: R/A/warden.exe build --help=true
Run a build with full network auditing, on any driver.

The directory is the build context (default: the working directory).

What to build is named, never found: a Containerfile, which builds only in a
container, or a script, with the image it runs in. A script in a container
needs an image; in a VM it is optional. The first of these that names
anything is used, and nothing below it:
  - --dockerfile, --script and --image
  - WARDEN_DOCKERFILE, WARDEN_SCRIPT and WARDEN_IMAGE
  - dockerfile, script and image in [build.driver.<name>], then
    [build.guest.<os>], then [build] of warden.toml

A VM's image is a file, or a name its driver prepares, such as ubuntu:24.04.
A named image that is not on this machine yet is downloaded and prepared
before the build starts, unless --no-auto-prepare is given.

All network traffic during the build is recorded to a cryptographically
signed ledger. The output directory is printed on completion.

Usage:
  warden build [directory] [flags]

Examples:
  warden build --script build.sh
  warden build --guest container:linux --dockerfile Dockerfile
  warden build --guest container:linux --script build.sh --image alpine:3.21
  warden build --guest linux --script build.sh --image ubuntu:24.04
  warden build --guest windows --script win/build.ps1 --cpus 8 ./win

Flags:
      --auto-update         look for newer media of the build's named or default image first (VM drivers; default: [vm] auto_update)
      --build-link string   advanced: the VM drivers' relay-to-build link, a /30 (default: [vm] build_link, then 100.127.255.252/30)
      --capture string      capture payloads (none, headers, bodies, all)
      --cpus int            build VM vCPUs (VM drivers; default per driver)
      --dockerfile string   Containerfile to build, in a container only (default: WARDEN_DOCKERFILE, then dockerfile in warden.toml)
      --guest string        what the build runs in, [vm:|container:]<os>[/<arch>], such as windows or container:linux (default: WARDEN_GUEST, then [runtime] guest, then a VM of this machine's own system, or the named driver's first guest)
  -h, --help                help for build
      --image string        what the script runs in: an image reference for a container; for a VM, an image the driver prepares, such as ubuntu:24.04, or a disk image file (default: WARDEN_IMAGE, then image in warden.toml)
      --keep-vms            leave VMs, disks and the work dir in place for inspection (VM drivers)
      --memory int          build VM memory in MiB (VM drivers; default per driver)
      --no-auto-prepare     prepare no image: stop when the build's is not prepared on this machine (VM drivers; default: [vm] auto_prepare)
      --no-compress         disable zstd compression of the ledger and CA certificate
  -o, --output string       output directory for build results (default: warden-output)
  -q, --quiet               do not echo the guest build console (still captured to build-output.log)
      --script string       script to run as the build (default: WARDEN_SCRIPT, then script in warden.toml)
      --timeout string      maximum build duration (e.g., 10m, 1h)
      --tmpdir string       directory to create each build's private work dir in (default: the OS temp dir)

Global Flags:
      --color string    color output (auto, always, never)
      --config string   config file to read, the only one that is (default: WARDEN_CONFIG, then ./warden.toml if it exists)
      --driver string   driver to run: finch, podman, docker, qemu, vz, hyperv or firecracker, with @<version> for one version, or the name or path of another driver binary (default: the first installed one that fits the guest and this machine, else the first a build can download; see 'warden driver which')
  -v, --verbose         verbose output

Flags of the driver: not shown: no installed driver fits vm:windows/amd64 (this machine's own); see 'warden driver which'
exit 0 in 0s
D: []
== version: R/A/warden.exe --version build
warden version dev
exit 0 in 0s
D: []
## 14
== which-linux: R/A/warden.exe driver which --guest linux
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
## 1, the build; 13
== c1: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c1
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-1\warden-driver-hyperv.exe
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r34/out/c1)
exit 0 in 57s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c1/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r34\\D-1\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe",
    "digest": "sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
  }
}

9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13 */c/Users/jeff/buildwarden-loop/.scratch/r34/D-1/warden-driver-hyperv.exe
      "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe#sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
== inspect: R/A/warden.exe inspect R/out/c1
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
## 2
== c2: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c2
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r34/out/c2)
exit 0 in 47s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c2/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r34\\D-1\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": []
}


```

## Output: watch1

```
15:29:39.730 process 67176: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-3\warden-driver-hyperv.exe
15:29:39.864 process 64168: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-3\warden-driver-hyperv.exe
15:29:41.631 files: [\.install-2167239084 \.lock]
15:29:41.731 files: [\.install-2167239084 \.lock \.install-2167239084\warden-driver-hyperv.exe]
15:29:42.081 process 65324: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-1\.install-2167239084\warden-driver-hyperv.exe
15:29:42.105 files: [\.lock \warden-driver-hyperv.exe]
15:29:42.116 process 32524: 
15:29:42.210 process 69544: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-1\warden-driver-hyperv.exe
15:29:44.224 process 61904: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-1\warden-driver-hyperv.exe

```

## Output: t3

```
D: []
## 3
[drivers]
install = "never"
== c3-never: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c3-never
[warden] ERROR: no installed driver fits vm:windows/amd64 (this machine's own), and [drivers] install is "never" in C:\Users\jeff\buildwarden-loop\.scratch\r34\p-3\warden.toml:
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
== c3-line: R/A/warden.exe driver install hyperv
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r34\p-3\warden.toml (found in the working directory)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-3\warden-driver-hyperv.exe
exit 0 in 1s
D: [./.lock ./warden-driver-hyperv.exe ]
== c3-after: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c3-after
[warden] config: C:\Users\jeff\buildwarden-loop\.scratch\r34\p-3\warden.toml (found in the working directory)
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r34/out/c3-after)
exit 0 in 53s
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c3-after/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r34\\D-3\\warden-driver-hyperv.exe",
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
exit 1 in 1s
D: []
## 5
D: []
#sha256:8759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
== c5: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c5
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: C:\Users\jeff\buildwarden-loop\.scratch\r34\reg
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] ERROR: hyperv 1.0.0-dev.1 for windows/amd64: https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe: its SHA-256 is 9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13, and the registry lists 8759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13
  To fix: tell the registry's operator; nothing was installed
exit 1 in 1s
D: [./.lock ]

```

## Output: t6

```
D: []
## 6
== c6a: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c6a
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] registry: https://buildwarden.github.io/buildwarden-registry
[warden] downloading hyperv 1.0.0-dev.1 for windows/amd64 from https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe
[warden] installed hyperv 1.0.0-dev.1: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r34/out/c6a)
exit 0 in 62s
== c6b: R/A/warden.exe build --network warden-dev --script build.ps1 -o R/out/c6b
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
[warden] driver: hyperv for vm:windows/amd64 (driver: first that fits; guest: this machine's own)
[warden] hyperv is not installed: downloading it ([drivers] install = "never" turns this off)
[warden] another warden is changing C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6: waiting for it
[warden] hyperv 1.0.0-dev.1 is installed now, by another warden: using it
[warden] input: script build.ps1 (--script)
driver-auto-install ran on WIN-BKPQCTHG4JB
warden: build SUCCEEDED (output: C:/Users/jeff/buildwarden-loop/.scratch/r34/out/c6b)
exit 0 in 54s
downloading lines: 1
D: [./.lock ./warden-driver-hyperv.exe ]
-- out/c6a/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r34\\D-6\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": [],
  "installed_from": {
    "registry": "https://buildwarden.github.io/buildwarden-registry",
    "location": "https://github.com/buildwarden/buildwarden-driver-hyperv/releases/download/v1.0.0-dev.1/warden-driver-hyperv-windows-amd64.exe",
    "digest": "sha256:9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13"
  }
}

-- out/c6b/driver.json
{
  "name": "hyperv",
  "version": "1.0.0-dev.1",
  "contract": 1,
  "path": "C:\\Users\\jeff\\buildwarden-loop\\.scratch\\r34\\D-6\\warden-driver-hyperv.exe",
  "sha256": "9759fc856bb129fb3b83ad6ae990bbabc9a6af5d2e55b12fa3d40e5b483f7f13",
  "found": "installed",
  "shadowed": []
}

== clean-after: R/A/warden.exe clean --driver hyperv
[warden] config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
Kept the cache (17250 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it
Nothing to clean.
exit 0 in 1s

```

## Output: watch6

```
15:31:36.156 files: [\.install-2941599309 \.lock]
15:31:36.283 files: [\.install-2941599309 \.lock \.install-2941599309\warden-driver-hyperv.exe]
15:31:36.613 process 69356: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\.install-2941599309\warden-driver-hyperv.exe
15:31:36.639 files: [\.install-2941599309 \.lock \warden-driver-hyperv.exe]
15:31:36.650 process 66616: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe
15:31:36.652 files: [\.lock \warden-driver-hyperv.exe]
15:31:36.664 process 48964: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe
15:31:36.687 process 68824: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe
15:31:36.744 process 49624: 
15:31:36.770 process 59544: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe
15:31:38.870 process 48392: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe
15:31:38.882 process 67624: C:\Users\jeff\buildwarden-loop\.scratch\r34\D-6\warden-driver-hyperv.exe

```
