# The appliance becomes a minimal Linux VM

## What and why

The appliance does its job with 544 files, a shell and a package manager among
them. The prototype does the same job with 18, on the same kernel. This item
puts it in the appliance's place, on qemu.

On linux-kvm (2026-12-23, prototype at b6aa73a) all five suites passed with 0
failed, at the appliance's speed on 1 and 2 CPUs, and it started in 1.75 s
against 1.83 s.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: a minimal Linux VM for the relay" (https://claude.ai/artifact/PH4JpaSxPj3YGHMawX8zKv), approved on a card.
- 2026-12-23: the image is open about its construction: which distribution's kernel
  and version, and interfaces it does not need, such as ssh, are taken out.
- 2026-12-23: firewall rules that the init sends to the kernel itself are fine; a 2 s
  boot is fast enough.
- 2026-12-23: it replaces the unikernel as the relay's ready-made image.
- 2026-12-23 (q1, with the design): the harness gains a target key that leaves out GUEST-4
  to GUEST-7 for this image on the Mac, so buildwarden-specs joins the item; he makes a
  development tag once it has merged.
- 2026-12-23: the design as written, in his final review, the end of the legacy iptables
  backend among it.
- 2026-12-23, after the build began: an image is built once per architecture, on Linux, and
  that output is tested on every platform, so the Mac boots the Linux-built arm64 image
  and needs no `unsquashfs`. Where a platform has no viable way to use the common image,
  the design leaves room for a build of its own (his example is Hyper-V).
- 2026-12-23 (f9, on a card): `kernel_interface` also brings the cases of a relay on a kernel
  interface, GUEST-2 and DNS over TCP, which the design he passed did not say.

## Decided without Jeff

- The names of today's appliance stay (directory, commands, targets, output paths).
- The init is a workspace member at `appliance/init`, outside `crates/`: it must read files
  and start the relay, which relay code may not. It adds no crate to the lock file.
- The legacy iptables backend goes, though m2-relay-appliance's q1 asked for both: the
  brief's one init with no `unsafe` and no other program cannot carry it, and the pinned
  kernel does not have it.
- DHCP is a small client in the init, over an ordinary UDP socket. The lease is taken once
  and not renewed, as today.
- f8: `eth1` is acknowledged as up some milliseconds before it sends, and a DISCOVER sent in
  between is dropped without an error. So with `warden.net=dhcp` the init waits until the link
  sends. After 20 s with no carrier it stops and says so: as long as it asks for with no server,
  so no boot that got its lease over a late link before now stops. Nothing waits with
  `warden.net=static` or on the build link: the VM sends nothing there until it is asked.
- `appliance check` boots its no-DHCP-server case with a carrier that comes 3 s late, so an
  init that does not wait fails it every time, where the race itself showed in few boots.
- A DHCP lease with no netmask or no router stops the boot, where today's init guesses /24
  or goes on with no route.
- IPv6 goes off before the links come up, and forwarding on only after the firewall.
- The relay in the image is not stripped again (0.27 MB more), so its checksum is the
  released binary's.
- The manifest is JSON, `manifest.json` beside the two files.
- `appliance build` also runs on macOS and takes `-arch`; two commands are new, `appliance
  check` (boots, DHCP, refusals) and `appliance check-firewall` (the rules, as root).
- The init is a library and a small `main`, and xtask depends on it on Linux: so
  `check-firewall` sets the rules with the image's own code, not a copy of it.
- The init has its own cargo profile (small, a panic aborts); the relay stays the plain
  release build.
- The source scan holds the init to the feature-gate row too, beside the rows the design
  names.
- `appliance build` takes only the modules it needs out of Alpine's module image: names in
  it differ by case alone, which a Mac's file system cannot hold.
- `appliance build` no longer leaves a relay at `target/conformance/relay`; `conformance
  build` puts it there, as before.
- CI's artifact has a job of its own, `appliance`, which builds and checks the pull
  request's head: the run's head commit then says what it holds. The `images` job tests the
  merge with the trunk, as before. So each architecture's image is built twice in a run.
- The init waits up to 80 s, not 20 s, for a DHCP server that offers and never leases; with
  no server it still gives up after 20 s. A server slower than 2 s now gives its lease.
- A DHCP server that ignores the broadcast flag and replies unicast is not heard, as
  `udhcpc`'s packet socket would: taking such a reply needs that socket or a route that makes
  every address the VM's own. docs/running.md says so.
- The order of the init's network steps is held by a unit test on a record of them, since
  nothing outside the VM sees it; `appliance check` captures both links and requires no IPv6.
- The design said that a Linux build of the same head gives the same manifest. It does not
  always: the relay and the init hold the path of the builder's cargo directory, and a cross
  build links with another linker. With CI's path, an x86_64 build here gave CI's sum. The
  image is identified by its manifest's sha256, which `appliance check` prints in CI's log
  and on the Mac; the design is corrected, and nothing of the build changed.
- `appliance check` also refuses a manifest of another architecture or cut short.
- GUEST-51's case still wants DNS ready when the claim is answered, as of any relay on a
  frame link, though the specification lets one on a kernel interface bind later: the image
  passes it, and it is not loosened here.
- buildwarden-specs: every specification moves to the harness version that has the new key,
  `conformance v0.3.0-dev.4`, so all of them need a development tag after it.

## For the builder

- The image works unchanged at any vCPU count, which the driver chooses. Setting
  the cards' queues to it is relay-throughput-tuning's, in the init: nothing of
  it is built here, and nothing here gets in its way.

## Merge order

1. buildwarden-specs#22, with a merge commit, not a squash: the relay's pins name its head
   by commit. Then Jeff makes its development tags: `conformance/v0.3.0-dev.4` first, then
   one for each specification the relay pins.
2. buildwarden-relay#17, which can merge before the tags are made. The next change of the
   relay moves its pins to them; until then no relay release tag is made.
