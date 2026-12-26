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
- 2026-12-25 (q1.1, q1.2), in words: "For the relay vm's memory and vcpu footprint, let's have it
  be configurable with sane defaults and minimum floors", and "the default on cpus maybe should
  be 4 or half the detected CPUs rounded up, whichever is lower". That is relay-vm-footprint,
  merged: this driver lists and honours `relay_memory_mb` and `relay_cpus`, with the release's
  memory and the kit's default CPUs, and has no size of its own (Decision 14).
- 2026-12-25 (q1.3), on a card: "Try the permission first". Jeff tries the Local Network
  permission for the background job at the Mac before the round; if macOS gives it and it holds
  after a rebuild, the round is scheduled and the launchd case must pass, and if not, the round
  is attended. The claim's network is not reopened.
- 2026-12-25, on a card: "Yes, skip it for this change": the macos-vz round leaves out AGENTS.md's
  case 3 (image prepare), which needs his `sudo`. The change touches neither the image prepare code
  nor the `warden-io` it installs, and the case passed on 2026-12-17 (extract-vz). Later changes
  still owe it.
- 2026-12-25, in words: "For now I'm not going through have direct access, so using the terminal is
  preferred": the round runs from Terminal, which macOS's Local Network privacy exempts, and does
  not wait for the permission. An early build at e1d418e passed that way, with nobody at the Mac.
- 2026-12-26 (q2), on a card: "Yes, push both": the relay release v1.0.0-dev.1 and the kit's tag
  v0.7.0-dev.8, which this driver now pins.

## For the designer

- The relay VM's size comes from `relay_memory_mb` and `relay_cpus` (relay-vm-footprint, Jeff
  2026-12-25), with its
  default CPUs (4, or half the host's rounded up, whichever is lower); this driver lists and honours both keys.
- Spike, MiB/s for HTTPS x 8: host mode 858, the VM with 1 CPU 257, with 4 CPUs 718. One connection: 242, 266, 294. Small requests a second: 7602, 5425, 4563. All with 256 KiB / 1 MiB socket buffers. The defaults (2048 / 4096) cost the 1-CPU VM about 10 %.
- The Rust relay stalled in host mode on default buffers. The Go relay, which the driver runs today, was not tried.
- The driver has an unused Linux VM constructor (idea vz-unused-linux-vm): use it or remove it here. It has a shared directory, which the relay VM must not have.
- The idea vz-reap-other-builds-relay falls away with the relay process.
- A loopback resolver in the Mac's /etc/resolv.conf is reachable today and not from a VM. Settle what the driver does then. VPNs were not tried.
- A claim refused by macOS's Local Network privacy must end in a fixable error that says what to allow, and where. It shows as `no route to host`.
- The relay release this pins must hold relay-refuses-self-dial and the image; Jeff makes its tag.
- NAT interfaces of concurrent builds' relay VMs share one network: say in the guide what keeps one build from another's relay.
- minimal-vm-vz's Mac probe (`evidence/minimal-vm-vz/probe/RESULTS.md`, 2026-12-24): the image gets a lease from VZ's NAT, and the claim port answers from the Mac session but not from a launchd agent (`no route to host`, most likely Local Network privacy). This item's scheduled runs need that permission. Whether it can be given, and survives a rebuilt binary, is untried: Jeff tries it at the Mac with `probe.sh agent`, then `rebuild` and `agent` again. If it cannot, ask him about the claim's network again.

## Decided without Jeff

- The default source is one release, the one qemu-relay-vm pins, since the brief asks for the
  image qemu uses: v1.0.0-dev.1, on Jeff's word (q2).
- The relay VM is the driver's existing Linux VM constructor without its shared directory, so
  this item settles vz-unused-linux-vm. Its console goes to a pipe the driver reads, no longer
  to the driver's own standard input and output.
- The command line is `console=hvc0 panic=0 warden.claim_token=<token>` (f10, below).
- The buffers are 256 KiB to send and 1 MiB to receive on both ends, as the spike measured.
- The claim endpoint is read from the relay's start line on the console, which the shape
  guarantees (LINUXVM-20); VZ's NAT says nothing of a lease.
- The driver connects to the endpoint itself before reporting it, so that a refusal by Local
  Network privacy ends in a fixable error; warden's claim error cannot say why.
- The relay's console is `relay.log`, with the claim token replaced; a relay VM that stops
  before its claim is reported with `exited` (DRV-48), as on qemu.
- A loopback or link-local resolver of the Mac is left out, as the other VM drivers do and
  buildwarden's configuration page already says: a VM cannot reach the Mac's loopback. With
  none left the build is refused with the `[vm] dns` fix; nothing stands in.
- A CGNAT or public address of the Mac is still reached, as by today's host relay: no
  regression, and it is relay-reaches-host-public-address's.
- The throughput case fails at more than 1.5 times the frozen copy's median on 8 HTTPS
  connections: the spike measured 1.2 with 4 CPUs.
- The relay VM's limits are Virtualization.framework's own maximums
  (`maximumAllowedCPUCount`, `maximumAllowedMemorySize`): relay-vm-footprint left them to this
  item, and they are what the framework's validation would refuse anyway, now refused first
  with the key to set.
- The relay VM's size is checked in a native case from its kernel's lines in `relay.log`: a
  VZ VM has no command line to read.
- buildwarden's docs also cover `drivers.md` and `output.md`, which describe vz's relay as a host
  process (UX-01), beside the bootstrap page the brief names.
- At build (f9): the relay pin is v1.0.0-dev.1, one constant in `internal/vz/relay.go`. It has
  what v0.1.0-dev.3 lacks: the relay records a response's end before it sends its last bytes, and
  its authority has an RSA key. Its manifest has new entries (a Hyper-V disk, container images);
  the kit reads it and takes `linux-vm/v1` for arm64, 512 MiB as before, with and without
  `relay_verify = "manifest"`. Under QEMU that image boots to its start line.
- At build (f9): the kit is pinned at the tag v0.7.0-dev.8, the commit 6835c2b that was pinned
  before, so the guide asks for `warden` 0.7.0-dev.8 or later.
- At build (f8): buildwarden's `output.md` no longer calls vz's `relay.log` the VM's whole console.
- At build: the relay VM's constructor has no options: its two NICs, console and entropy source
  are fixed, so nothing can ask it for a disk, a shared directory or a socket.
- At build: the relay VM's size is checked right after the platform, before the image.
- At build: a relay VM that stops after its start line and before its endpoint accepts says "the
  relay VM stopped before its relay could be claimed (<how>): ...", a wording the design lacks.
- At build: the console is read for 1 s after the VM stopped, since Virtualization.framework may
  hold its end longer; a VM told to stop is waited for up to 10 s, then the driver warns and ends.
- At build: "the console's last lines" are five, ending at a kernel panic's own line, as on qemu.
- At build: the resolvers' refusal says "the Mac has only resolvers its relay VM cannot use in
  <file>", since the build link is no longer the one reason; its fix names `[vm] build_link` only
  when a server is inside it.
- At build: build-link's evidence for the guest's DHCP lease is the link's address on the guest's
  NIC: the relay VM logs no lease, and the image bakes no address.
- At build: in build-link, the relay's own address may refuse a port it does not serve (its
  kernel's reset); an IPv6 address of the Mac must get the `502`, since the relay VM has none; the
  ledger is searched for each target's host and port, and a relay-side line must be recorded too.
- At build: build-link's holders line wants each driver to hold both ends of exactly one pair, and
  each end to be held beside it by exactly one of Virtualization.framework's processes, not the
  same for both. A missing pair or process fails. With no start line in build B's `relay.log`, no
  Mac address on its NAT, or no listener there, what aims at build B is "not run", never passed.
- At build: buildwarden's `cli.md`, `corporate-networks.md`, `network-isolation.md`,
  `architecture.md` and `overview.md` changed too, where they said that vz's relay is a host
  process, or that no driver takes `upstream_allow` or the relay keys.
- At build (f4): Decision 8 waits 90 s for the claim endpoint; when "no route to host" is its only
  answer, the driver gives up after 10 s. Local Network privacy never changes its answer by itself.
- At build (f5): `relay.log` cannot be relied on for the VM's size. The image's kernel registers
  its virtio console before it can write to it and loses what it logged until then: seen in the
  Mac's log, in Linux 7.3's source and in 8 of 9 boots of the image under QEMU; the driver loses
  nothing. So `make relay-vm-size` makes a copy of the release whose VM prints its kernel's whole
  log and powers off, and the native case reads the size, and the token's redaction, there; that
  a build passes with the two keys set is a second build. Booted under QEMU, not yet on a Mac.
- At build (f10): the relay VM gets one boot. Decision 5 said that Virtualization.framework has no
  reset and gave the kernel `panic=-1`; on the Mac the framework booted a panicking relay VM 1005
  times with one token. Its API has no event or setting for a reset. So the kernel stays where it
  panics (`panic=0`, whatever the release's kernel defaults to), and the driver stops the VM at the
  console's word: the panic (after 1 s, for its trace), `reboot: Restarting system`, or a second
  `Run /init`, which every reset leads to. A reset cannot be prevented, only cut short: the second
  boot of one that is no panic is stopped at its first init line at the latest.
- What the console's word is worth: only the release's kernel, init and relay write there; a build
  that had the relay log a panic's text would fail its own build. The panic's text comes twice,
  the second time with the kernel's other CPUs stopped, so another writer cannot break up both.
  When the line never comes (a panic before the console works), the kernel is halted, not reset,
  and the waits bound it: 90 s for the start line, 90 s for the claim, and after it warden's 30 s
  without a heartbeat or, before the build VM's first, its connection's TCP keepalive (Go's
  defaults, about 2.5 minutes).
- What resets this image's VM, from its source: its init only where the kernel reports no PSCI, and
  Virtualization.framework gives PSCI; it never falls back to a reset when a power-off fails, but
  sleeps. No sysrq from the console, which has no input, and no watchdog device or module.
- At build (f10): Decision 10 watched the relay VM until its claim; now it is until the driver stops
  it. A VM that is gone closes no connection, so a relay that ended mid-build would show only as
  silence, for up to those 2.5 minutes. `capabilities.exited` stays false.
- At build (f10): `make relay-vm-reset` makes a release whose VM only resets itself, unannounced, for
  AGENTS.md's case 8. Under QEMU, which boots a reset VM again too, the driver's code ended the
  empty initramfs, this one and case 12's as it should, in 5 to 8 s of an emulated boot.
- At build (f1): the image tool `netfwd.go` has the build tag `netfwd` in place of `ignore`, so
  that `go mod tidy` keeps gvisor; a test builds the three image tools for a Mac.
- At build (f2): build-link's case 2 leaves out the ports the relay serves at its own address
  (53, 80, 443 and 8300); case 1 asks 8300 there, the others only by a name, and tcp/53 not at all.
- At build (f3): the relay VM's stop is waited for 10 s at most even when Virtualization.framework
  never answers it. The build VM's stop is as it was.

## What only the Mac has yet to prove

The whole round at 9a2b2ef, with the pins this change has, ran on 2026-12-26 from Terminal with
nobody at the Mac (`evidence/vz-relay-vm/macos-vz-9a2b2ef75c89.md`). It failed in one place, case
8's empty initramfs, which f10 has since changed. Still to prove, at the new head:

- The relay VM's one boot (f10): case 8's empty initramfs, which must end the build within seconds
  with one boot in `relay.log`, and its `relay-vm-reset` release. Until then `panic=0` and the
  driver's stop have run only under QEMU and in the unit tests.
- The other cases again, since f10 changed the relay VM's command line and what watches it.

No case brings about a VM that Virtualization.framework itself stops with an error, or a panic
after the claim: only the unit tests cover those.

What that round showed:

- As expected: cases 1, 2, 4 to 7, 10 and 12, and the rest of case 8. The suite passed for the
  macOS guest; build-link had 255 passes and no failure.
- Case 9 was within its limit, at 0.97 times the frozen copy's median, but the Mac alone was no
  faster: the internet link, about 200 Mbit/s, set both figures. It shows that the relay VM is no
  bottleneck there, not which driver is faster.
- Case 11 ended in the Local Network error, after 11 s, which the case accepts. A build that passes
  from a launchd agent has not been seen: that needs the permission.
- Case 3 was left out, on Jeff's word above.

## Merge order

buildwarden-driver-vz first, then buildwarden, whose pages describe and link what the first adds.
qemu-relay-vm's buildwarden PR changes sentences beside these; the later of the two merges the
trunk and names both drivers.
