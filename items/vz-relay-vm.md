# The vz driver moves to the Rust relay, in the minimal Linux VM

## What and why

Jeff, 2026-12-23: the relay-in-a-VM experiment for vz is worth a high-priority item, done during the vz driver's move to the Rust relay. The findings are in `spike/vzlinux/REPORT.md` on branch `spike/vz-linux-relay` of buildwarden-relay (1c229bf).

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: the vz driver's relay in a Linux VM" (https://claude.ai/artifact/KiwGqYrz4LDkJwojaazLZ2),
  approved on a card.
- 2026-12-23: vz goes straight to the VM, not through host mode first.
- 2026-12-23: the claim goes over the VM's network.
- 2026-12-23: the relay VM refuses private addresses like every other (relay-refuses-self-dial).
- 2026-12-23: priority 4, ahead of the firecracker and hyperv work.

## For the designer

- Spike, MiB/s for HTTPS x 8: host mode 858, the VM with 1 CPU 257, with 4 CPUs 718. One connection: 242, 266, 294. Small requests a second: 7602, 5425, 4563. All with 256 KiB / 1 MiB socket buffers. The defaults (2048 / 4096) cost the 1-CPU VM about 10 %.
- The Rust relay stalled in host mode on default buffers. The Go relay, which the driver runs today, was not tried.
- The driver has an unused Linux VM constructor (idea vz-unused-linux-vm): use it or remove it here. It has a shared directory, which the relay VM must not have.
- The idea vz-reap-other-builds-relay falls away with the relay process.
- A loopback resolver in the Mac's /etc/resolv.conf is reachable today and not from a VM. Settle what the driver does then. VPNs were not tried.
- A claim refused by macOS's Local Network privacy must end in a fixable error that says what to allow, and where. It shows as `no route to host`.
- The relay release this pins must hold relay-refuses-self-dial and the image; Jeff makes its tag.
- NAT interfaces of concurrent builds' relay VMs share one network: say in the guide what keeps one build from another's relay.
- minimal-vm-vz's Mac probe (`evidence/minimal-vm-vz/probe/RESULTS.md`, 2026-12-24): the image gets a lease from VZ's NAT, and the claim port answers from the Mac session but not from a launchd agent (`no route to host`, most likely Local Network privacy). This item's scheduled runs need that permission. Whether it can be given, and survives a rebuilt binary, is untried: Jeff tries it at the Mac with `probe.sh agent`, then `rebuild` and `agent` again. If it cannot, ask him about the claim's network again.
