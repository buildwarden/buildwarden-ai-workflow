# m3-relay-unikernel: validate/linux-kvm at buildwarden-relay 94b0a925faf0

## Session

Attended, as `linux-amd64-tester1.attended-20261223T021854Z`, 2026-12-23, 02:18 to 03:58 UTC, on linux-amd64-tester1 (DO-Premium-Intel,
2 vCPUs, Linux 6.8.0-155-generic, /dev/kvm, qemu 8.2.2). Worktrees detached and clean at the pushed heads:

- buildwarden/buildwarden-relay `feat/m3-relay-unikernel` at `94b0a925faf0cd79aeebb91b03c54252b15423e4` (PR 15), Hermit kernel `4cc6e0b331111124aacd77ec896955fa882658e8` as pinned
- buildwarden/buildwarden-specs `feat/m3-relay-unikernel` at `6bffa3e02f691bb27ff908724f25a4cb5d9168de` (PR 21), unchanged

Since the full round at 9859c3d29325 (evidence `linux-kvm-9859c3d29325.md`), the relay changed only
`pins.toml` (the kernel commit) and `conformance/README.md`. The kernel change installs the network
interrupt handler after the network stack takes its device, for the boot panic that round found. This
round reruns what the kernel touches, as the coordinator scoped it; the appliance, the default targets and
the throughput table stand from 9859c3d29325. Root (sudo): `xtask conformance run` only. Logs:
`.scratch/session-m3-relay-unikernel-r3/logs/`.

## Result: pass

| Command | Exit | Result |
|---|---|---|
| `cargo xtask unikernel build` (target/unikernel removed first) | 0 | kernel 4cc6e0b fetched and built |
| `cargo xtask conformance build` (target/conformance removed first) | 1 | suites built; only the relay-oci `docker build` refused (jeff not in the docker group) |
| `cargo test -p relay-hermit`, `cargo xtask check-pins` | 0 | |
| `cargo xtask check-pins --online` | 1 | only "tag v0.13.2-bw.3 ... names nothing" |
| `sudo ... xtask conformance run -target relay-unikernel-x86_64 -target relay-unikernel-x86_64-frames` | 0 | ip: 7, 11, 8, 48+7 n/a, 64+6 n/a; frames: 7, 11, 8, 48+7 n/a, 68+2 n/a; 0 failed |

## Boots with frames arriving

The x86_64 image booted again and again for an hour under KVM (q35, 1 CPU, 512M, virtio-rng, two
virtio-net-pci with disable-legacy=on on UDP socket netdevs), while a sender put broadcast frames
(EtherType 0x86dd and 0x88b5, random payload) on both NICs throughout; a filter-dump of one boot showed
about 11,000 frames reaching each NIC from the first instant. A boot counted when its console printed
`relay ... started: mode vm` with no `PANIC`, within 15 s.

| Kernel | Boots | Started | Panic or no start line | Token on console |
|---|---|---|---|---|
| 4cc6e0b (this round) | 4,478 | 4,478 | 0 | 0 |

The same sender, tried first on an older image (Hermit ab3cfd1 with the yield and timer patch, a local
build), gave the round's panic, `panicked at src/executor/network.rs:48:29: ... "Network is not
initialized!"`, once in its first 4 boots; a further 93 boots of it over 10 min did not panic, so the
sender raises the rate well above 1 in 1,300 but not to every boot. The older image also took about 5.5 s
to its start line under the frames, against 0.8 s for 4cc6e0b.

## Entropy and the token

`-cpu host,-rdseed`, no entropy device, 30 s: `No entropy source: the processor has none and there is
no virtio entropy device`, no start line. The random token on every boot's command line appeared on none
of the 4,479 consoles.

No hang, no TLS error and no unexpected 502 in the suite round.
