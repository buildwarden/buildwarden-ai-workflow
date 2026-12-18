# Research: where a Hyper-V build's ~60 s between relay start and claim goes (windows-hyperv, 2026-12-18)

Driver buildwarden-driver-hyperv c3e22937 (core v0.7.0-dev.7), service 9e83d11e, warden-dev network, one
build at a time, each a one-line script. Per build: the relay VM's COM1 pipe (`\\.\pipe\warden-relay-<id>`,
which the driver wires but does not read) read with host UTC stamps; every 100 ms the host's neighbor
entries for 192.168.250.0/24 and its TCP connections to :8301. Scripts: scratchpad research\.

## Stock relay disk (3 builds)

| build | relay VM made | init "ready", relay "awaiting claim" | host ARP for .2 resolves | relay "claimed" | ready -> claimed | build total |
|---|---|---|---|---|---|---|
| 1 | 19:05:45.9 | 19:05:48.40 | 19:06:49.25 | 19:06:50.68 | **62.3 s** | 106 s |
| 2 | 19:07:31.9 | 19:07:34.52 | 19:07:34.81 | 19:07:39.07 | 4.6 s | 48 s |
| 3 | 19:08:19.2 | 19:08:21.66 | 19:09:22.72 | 19:09:23.93 | **62.3 s** | 106 s |

- The relay is not slow: the kernel reaches init in ~0.43 s, init is "ready" and the relay listening
  ~1 s after the first console line, ~2.5 s after the VM is made.
- The claim is not slow: once a connection opens, "claimed" follows in ~1.5 s.
- warden's first attempt goes out ~0.4 s before the relay has its address. The host's ARP for
  192.168.250.2 fails (Incomplete -> Unreachable), and the next resolution then stays Incomplete ~58 s
  although the relay is up with that address. warden retries all that time: one SYN_SENT connection
  every ~5.2 s, each failing (11 in build 1). When ARP resolves, the next attempt connects.
- Build 2 was fast because its ARP resolution began 2.3 s before the relay was ready and was still
  in its retry window when the relay came up.
- So the 60 s is not relaycfg.Claim's 60 s http.Client timeout (no attempt lasted more than ~5 s); the
  earlier reading of it was wrong.

## Relay disk whose init sends a gratuitous ARP (4 builds)

Change (research worktree only, tools/relay-disk/init): `arping -U -c 3 -I eth1 <nat_ip>` in the
background right after the upstream address is set, and the kernel uptime in each init line.

| build | init ready (uptime) | host ARP | relay "claimed" | ready -> claimed | build total |
|---|---|---|---|---|---|
| 1 | 19:11:40.94 (0.32 s) | Probe 19:11:41.06 | 19:11:45.35 | 4.4 s | 48 s |
| 2 | 19:12:28.58 (0.37 s) | Reachable 19:12:28.68 | 19:12:33.04 | 4.5 s | 47 s |
| 3 | 19:13:15.93 (0.29 s) | Probe 19:13:15.96 | 19:13:20.38 | 4.5 s | 48 s |
| 4 | 19:14:04.04 (0.28 s) | Probe 19:14:04.09 | 19:14:08.59 | 4.6 s | 47 s |

4 of 4 fast: the host's entry for the relay's address takes the announced MAC within ~0.1 s. The ~4.5 s
left is warden's attempt that was already in flight before the relay was up: on this host a failing
connect lasts ~5 s before Claim's 250 ms retry; a 1 s dial timeout would cut it to ~1 s.

## Not established

Why Windows keeps the entry Incomplete ~58 s after a failed first resolution (neighbor-unreachability
backoff on the host is the likely mechanism; not read from Windows' documentation or traced). Whether
qemu/vz/firecracker hosts show the same: the init is shared, but only Hyper-V was measured.
