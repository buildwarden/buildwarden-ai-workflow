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
