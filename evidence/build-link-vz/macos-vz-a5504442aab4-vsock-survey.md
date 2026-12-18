# build-link-vz: VM-socket survey on macos-vz — why q5's line cannot run, and what can

Attended, at Jeff's request, after validate/macos-vz failed at driver
`a5504442aab4` (evidence/build-link-vz/macos-vz-a5504442aab4.md): the q5 line
"VM-socket connections from the guest to the Mac are refused on the ports
tried" failed because `socket(AF_VSOCK, SOCK_STREAM, 0)` gives ENODEV in the
guest, so no port is tried. Session `macbook.attended-20261218T213825Z`
(released), 2026-12-18. Host and guest macOS 27.2.1 (26B131), image
`macos-0181f7e0b146845c`.

## Method

A scratch copy of the driver at `a5504442aab4` (never committed, removed after)
adds to the macOS build VM, on request, a `VZVirtioSocketDeviceConfiguration`
and, after the VM is made, a `VZVirtioSocketListener` on port 8300 whose
delegate writes `hello-from-mac` and accepts. A guest program (Go,
`golang.org/x/sys/unix`, as the probe uses) opens `AF_VSOCK` sockets, connects
to CID 2 (`VMADDR_CID_HOST`) and reads; the build script also runs `id`,
`sysctl net.vsock`, `lsof`, `netstat -an` and `ioreg`. Builds ran with
`warden build --driver vz` from the scratch copy.

## Results

The build runs as **root** in the guest: `uid=0(root) gid=0(wheel) ... 80(admin)`.

| VM | `socket(AF_VSOCK, SOCK_STREAM, 0)` | connect to CID 2 |
|---|---|---|
| the item's (platform socket `106b:1a0d` only) | ENODEV, `operation not supported by device` (errno 19), as root | not tried |
| + configured socket (`1af4:1053`), no listener on the Mac | ok | ports 22, 80, 8300, 51000: `resource temporarily unavailable` (EAGAIN, blocking connect) |
| + configured socket, listener on port 8300 | ok | 8300: connected, read `"hello-from-mac\n"`; 22, 80, 51000: EAGAIN |

With a configured socket the guest shows two `AppleVirtIOSocket` drivers, one on
`pci1af4,1053` and one on `pci106b,1a0d`. In every VM:

```
net.vsock.pcbcount: 0
net.vsock_private.pcbcount: 18
remoted 86 root 4u vsockp ... 2147483647:1024->2:1 (ESTABLISHED)
remoted 86 root 5u vsockp ... *:1025 (LISTEN)   (and 1026 ... 1033 and more)
```

The platform's socket carries Apple's own `remoted` (RemoteXPC) traffic, over the
**private** VM-socket protocol (`vsockp`), connected to the host's CID 2 port 1.
From the build, as root, item's VM:

```
socket(AF_VSOCK, SOCK_STREAM, 1)  -> operation not permitted (EPERM)
socket(AF_VSOCK, SOCK_STREAM, 2)  -> protocol not supported
```

## What this shows

1. The public VM-socket family exists in the guest only when the VM has a
   configured virtio socket (`1af4:1053`); without one, `socket()` is ENODEV for
   every user, root included. The device line already fails such a device.
2. The platform's socket (`106b:1a0d`) is reached only through the private
   protocol, which the kernel refuses to the build (EPERM), even as root:
   entitlement-gated, as `remoted` is Apple's.
3. When a configured socket exists, the connect test works as q5 intends: a
   listener on the Mac is reached (data read), other ports are refused.
4. macOS reports a refused VM-socket connect as **EAGAIN**, not ECONNREFUSED.
   The probe's `connectEnd` (tools/build-link/probe/vsock.go) reads EAGAIN as
   `connect failed`, so a refusal would fail the line. Measured here with a
   blocking connect; the probe's non-blocking connect (EINPROGRESS, poll,
   SO_ERROR) was not run against a configured socket.

## Suggested fix (for build, and q5's line)

Make the line judge the two families as what they are, so it runs and decides on
every guest, with no "cannot run" outcome:

- **Public family:** `socket(AF_VSOCK, SOCK_STREAM, 0)` must give **ENODEV**,
  which proves the VM has no public VM-socket device (the build can open no VM
  socket at all): pass. If the socket opens, the VM has a configured socket:
  fail, naming it, and still try the ports to record what answers (with
  EAGAIN and ECONNREFUSED both read as refused).
- **Private family:** `socket(AF_VSOCK, SOCK_STREAM, 1)` must give **EPERM**:
  the platform socket's protocol is closed to the build, root included: pass.
  If it opens, try CID 2 ports 1 and 1024 and fail naming the result.
- Any other error, in either, is the probe's own and fails (as q5 asks).
- Reword the line to what it then shows, e.g. "the build can open no VM socket:
  the public family has no device (ENODEV) and the platform's private one is
  refused (EPERM), as root".
- Record `id` in the evidence: the claim is made for root.

This keeps q5's rule (a check that cannot run fails) while giving the line a
definite expected result on a macOS guest. The design's decision 2, case 2 and
Security note would say the platform socket carries Apple's `remoted` over the
private protocol, which the guest's kernel refuses to the build.
