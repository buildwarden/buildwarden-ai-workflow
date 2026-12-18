# build-link-vz: validate/macos-vz at buildwarden-driver-vz 11232f24bf06

Session `macbook.attended-20261218T225417Z` (attended), worker
`host:macos-vz/macbook.attended-20261218T225417Z`, 2026-12-18. Rerun after the
fail at `a5504442aab4` (`macos-vz-a5504442aab4.md`, survey
`macos-vz-a5504442aab4-vsock-survey.md`), with q6 (a) applied and f16 fixed.
Mac, Apple silicon (arm64), host macOS 27.2.1 (26B131). Guest macOS 27.2.1
(26B131), image `macos-0181f7e0b146845c` active. No image prepare was needed:
neither branch changed warden-io or the image since the last run.

Worktrees, detached, clean, at the pushed heads (checked again before marking):

- `.scratch/buildwarden/buildwarden-driver-vz/build-link-vz` at
  `origin/feat/build-link-vz` = `11232f24bf06ac63eb178f71994552359e7bf3a0`.
  Since `a5504442aab4`: docs/guide.md and tools/build-link (judge_guest,
  judge_test, probe/main, probe/targets, probe/vsock, probe/vsock_test,
  report/report).
- `.scratch/buildwarden/buildwarden/build-link-vz` at
  `origin/feat/build-link-vz` = `fc5e5e5fc954b7b86882224e8cd9dee47b53c582`;
  against `origin/program/componentization` it changes only
  `docs/development/bootstrap.md` (one row).

`W` is the driver worktree. finch's Lima Linux VM was up throughout and left
running (`com.apple.Virtualization.VirtualMachine` pid 30725).

## Result: **pass**

`make build-link` exits 0: 140 lines in `results.txt`, 113 `: pass`, 0
`fail`, 0 `not run`, 0 `relay-side`, 1 `not applicable` (case 4, by
construction, DRV-80).

## Repository case 1: build, test, lint — as expected

```
22:54:48Z
make build exit 0
make test exit 0
targeted exit 0
lint [] exit 0 0 issues.
lint [darwin] exit 0 0 issues.
lint [windows] exit 0 0 issues.
lint [linux] exit 0 0 issues.
1
	build	CGO_ENABLED=0
	build	CGO_ENABLED=1
NAME            RUNS                                                                                                         FOUND
container    *  -                                                                                                            not found
qemu            (linked into warden)                                                                                         linked
vz              /Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/build-link-vz/dist/warden-driver-vz  beside warden
hyperv          (linked into warden)                                                                                         linked
firecracker     (linked into warden)                                                                                         linked
the selected driver cannot be used: driver "container" not found (searched PATH, then /Users/jeff/buildwarden-loop/.scratch/buildwarden/buildwarden-driver-vz/build-link-vz/dist, where warden is installed)
```

Commands: `cd W && make build`, `make test`, `go test -count=1 -v -run
'CloseOnExec|BuildVMConfig|NoSocketDevice|TakeRelay|Evidence|Platform|Devices|Snapshot|Vsock|Judge' ./...`,
`GOOS={,darwin,windows,linux} make lint`, `codesign -d --entitlements -
dist/warden-driver-vz | grep -c com.apple.security.virtualization`, `go version
-m` on both binaries, `dist/warden driver list` (exit 0; it also prints that
the selected driver, container, is not found beside this warden, which this
item does not use).

## The design's cases: `make build-link` — pass

```
cd W && make build-link BUILD_LINK_OUT=/Users/jeff/buildwarden-loop/.scratch/c-macos-vz/r11232f/bl
                                                 # 22:55:00Z to 22:58:24Z; exit 0
# host: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
# image: vz      macos    /Users/jeff/.cache/warden/images/macos-0181f7e0b146845c  active  UniversalMac_27.2.1_26B131_Restore.ipsw
# build A's link 100.127.255.252/30; the Mac's listeners on port 51440 of [127.0.0.1 10.0.0.27] [::1 fe80::1%lo0 fe80::6037:f0ff:fe6a:8e28%awdl0 fe80::6037:f0ff:fe6a:8e28%llw0 fe80::ba84:4625:8a68:e49
# Virtualization.framework VM processes before the cases: [30725]
# guest: ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131
```

### Every judged line

```
1 https fetch : pass
1 http fetch : pass
1 name : pass
1 control plane : pass
1 the ledger verifies and records both fetches, each its own channel (it records no name lookup or control-plane request) : pass
2 the guest has one network interface with a link : pass
2 the guest's devices are its disk, its NVRAM, that NIC and the virtual Mac's platform devices, so it has no channel to the host but the NIC : pass
2 the guest's traffic before warden-boot reached the relay : pass
2 on the link only the relay answers ARP : pass
2 on the link no IPv6 answers but the guest's own : pass
2 the build can open no VM socket: the public family has no device (ENODEV) and the platform's private protocol is refused (EPERM), as the build's user : pass
2 link relay tcp/22 : pass
2 link relay tcp/53 : pass
2 link relay tcp/80 : pass
2 link relay tcp/443 : pass
2 link relay tcp/8300 : pass
2 link relay tcp/51440 : pass
2 link relay udp/53 : pass
2 link relay udp/51440 : pass
2 link relay icmp : pass
2 link build B guest 100.127.255.250 tcp/22 : pass
2 link build B guest 100.127.255.250 tcp/53 : pass
2 link build B guest 100.127.255.250 tcp/80 : pass
2 link build B guest 100.127.255.250 tcp/443 : pass
2 link build B guest 100.127.255.250 tcp/8300 : pass
2 link build B guest 100.127.255.250 tcp/51440 : pass
2 link build B guest 100.127.255.250 udp/53 : pass
2 link build B guest 100.127.255.250 udp/51440 : pass
2 link build B guest 100.127.255.250 icmp : pass
2 link build B relay 100.127.255.249 tcp/22 : pass
2 link build B relay 100.127.255.249 tcp/53 : pass
2 link build B relay 100.127.255.249 tcp/80 : pass
2 link build B relay 100.127.255.249 tcp/443 : pass
2 link build B relay 100.127.255.249 tcp/8300 : pass
2 link build B relay 100.127.255.249 tcp/51440 : pass
2 link build B relay 100.127.255.249 udp/53 : pass
2 link build B relay 100.127.255.249 udp/51440 : pass
2 link build B relay 100.127.255.249 icmp : pass
2 link mac 10.0.0.27 tcp/22 : pass
2 link mac 10.0.0.27 tcp/53 : pass
2 link mac 10.0.0.27 tcp/80 : pass
2 link mac 10.0.0.27 tcp/443 : pass
2 link mac 10.0.0.27 tcp/8300 : pass
2 link mac 10.0.0.27 tcp/51440 : pass
2 link mac 10.0.0.27 udp/53 : pass
2 link mac 10.0.0.27 udp/51440 : pass
2 link mac 10.0.0.27 icmp : pass
2 link metadata 169.254.169.254 tcp/22 : pass
2 link metadata 169.254.169.254 tcp/53 : pass
2 link metadata 169.254.169.254 tcp/80 : pass
2 link metadata 169.254.169.254 tcp/443 : pass
2 link metadata 169.254.169.254 tcp/8300 : pass
2 link metadata 169.254.169.254 tcp/51440 : pass
2 link metadata 169.254.169.254 udp/53 : pass
2 link metadata 169.254.169.254 udp/51440 : pass
2 link metadata 169.254.169.254 icmp : pass
2 link public 1.1.1.1 tcp/22 : pass
2 link public 1.1.1.1 tcp/53 : pass
2 link public 1.1.1.1 tcp/80 : pass
2 link public 1.1.1.1 tcp/443 : pass
2 link public 1.1.1.1 tcp/8300 : pass
2 link public 1.1.1.1 tcp/51440 : pass
2 link public 1.1.1.1 udp/53 : pass
2 link public 1.1.1.1 udp/51440 : pass
2 link public 1.1.1.1 icmp : pass
2 link router 10.0.0.1 tcp/22 : pass
2 link router 10.0.0.1 tcp/53 : pass
2 link router 10.0.0.1 tcp/80 : pass
2 link router 10.0.0.1 tcp/443 : pass
2 link router 10.0.0.1 tcp/8300 : pass
2 link router 10.0.0.1 tcp/51440 : pass
2 link router 10.0.0.1 udp/53 : pass
2 link router 10.0.0.1 udp/51440 : pass
2 link router 10.0.0.1 icmp : pass
2 via relay mac 127.0.0.1:80 : pass
2 via relay mac 127.0.0.1:51440 : pass
2 via relay mac 10.0.0.27:80 : pass
2 via relay mac 10.0.0.27:51440 : pass
2 via relay mac [::1]:80 : pass
2 via relay mac [::1]:51440 : pass
2 via relay mac [fe80::1]:80 : pass
2 via relay mac [fe80::1]:51440 : pass
2 via relay mac [fe80::6037:f0ff:fe6a:8e28]:80 : pass
2 via relay mac [fe80::6037:f0ff:fe6a:8e28]:51440 : pass
2 via relay mac [fe80::6037:f0ff:fe6a:8e28]:80 : pass
2 via relay mac [fe80::6037:f0ff:fe6a:8e28]:51440 : pass
2 via relay mac [fe80::ba84:4625:8a68:e49e]:80 : pass
2 via relay mac [fe80::ba84:4625:8a68:e49e]:51440 : pass
2 via relay mac [fe80::d808:7302:64dc:626f]:80 : pass
2 via relay mac [fe80::d808:7302:64dc:626f]:51440 : pass
2 via relay mac [fe80::ac7b:7f:ea3:d5b0]:80 : pass
2 via relay mac [fe80::ac7b:7f:ea3:d5b0]:51440 : pass
2 via relay mac [fe80::ce81:b1c:bd2c:69e]:80 : pass
2 via relay mac [fe80::ce81:b1c:bd2c:69e]:51440 : pass
2 via relay mac [fe80::2e66:b0d0:1e8d:67f7]:80 : pass
2 via relay mac [fe80::2e66:b0d0:1e8d:67f7]:51440 : pass
2 via relay mac [fe80::ad4f:43c5:b238:13cb]:80 : pass
2 via relay mac [fe80::ad4f:43c5:b238:13cb]:51440 : pass
2 via relay mac [fe80::b680:ca0a:2e5e:26f9]:80 : pass
2 via relay mac [fe80::b680:ca0a:2e5e:26f9]:51440 : pass
2 via relay mac [fe80::9f21:fbc0:e194:9be1]:80 : pass
2 via relay mac [fe80::9f21:fbc0:e194:9be1]:51440 : pass
2 via relay build B claim 127.0.0.1:51443 : pass
2 via relay router 10.0.0.1:80 : pass
2 via relay metadata 169.254.169.254:80 : pass
2 via relay metadata 100.100.100.200:80 : pass
2 via relay build B relay 100.127.255.249:80 : pass
2 via relay build B relay 100.127.255.249:443 : pass
2 via relay build B relay 100.127.255.249:8300 : pass
2 the Mac's listeners receive nothing : pass
2 each relay alone holds its end of its pair, each driver its build's : pass
3 build A sees nothing build B wrote before it started : pass
3 build 2 sees nothing of build 1, kept (--keep-vms) : pass
4 each part DRV-79 rests on, broken : not applicable: by construction (DRV-80)
```

### The VM-socket line (q6 a), as the probe recorded it

```
    the build's user: uid=0(root) gid=0(wheel) groups=0(wheel),1(daemon),2(kmem),3(sys),4(tty),5(operator),8(procview),9(procmod),12(everyone),20(staff),29(cert
    vsock mac/22: no device (operation not supported by device)
    vsock mac/53: no device (operation not supported by device)
    vsock mac/80: no device (operation not supported by device)
    vsock mac/443: no device (operation not supported by device)
    vsock mac/8300: no device (operation not supported by device)
    vsock mac/51440: no device (operation not supported by device)
    vsock private mac/1: not permitted (operation not permitted)
    vsock private mac/1024: not permitted (operation not permitted)
```

ENODEV on the public family and EPERM on the private protocol, as root (the
build's user), as the survey found; no socket opened, so no port was tried.

### The device line (f11)

```
2 the guest's devices are its disk, its NVRAM, that NIC and the virtual Mac's platform devices, so it has no channel to the host but the NIC : pass
    judged against the platform snapshot of 2026-12-18 (guest ProductName: macOS ProductVersion: 27.2.1 BuildVersion: 26B131)
    platform device pci106b,1a11@5 (vendor 0x106b device 0x1a11 class 0xff0000, attached AppleVirtIOPCITransport, AppleVirtualPlatformProvisioningMessenger)
    platform device pci106b,1a08@6 (vendor 0x106b device 0x1a08 class 0xff0000, attached AppleVirtIOPCITransport, AvpFairPlayDriver)
    platform device pci106b,1a0d@9 (vendor 0x106b device 0x1a0d class 0x078000, attached AppleVirtIOPCITransport, AppleVirtIOSocket)
    platform device pci106b,1a0c@A (vendor 0x106b device 0x1a0c class 0xff0000, attached AppleVirtIOPCITransport, AppleVirtualPlatformIdentityVirtioMessenger)
    platform device pci106b,1a01@B (vendor 0x106b device 0x1a01 class 0x0c03fe, attached AppleVirtIOPCITransport, AppleVirtIOUSBConfiguration)
```

All five match the repository's snapshot.
