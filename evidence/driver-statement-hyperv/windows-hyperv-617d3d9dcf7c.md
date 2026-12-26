# driver-statement-hyperv, validate/windows-hyperv, at 617d3d9dcf7c: pass

Session `windows-desktop.attended-20261226T234109Z`, 2026-12-26 23:42Z on, machine windows-desktop (x86_64, Windows 11 Pro 10.0.26300). No
elevated step.

## Before the round

- Worktree detached at 617d3d9dcf7cddaa2c2fe86bb5e0f4922b03824f, clean. `make build`, `make warden`,
  `make conformance` and `make test` exit 0.
- Service: running, `request ping` answers `{"version":3,"ok":true,"service_version":"dev"}`. Its installed file's
  SHA-256 is the record's (d3b7124ef4e9...). `cmd/warden-hyperv-service`, `internal/service` and
  `specs/hyperv-service` are the same at the record's commit a02db45, at the head and on the trunk. So it is current.
- Network: this host has the durable network `warden-dev` (NAT `warden-dev-nat`, 192.168.250.0/24), beside which the
  service cannot make its own NAT. Cases 2 and 4 name it. The service's own NAT was not used in this round.

## Cases

1. `dist\warden-driver-hyperv.exe describe` exits 0, output below. `host` is `windows/amd64`, `guests` is
   `["vm:windows/amd64"]`, `external` names `BuildWardenHyperVService` and the docs/service.md page on `main`.
   `sc.exe query BuildWardenHyperVService` finds it: `STATE : 4 RUNNING`. Pass.
2. `dist\warden.exe driver list` exits 0 and shows hyperv as `dist\warden-driver-hyperv.exe`, `beside warden`,
   shadowing the linked one. `doctor --driver hyperv --network warden-dev` exits 0 and ends `ok`. Without
   `--network` it exits 1, `Not ready`, for the one reason that `this host already has the NAT warden-dev-nat, and no
   durable network is configured`: the host's state, as in hyperv-relay-vm's round. Pass.
3. `make conformance-static` exits 0, 21 `ok`. One skip: `ext with no request (DRV-34): ext is not listed`. Pass.
4. `make conformance-smoke CONFORMANCE_CONFIG=<file>`, the file holding `[driver.hyperv] network = "warden-dev"`,
   exits 0 in 715 s, 26 `ok`, `guest windows: pass`, lines below. The one skip is `ext` again. Pass.
5. NAT, switches, VMs and vEthernet addresses are the same after as before. `make test` left one directory,
   `%TEMP%\warden-test-driver-691993648`, as earlier runs of it have. Pass.

Every case ran. Not needed, by the item's note: the qualification tier, `make build-link`, `image prepare`.

hyperv-relay-vm's evidence says the smoke's builds could not run on `warden-dev`: they can, through the Makefile's
`CONFORMANCE_CONFIG`, which that round did not try.

## describe

```json
{"spec_version":[1],"name":"hyperv","version":"617d3d9","vendor":"buildwarden","bug_url":"https://github.com/buildwarden/buildwarden-driver-hyperv/issues/new","host":"windows/amd64","guests":["vm:windows/amd64"],"external":{"services":["BuildWardenHyperVService"],"instructions":"https://github.com/buildwarden/buildwarden-driver-hyperv/blob/main/docs/service.md"},"commands":["run","reap","doctor","setup","image-prepare","image-list","image-verify","clean"],"capabilities":{"shell":false,"keep":"running","exited":true,"containerfile":"ignore","image_os":["windows"],"default_image_os":"windows","relay_shapes":["hyperv-vm/v1"]},"flags":[{"name":"network","value":true,"commands":["run","doctor","setup"],"usage":"durable network whose NAT builds use (default: none, the network service's own NAT)"},{"name":"nat-prefix","value":true,"commands":["setup"],"usage":"CIDR of the durable network's NAT (default 192.168.240.0/20)"},{"name":"host-ip","value":true,"commands":["setup"],"usage":"the host's address on the durable network's NAT (default 192.168.240.1)"},{"name":"sha256","value":true,"commands":["image-prepare"],"usage":"expected SHA256; verified and pinned"},{"name":"force","value":false,"commands":["image-prepare"],"usage":"re-acquire even if a valid cached copy exists"},{"name":"name","value":true,"commands":["image-prepare"],"usage":"registry name of the image (default windows-server-2025)"},{"name":"keep-vms","value":false,"commands":["image-prepare"],"usage":"leave the prepare VM and its disk for inspection"}],"keys":[{"key":"driver.image_refresh_after","type":"string","aliases":["vm.image_refresh_after"],"commands":["run"],"usage":"age at which a prepared Windows image is refreshed in the background"},{"key":"driver.image_min_grace","type":"string","aliases":["vm.image_min_grace"],"commands":["run"],"usage":"least evaluation grace a prepared Windows image must still have"},{"key":"driver.relay_source","type":"string","commands":["run","doctor"],"usage":"where the relay's release comes from, a path or an https URL (default https://github.com/buildwarden/buildwarden-relay/releases/download/v1.0.0-dev.1/)"},{"key":"driver.relay_shapes","type":"array","commands":["run","doctor"],"usage":"what to take from the relay's release, in order (default [\"hyperv-vm/v1\"], the one entry this driver runs)"},{"key":"driver.relay_verify","type":"string","commands":["run","doctor"],"usage":"what to check of the relay's release: none (default), manifest or sha256:\u003chex\u003e"},{"key":"driver.relay_memory_mb","type":"integer","commands":["run","doctor"],"usage":"the relay VM's memory in MiB, an even number up to this host's (default and least: what the relay's release states)"},{"key":"driver.relay_cpus","type":"integer","commands":["run","doctor"],"usage":"the relay VM's CPUs, from 1 to this host's (default 4, or half this host's, rounded up, whichever is lower)"},{"key":"driver.hyperv.network","type":"string","aliases":["vm.network"],"commands":["run","doctor","setup"],"usage":"durable network whose NAT builds use (default: none, the network service's own NAT)"},{"key":"driver.hyperv.windows_image","type":"string","aliases":["vm.windows_image"],"commands":["run","image-prepare"],"usage":"Windows base image, a URL or local path, for image prepare with no source"},{"key":"driver.hyperv.windows_image_update","type":"string","aliases":["vm.windows_image_update"],"commands":["run","image-prepare"],"usage":"auto (pick up new media at that URL) or reuse (keep the current base)"},{"key":"driver.hyperv.cache_dir","type":"string","commands":["run","doctor","image-prepare","image-list","image-verify","clean"],"usage":"the driver's cache directory, an absolute path (default: %LOCALAPPDATA%\\buildwarden\\hyperv)"}],"ext":[]}

```

## doctor --driver hyperv --network warden-dev

```
config: none (no --config, no WARDEN_CONFIG, no ./warden.toml): defaults apply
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
Guest executor ....................... embedded, buildwarden v0.7.0-dev.9
Image cache .......................... C:\Users\jeff\AppData\Local\buildwarden\hyperv (default)
Prepared base ........................ windows-server-2025-20261226T044714Z.vhdx, 18h59m old, evaluation grace ends 2027-01-05 04:48Z (9.2d left)
VM lifecycle ......................... OK (by Hyper-V Administrators)
Build network ........................ durable network warden-dev: NAT warden-dev-nat (192.168.250.0/24, host 192.168.250.1)
Relay resolvers ...................... 8.8.8.8, 8.8.4.4 (from interface Ethernet (the IPv4 default route's))
ok
```

## The smoke run

```
run: smoke; guest windows
ok   static: describe (DRV-36)
ok   static: declarations (DRV-1, DRV-3, DRV-23, DRV-C1, DRV-C4, DRV-C11)
ok   static: capabilities (DRV-37)
ok   static: statement (DRV-36, DRV-37)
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
