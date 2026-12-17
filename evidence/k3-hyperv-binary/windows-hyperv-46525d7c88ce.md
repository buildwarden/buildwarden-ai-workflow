# k3-hyperv-binary: windows-hyperv at 46525d7c88ce

Session `windows-desktop.attended-20261216T233317Z`, attended (Jeff at windows-desktop, elevated shell for the A
steps). `buildwarden/buildwarden-driver-hyperv`, branch `feat/k3-hyperv-binary`,
pushed head `46525d7c88ce9ca27a4815fb78590e768fd7ffe7`, worktree
`.scratch/buildwarden/buildwarden-driver-hyperv/k3-hyperv-binary` (detached at `origin/feat/k3-hyperv-binary`). First attended round
(decision 118). go1.26.3 windows/amd64. Before the round: extract-container's
container-any round ran on the machine (podman), and its podman machine was
stopped again before step 1.

## Preparation

### 1. Builds and driver list (session)

    make test        exit 0, 17 s (every package ok)
    make build       exit 0, 8 s
    make warden      exit 0, 1 s
    dist\warden.exe driver list    exit 0
      hyperv  <worktree>\dist\warden-driver-hyperv.exe  beside warden
              shadows the driver linked into warden
    where warden-driver-hyperv.exe  (none on PATH)

Logs of the three make runs are in the session's scratch directory (k3/make-*.log).

### 2. Cold host read (session)

Jeff restarted windows-desktop (boot 2026-12-17T19:05:47Z) and the round's
first command against Hyper-V or WSL, after login, was:

    dist\warden.exe doctor --driver hyperv > k3/doctor-cold.txt    exit 1 (Not ready, expected: no service, no disk, no image)

Duration: **2.30 s** (limit 20 s), read from the output file's NTFS creation
time (2026-12-17T19:09:00.0762Z, the redirection's open just before doctor
started) to its last write (19:09:02.3712Z, doctor's final line). The shell's
own timer failed (`bc` not installed), so these two timestamps are the
measurement; the Windows PowerShell log's engine start (event 400) at
19:09:00.3324Z, inside that window, is the driver's one PowerShell start.
Output:

    config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
    build link 100.127.255.252/30 (default)
    build link: no host interface overlaps it
    Hyper-V hypervisor present ........... yes
    Hyper-V feature enabled .............. yes
    Token read ........................... current process (non-elevated)
    Hyper-V Administrators ............... yes (covers: New-VM, Start-VM, Remove-VM, adapters, VHDX)
    Full Administrator ................... no  (needed for: warden setup only)
    Network service ...................... BLOCKED: the Hyper-V network service BuildWardenHyperVService is not installed; every Hyper-V build asks it for its network
        -> install it from an elevated shell: warden-hyperv-service.exe install
    Earlier service WardenHyperV ......... registered (running); not used by this driver. Both can stay installed; on a host that runs both, run warden setup once and configure the durable network
    Relay boot disk ...................... BLOCKED: not beside the driver (C:\Users\jeff\AppData\Local\Temp\claude\651878dc4f021751\813ed0f8-62ab-4d79-a25c-898c8ace4f4a\scratchpad\awf\.scratch\buildwarden\buildwarden-driver-hyperv\k3-hyperv-binary\dist)
        -> build it from this driver's source at 46525d7 (buildwarden/buildwarden-driver-hyperv: tools/relay-disk/make-disk.sh, in Git Bash, needs WSL), then put hyperv-relay-boot.vhdx and hyperv-relay-boot.link-channel in C:\Users\jeff\AppData\Local\Temp\claude\651878dc4f021751\813ed0f8-62ab-4d79-a25c-898c8ace4f4a\scratchpad\awf\.scratch\buildwarden\buildwarden-driver-hyperv\k3-hyperv-binary\dist
    Guest executor ....................... embedded, buildwarden v0.7.0-dev.6
    Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default; not created yet)
    Prepared base ........................ none (warden image prepare --driver hyperv --source <image>)
    VM lifecycle ......................... OK (by Hyper-V Administrators)
    Build network ........................ BLOCKED: this host already has the NAT warden-dev-nat, and no durable network is configured, so the service's own NAT cannot be made
        -> if warden setup made it, set [driver.hyperv] network = "<its name without -nat>" (or pass --network); otherwise remove it from an elevated shell (Remove-NetNat -Name warden-dev-nat) once nothing uses it
    
    Not ready: the Hyper-V network service BuildWardenHyperVService is not installed; every Hyper-V build asks it for its network

### 3. conformance and relay disk (session)

    make conformance    exit 0, 5.8 s
    make relay-disk     exit 0, 21.0 s
      installed dist/hyperv-relay-boot.vhdx (core=v0.7.0-dev.6 recipe=cf4a42e1f5b19635d6e8ff3e39c9a2b17bba80071a1f2888d449e1b6976f310a)

SHA-256 of dist\ (no binary of another branch, clone or release used):

    04063ba6d67effe672fe6e6ab2bb92f80e65b2df746dcba4d548be8b0576df40 *driver-conformance.exe
    d2a28a054a1339d2cfc1cd8d9e306b9598c5bc5a9c9d69ab73939b42f030eb3e *hyperv-relay-boot.link-channel
    b4c258710cf9db5f0c793a19b06fb5f0a7f519b83d5ccdf9960ad4160b2d95b9 *hyperv-relay-boot.source
    ceb92c133bc320f68830fb3ae011af247e5f68fd0e316f47375bc06345a1494f *hyperv-relay-boot.vhdx
    200b7e5de3b27dca7bdce15f58388982899bf0efe967968efd0bbdd6ee3dfc64 *warden-driver-hyperv.exe
    cb7ced635c4ba7713e3df0d080f1d34c9cb518c40d13923503014e983c769cb8 *warden-hyperv-service.exe
    2de59c5b90dd8950cfa7926ee2a04d3c26a738a166df8f3a9bfcb1209054556f *warden.exe

### 4. Host record (session, changes nothing)

    == sc.exe qc WardenHyperV
    [SC] QueryServiceConfig SUCCESS
    SERVICE_NAME: WardenHyperV
            TYPE               : 10  WIN32_OWN_PROCESS 
            START_TYPE         : 2   AUTO_START
            ERROR_CONTROL      : 0   IGNORE
            BINARY_PATH_NAME   : C:\Users\jeff\AppData\Local\warden\service\warden.exe hyperv service run
            LOAD_ORDER_GROUP   : 
            TAG                : 0
            DISPLAY_NAME       : BuildWarden Hyper-V privileged helper
            DEPENDENCIES       : 
            SERVICE_START_NAME : LocalSystem
    == sc.exe qc BuildWardenHyperVService
    [SC] OpenService FAILED 1060:
    The specified service does not exist as an installed service.
    == Get-Service
    Name          Status StartType
    ----          ------ ---------
    WardenHyperV Running Automatic
    == Get-NetNat
    Name           InternalIPInterfaceAddressPrefix
    ----           --------------------------------
    warden-dev-nat 192.168.250.0/24                
    == Get-VMSwitch
    Name                   SwitchType Id                                  
    ----                   ---------- --                                  
    Default Switch           Internal c08cb7b8-9b3c-408e-8e30-5e16a3aeb444
    warden-dev-0              Private 801b7a69-b98a-4b70-aabc-8c6165f58872
    warden-dev-1              Private de585d46-e8fd-4a19-96f4-2c9355cde11a
    warden-dev-nat           Internal 3f9e7635-c75f-42f8-9407-d1965b03394c
    WSL (Hyper-V firewall)   Internal 790e58b4-7939-4434-9358-89ae7ddbe87e
    == Get-VM
    Name                   State Id                                  
    ----                   ----- --                                  
    podman-machine-default   Off f1d9e537-19db-4847-95dd-a3f27c2e725c
    == Program Files\BuildWarden
    absent
    == store C:\Users\jeff\AppData\Local\buildwarden\hyperv
    absent
    == store C:\Users\jeff\AppData\Local\warden\hyperv
    \images	1	2026-11-21T19:04:14.5671800Z
    \images\26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx	11686379520	2026-10-30T17:56:26.9657770Z
    \images\26100.1742.amd64fre.ge_release_svc_refresh.240906-0331_server_serverdatacentereval_en-us.vhdx.sha256	65	2026-10-30T17:56:26.9670068Z
    \images\index.json	2754	2026-11-21T19:04:14.5666631Z
    \images\layers.json	2641	2026-11-21T19:04:14.5661468Z
    \images\prepared	1	2026-11-21T19:04:15.6067862Z
    \images\prepared\windows-server-2025-20261119T172521Z.vhdx	2498756608	2026-11-19T17:28:40.1333980Z
    \images\prepared\windows-server-2025-20261121T190051Z.vhdx	2324692992	2026-11-21T19:04:09.4310646Z
    \prepare.log	1055	2026-11-21T19:04:15.6067862Z
    \relay-boot.link-channel	22	2026-12-14T17:38:01.6546821Z
    \relay-boot.link-channel.prev	22	2026-12-14T17:38:01.5896795Z
    \relay-boot.source	41	2026-12-14T17:38:01.6546821Z
    \relay-boot.vhdx	119537664	2026-12-14T17:38:01.6536808Z
    \relay-boot.vhdx.prev	119537664	2026-12-14T17:38:01.5624707Z

### 5. The service (Jeff, elevated; then session)

First attended install (decision 118), from this round's build:

    elevated: True
    head: 46525d7c88ce9ca27a4815fb78590e768fd7ffe7
    dist sha256: CB7CED635C4BA7713E3DF0D080F1D34C9CB518C40D13923503014E983C769CB8
    > C:\Users\jeff\AppData\Local\Temp\claude\651878dc4f021751\813ed0f8-62ab-4d79-a25c-898c8ace4f4a\scratchpad\awf\.scratch\buildwarden\buildwarden-driver-hyperv\k3-hyperv-binary\dist\warden-hyperv-service.exe install
    Installed BuildWardenHyperVService (LocalSystem, automatic start).
      file: C:\Program Files\BuildWarden\warden-hyperv-service.exe
      sha256: cb7ced635c4ba7713e3df0d080f1d34c9cb518c40d13923503014e983c769cb8
      pipe: \\.\pipe\buildwarden-hyperv-service (protocol 3)
    exit=0  (714 ms)
    installed sha256: CB7CED635C4BA7713E3DF0D080F1D34C9CB518C40D13923503014E983C769CB8
    [SC] QueryServiceConfig SUCCESS
    SERVICE_NAME: BuildWardenHyperVService
            TYPE               : 10  WIN32_OWN_PROCESS
            START_TYPE         : 2   AUTO_START
            ERROR_CONTROL      : 1   NORMAL
            BINARY_PATH_NAME   : "C:\Program Files\BuildWarden\warden-hyperv-service.exe" run
            LOAD_ORDER_GROUP   :
            TAG                : 0
            DISPLAY_NAME       : BuildWarden Hyper-V network service
            DEPENDENCIES       :
            SERVICE_START_NAME : LocalSystem
    Name                      Status StartType
    BuildWardenHyperVService Running Automatic

Installed at head 46525d7c88ce9ca27a4815fb78590e768fd7ffe7, installed file sha256
cb7ced635c4ba7713e3df0d080f1d34c9cb518c40d13923503014e983c769cb8 (decision 116's record).
Session, non-elevated:

    dist\warden-hyperv-service.exe request ping    exit 0
    {"version":3,"ok":true,"service_version":"dev"}

### 6. make test-live (session)

    make test-live    exit 0, 4.9 s
    (verbose rerun) TestLiveDefaultImageResolves PASS: go.microsoft.com fwlink 2293215 ->
      26100.1742...serverdatacentereval_en-us.vhdx, 11686379520 bytes, Last-Modified 2024-10-16

### 8. The session's config file (decision 117)

`k3/session.toml` in the session's scratch directory:

    [driver.hyperv]
    network = "warden-dev"

### 7. The image (session)

    dist\warden.exe image list --driver hyperv    exit 0: No prepared images.

A first `image prepare` started from this session's own process refused at once:

    [warden] ERROR: the Hyper-V cache C:\Users\jeff\AppData\Local\buildwarden\hyperv is redirected by Windows app virtualization to C:\Users\jeff\AppData\Local\Packages\Claude_pzs8sxrjxfjjc\LocalCache\Local\buildwarden\hyperv, where Hyper-V cannot see it
      To fix: set [driver.hyperv] cache_dir to a folder outside AppData and prepare again, or run from a terminal that is not started by a packaged app

This **settles U23**: the session's process belongs to a packaged app (the Claude desktop app), Windows
redirects new folders it creates under %LOCALAPPDATA%, and the driver detects and names it with both
fixes. Every warden command of the round from here on runs in the app's Terminal panel (a shell not
virtualized), through `k3\w.ps1`, which stamps each output line (UTC) into `k3\logs\<name>.log`.

    dist\warden.exe image prepare --driver hyperv    exit 0 (19:16:48 - 19:43:03Z)
      downloaded 26100.1742...serverdatacentereval_en-us.vhdx (11686379520 bytes, sha256:2d175924c8e6)  22 m 57 s
      preparing windows-server-2025-20261217T193947Z.vhdx ... in VM warden-prepare-20261217t193947z (no network)
      prepared ... (sha256:52e1d7943ac1); evaluation grace ends 2026-12-27T19:40:26Z               3 m 14 s

U22: base 11.7 GB, download 22 m 57 s here, prepare 3 m 14 s; 906 GB free, room for both stores.

## Cases

### Case 1. Timing record

Measurement notes. warden prints no line for the driver's `relay-started` or `stopped` (the
`--verbose` flag adds collector lines only, and it was not passed through to 1(c)-(d) by the
session's launcher, a harness slip). So: `relay-started` is read from Hyper-V's own
event log, the relay VM's "started successfully" (Hyper-V-Worker 18500), after which the driver
sends it at once (run.go: startRelay, then host.ClaimRelay); `stopped` from the build's
SUCCEEDED line, an upper bound. PowerShell starts are the Windows PowerShell log's event 400
(driver: `-Command`; service: `-EncodedCommand`); the service's share from its Application events 10.

(a) Cold read: preparation 2, **2.30 s** (limit 20 s).

(b) One build of a one-line script (`Write-Output 'hello from k3'`), build wpt7ibsk, exit 0, SUCCEEDED:

    19:53:33.41 start
    19:54:01.35 ensure_network ok (service: took 24.625 s; made the switch warden-wpt7ibsk; found warden-dev-nat)
    19:54:08.27 collector: environment   (upper bound for relay-started: 34.9 s; limit 60 s)
    19:54:09.83 build VM created
    19:54:20.13 collector: complete exit=0
    19:54:29.59 teardown_network ok (service: took 7.982 s; removed the switch)   <- U30: 8.0 s
    19:54:29.61 build SUCCEEDED   (complete to the end: 9.5 s, upper bound for stop to stopped; limits 50 and 60 s)
    PowerShell starts: driver 11, service 13 (10 in ensure_network, 3 in teardown_network)

(c) The same build with a sleeping script, the driver ended by `Stop-Process -Force` mid-build
(build njbm0jg1, warden pid 23876, driver pid 30992), exit 1:

    19:56:16.50 kill
    19:56:17.97 Removing the VM warden-build-njbm0jg1 / warden-relay-njbm0jg1   (kill wait 1.5 s)
    19:56:25.89 teardown_network ok (service: took 7.912 s); Removing the switch warden-njbm0jg1
    19:56:28.45 Removing C:\Users\jeff\AppData\Local\Temp\warden-hyperv-njbm0jg1-2763729697
    19:56:28.47 warden: build FAILED; driver "hyperv" ended with neither stopped nor failed (the kill)
    kill to the end of warden's reap: **11.98 s** (limits 50 and 60 s); after it no warden VM or build switch.

(d) Two builds of the one-line script started together (20:15:36.58 / .59Z), both exit 0, SUCCEEDED:

    build n0v5cp18 (a): ensure_network ok 20:16:03.12 (took 24.051 s), relay VM started 20:16:08.90 -> relay-started **32.3 s**;
                        build VM 20:17:14.8; SUCCEEDED 20:17:32.6
    build 0fgtw67h (b): ensure_network ok 20:16:28.11 (took 48.776 s: queued behind a's), relay VM started 20:16:33.91
                        -> relay-started **57.3 s**; build VM 20:16:37.6; SUCCEEDED 20:16:56.8
    service events 10: ensure a 20:16:03.1, ensure b 20:16:28.1, teardown b 20:16:56.8 (8.615 s), teardown a 20:17:32.6 (7.905 s)
    PowerShell starts: driver 22, service 26

Both are inside 60 s, so per decision 122 the round goes on (U31: the second of two at once,
57.3 s, 2.7 s under the limit; its 48.8 s ensure_network is the queue decision 71 predicted).

Recorded, not judged here (the case's limit is relay-started): after its relay was running,
build a's VM came 66 s later, against about 1 s for a single build: warden's claim of the relay
waited. A diagnostic rerun (c1d2, with the relay VMs' Notes read every 0.5 s) showed the two
relays on different addresses (192.168.250.2, .3) and the same wait for both builds: relay
running 20:19:29 / about 20:19:51, build VM 20:20:29.9 / 20:20:54.8, each about 60 s. With two
builds at once, each claim took about 60 s; alone, about 1 s. Cause not established. Case 3's
two-at-once suite case and case 16 read the same path.

(e) `warden clean --driver hyperv`: exit 0, `Nothing to clean.` (Kept the cache (17196 MB, C:\Users\jeff\AppData\Local\warden); --cache removes it: warden's own, the linked copy's store).

### Case 2. What was built — pass

    go version -m dist\warden.exe     mod github.com/buildwarden/buildwarden v0.7.0-dev.6 h1:dSSrLg+...; no "=>" line
    dist\warden.exe --version         warden version v0.7.0-dev.6   (the design's `warden version` is not a command: "unknown command")
    dist\warden-driver-hyperv.exe describe    "version":"46525d7", "bug_url":"https://github.com/buildwarden/buildwarden-driver-hyperv/issues/new"
    git describe --always --dirty     46525d7   (equal; the branch reaches no tag)
    doctor (preparation 2)            Guest executor ... embedded, buildwarden v0.7.0-dev.6

### Case 3. Qualification — FAIL

From the Terminal panel, Git Bash: `make conformance-qualification CONFORMANCE_CONFIG=<k3\session.toml>`,
20:22:31 - 20:33:33Z, exit 2 (make: Error 1). The suite (dist\driver-conformance.exe, sha256
04063ba6..., unchanged by the target's rebuild) ran `--guest windows --exit-script tools/conformance/exited.ps1`.
Static tier: every case ok, 3 skipped (relay shapes, relay keys, ext: not declared). Lifecycle[windows]:

    dist/driver-conformance.exe --driver dist/warden-driver-hyperv.exe --config-file C:\Users\jeff\AppData\Local\Temp\claude\651878dc4f021751\813ed0f8-62ab-4d79-a25c-898c8ace4f4a\scratchpad\k3\session.toml --guest windows --exit-script tools/conformance/exited.ps1
    FAIL lifecycle[windows]: sequence (DRV-16, DRV-20, DRV-39, DRV-42, DRV-44, DRV-45, DRV-46, DRV-47, DRV-49): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: success (DRV-14, DRV-15, DRV-43, DRV-45): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: inputs (DRV-45): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: failure (DRV-45): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: stop (DRV-24, DRV-49): after relay: waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: end of input (DRV-50, DRV-51): after relay: waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: orphaned (DRV-51): after relay: waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: kill (DRV-24, DRV-61, DRV-C10): after relay: waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: diagnostics (DRV-45): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    FAIL lifecycle[windows]: two at once (DRV-45): waiting for relay-started: no message within 1m0s; its log:
    FAIL lifecycle[windows]: clean (DRV-27, DRV-55, DRV-58): waiting for relay-started: no message within 1m0s; its log:
    FAIL lifecycle[windows]: keep (DRV-24, DRV-49): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    skip lifecycle[windows]: shell (DRV-28, DRV-53, DRV-65, DRV-66): capabilities.shell is false
    FAIL lifecycle[windows]: exited (DRV-48): waiting for relay-started, the driver failed: map[code:internal msg:relay seed: the claim token is not 64 lowercase hex digits]
    guest windows: fail

**Cause (read, not changed):** the suite at the pin makes its claim token as `newID() + newID()`
(`CORE/conformance/driver/lifecycle.go:359`), 16 lowercase letters and digits. The driver refuses any
token that is not 64 lowercase hex digits (`internal/hyperv/relayseed.go:41-53`, `RelaySeed.Validate`,
which mirrors the relay init's own check), before it creates anything. The driver contract's
`claim_token` is a string of length 1 or more (`cmd/warden/driver-contract-v1.schema.json:436-439`;
`v1.md:472`, example `"c2VjcmV0LXRva2Vu"`), and warden's builds pass because warden's token is
`driver.RandomToken`'s 64 hex digits. So the driver, with its relay init, accepts a narrower token
than the contract gives it. `two at once` and `clean` failed differently, `waiting for relay-started:
no message within 1m0s` with an empty log; they were not looked into further.

Per the design, the failed case ends the round here; case 21 runs. Cases 4-20 were not run. The
service stays installed (decision 115).

### Case 21. End state — pass

Host record again (20:35Z), compared line by line with preparation 4: equal except
`BuildWardenHyperVService` registered and Running (`"C:\Program Files\BuildWarden\warden-hyperv-service.exe" run`,
LocalSystem, automatic) with its file under Program Files, and the driver's store
`%LOCALAPPDATA%\buildwarden\hyperv\images` (the base and `prepared\windows-server-2025-20261217T193947Z.vhdx`),
both allowed by the case. `%LOCALAPPDATA%\warden\hyperv` (the linked copy's store) is unchanged. No
`warden-prepare-*` VM, no `warden-*` VM, no build switch, no prepare running; warden processes: the
earlier service's `warden.exe` (pid 6864, since boot) and `warden-hyperv-service.exe` only.
`warden-dev-nat`, `warden-dev-0/1` unchanged.

### Also seen

- `warden build --driver hyperv <dir>` with only `build.ps1` in the directory: `nothing to build in <dir>:
  pass --script, or add build.sh or a Dockerfile` (warden at the pin), while `warden build --help` says a
  directory may hold "for VM drivers a build.sh / build.ps1". The round passed `--script`.

## Result

**fail** at case 3 (qualification): the driver refuses the suite's claim token, which the contract
allows. Preparation, case 1 (every number inside its limit; the two-at-once claim wait recorded) and
case 2 pass; case 21 passes.
