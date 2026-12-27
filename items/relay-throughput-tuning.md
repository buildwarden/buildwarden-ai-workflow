# Measure and tune the relay's throughput under concurrent load

## What and why

Saved for scoping, to be done later (Jeff, 2026-12-23). What matters to him is
throughput under concurrent load: in most builds it far outweighs the relay's
start-up time and image size.

## Known so far

- Hashing every byte (sha256, sha1, md5, blake2b) is about three quarters of
  the relay's busy time on linux-amd64-tester1, whose CPU has no SHA
  instructions; the ceiling there is about 50 MiB/s per core.
- With SHA instructions the four hashes together ran at about 205 MiB/s per
  core in a cloud container. md5 and blake2b have no such instructions, so
  they set the limit.
- `cargo xtask bench` gives its VM forms one CPU and at most eight
  connections. It shows neither several cores nor heavier concurrency.
- linux-amd64-tester1 has two cores, which the VM, the load and the origins
  share, so it cannot show how the relay scales. The Windows machine's WSL2
  (i7-13700KF, KVM, SHA instructions) can, and has the tools installed; each
  use of sudo there needs Jeff's yes.
- There (2026-12-23), eight HTTPS downloads at once through the appliance under
  qemu ran at about 186, 364 and 424 MiB/s on 1, 2 and 4 vCPUs, against 845 to
  870 for the relay as a plain process.
- qemu's main thread was already full at 2 vCPUs, so its single network path is
  the likely limit. Nobody has tested that directly.
- Small requests fall slightly as vCPUs rise: 3,685, 3,591 and 3,194 a second.
- Rust host mode stays near 125 to 160 MiB/s however many connections there
  are, since one thread serves them all. host mode on macOS uses that path.
- Each form's numbers of 2026-12-23 are in
  `evidence/m3-relay-unikernel/linux-kvm-9859c3d29325.md`.
- Jeff is fine with targeting modern processors, perhaps with a compatibility
  build beside the default one.
- aws-lc's hashes do not lift the ceiling (2026-12-27, one 2.1 GHz cloud core with SHA
  instructions, 16 KiB chunks, MiB/s, today's crates against aws-lc 0.48.0): blake2b 778 and
  454, sha256 1,262 and 1,253, sha1 1,428 and 1,458, md5 428 and 588, all four 195 and 186.
  Only its md5 is faster, by about 35%, and aws-lc-rs's safe API has neither md5 nor blake2b, so
  using it needs `unsafe` calls into aws-lc-sys. ARM, and CPUs without SHA instructions, are
  not measured.
- md5 is about 45% of the hashing time there. Estimates from those figures, not run: the four
  without md5, about 360 MiB/s per core; md5 on a second core beside the other three, a little
  over 400 for one connection, with no CPU saved.
- md5 stays in the default hashes (Jeff, 2026-12-27). The set is what older and newer package
  registries publish, so that an artifact can be matched to its registry's metadata without
  downloading and hashing it again; Maven, for one, needs md5. He plans to let providers
  configure the list at some point. So the route to try here is hashing in parallel.

## First steps

1. Test the qemu limit directly: vhost, multiqueue and 8 vCPUs.
2. Multiqueue needs both sides. The driver offers N queue pairs per card (on
   qemu: tap with `vhost=on`, `mq=on` and `vectors=2*queues+2` on
   virtio-net-pci); the image's init sets each card's combined channels to the
   CPU count, over ethtool netlink, and prints what it set.
3. The vCPU count and the network backend are each driver's launch settings. A
   qemu driver uses `/dev/vhost-net` when the host has it, and says so, without
   failing, when it does not.
4. The other hypervisors each have a network path of their own, to be measured
   separately.
