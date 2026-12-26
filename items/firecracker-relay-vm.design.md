# firecracker-relay-vm: design

Refs: driver = buildwarden-driver-firecracker at `origin/program/componentization` (2f33fcd),
kit = buildwarden `v0.7.0-dev.8`, relay release `v1.0.0-dev.1`, shape
`relay-shape-linux-vm/v1.md` as linux-vm-reset-machines leaves it. The model is
qemu-relay-vm (driver-qemu PR 4).

## Decisions

1. **The brief's approach, unchanged.** This is the driver's M6 adoption, with the released image.
   The slots, their rules, `setup`, the per-build link check and the build VM stay as they are.
2. **The relay comes from the kit's `relaysource.Get`**, with one default source pinned in the
   driver: release `v1.0.0-dev.1`, a constant moved by an ordinary change. Why: the relay a build
   gets does not depend on the day.
3. **One compatible entry, `linux-vm/v1`**, also the default of `relay_shapes`, for `amd64`.
4. **Nothing of the Go relay stays**: no relay in `make build` or `make assets`, no `cmd/relay`
   tool in `go.mod`, no `relayvm.RelayInitrd`. The driver finds its two remaining assets itself,
   beside its own executable only, since the kit's lookup asks for the relay initramfs too.
   `go.mod` moves to kit `v0.7.0-dev.8`.
5. **The relay VM boots the entry's kernel and initramfs unchanged**, from the build's work
   directory where `Get` copied them. The devices are today's: `eth0` on `wfc<i>r`, `eth1` on
   `wfc<i>u`, the entropy device. So is the command line: `console=ttyS0 reboot=k panic=1
   pci=off`, the four static words and the token. A panic or a reset ends the Firecracker process,
   which never boots twice.
6. **The build VM keeps the driver's own 6.1 kernel**, `firecracker-vmlinux`.
7. **The relay VM's size is the kit's to decide** (`relaysource.CheckVMSize`), from
   `relay_memory_mb` and `relay_cpus`: in the probe and `doctor` without a relay, and after `Get`
   with it. The driver gives it two limits: the host's physical memory (`this host has`) and 32
   CPUs (`Firecracker gives a VM`, its own maximum). The fixed 2 CPUs and 256 MiB go.
8. **The relay's console is kept as `relay.log`** in the build's output directory, with every
   occurrence of the claim token replaced by `<claim token>`, and echoed under `-v`. Firecracker
   goes on writing the console to its private file in the work directory, and the driver copies
   it from there. Why: with `--keep-vms` the VM outlives the driver, and a pipe would break under
   it. With `--keep-vms`, `relay.log` ends when the driver does and the private file goes on.
9. **A relay VM that stops before its claim ends the build** with the redacted console's last
   lines and the path of `relay.log`. `capabilities.exited` stays true: both VMs are watched
   through the build, as today.
10. **The host stays closed whatever `[vm] upstream_allow` lists.** The slot rules drop what a
    relay sends to any address of the host. The guide says so. Why: opening it would need rules
    that change per build, and builds run without root.
11. **The build-link check follows** (`tools/build-link`): a private LAN address and
    `169.254.169.254` through the relay are `502`, recorded. One more configuration lists the
    metadata address and each private address of the host in `upstream_allow`: the first is
    carried, the host's are still `502`.

## How it works

```
probe, doctor:
    as today (host, KVM, firecracker, two assets, slots, build link, resolvers)
    + the five relay keys read and checked, the size without a relay; no download

run:
    preflight; lock, slot, work directory; the slot's link check
    r := relaysource.Get(source, shapes, Compatible [linux-vm/v1], Arch amd64,
                         check, Dir work dir, CacheDir, Log)
    size := relaysource.CheckVMSize(the two values, the two limits, r)
    stage the build VM; describe the environment
    start the relay VM; its console file -> relay.log, token replaced
    watch it; ClaimRelay (claim_values unchanged; upstream_allow is warden's)
    start and watch the build VM; Started; Wait; teardown, as today
```

One PR. It waits for linux-vm-reset-machines, whose rules it relies on. buildwarden's pages are
firecracker-relay-vm-docs, after this item.

## What a user sees

- **`relay_source`, `relay_shapes`, `relay_verify`, `relay_memory_mb`, `relay_cpus`** under
  `[driver.firecracker]` and `[driver]`, for `run` and `doctor`. `describe` lists them with their
  defaults, and `capabilities.relay_shapes: ["linux-vm/v1"]`. No flag and no variable.
- `[warden] Downloading relay 1.0.0-dev.1 from <source>`, on a download only.
- **`relay.log`** in the build's output directory.
- **A relay VM that stops before its claim**: `the relay VM stopped (<how>): <the last lines,
  joined by " / ">; its console is in <output>/relay.log`. `<how>` is `it ended by itself` for
  Firecracker's exit status 0, else `firecracker <the process state>`.
- The kit's refusals of the keys, the release and the size. With this driver's limits:
  `<place>: 33 is more than the 32 CPUs that Firecracker gives a VM`.
- A relay that refuses a claim field gets the fix `set relay_source to a newer relay release, or
  remove it to use the driver's own`.
- **Gone**: `firecracker-relay-initramfs.cpio.gz` and `warden-relay-linux-amd64` in `dist/`. The
  assets error names the kernel and the direct-boot initramfs only.
- **Docs in the same change**: the guide (the relay, its keys and VM, boot assets, the build
  link's reach, `relay.log`, `--keep-vms`, memory with many slots), `installation.md`, AGENTS.md's
  native cases.

## Defaults and fallbacks

- Source: the pinned release. Entry: `linux-vm/v1`. Check: none. A source that cannot be read is
  an error; nothing else is tried.
- Memory: the release's figure (512 MiB), also the floor. With N slots busy the relays can use up
  to N x 512 MiB.
- CPUs: 4, or half the host's rounded up, whichever is lower; floor 1. On the Linux machine, with
  2, that is 1, where the driver gives 2 today.
- Nothing is raised or lowered to fit. The build VM's defaults (4 CPUs, 4096 MiB) are unchanged.

## Security

- **What a build reaches narrows**: the relay refuses loopback, private, link-local and metadata
  addresses except what `upstream_allow` lists. The host stays unreachable by the slot rules, its
  public address included, so relay-reaches-host-public-address does not arise here.
- **The claim token** is in Firecracker's configuration file (mode 0600), never on a host command
  line. It is kept out of `relay.log`, `-v` and the error. The private console file holds it, in
  the build's work directory with the configuration, and goes with it.
- **The relay**: no check by default, `relay_verify` turns one on. Firecracker boots the copies
  `Get` checked.
- The slots, their rules and the build link are unchanged.

## Tests

- **Unit**: the relay VM's configuration (files, size, devices, the exact command line); the five
  keys from each place, and `describe`; the request given to `Get`; both size checks, with a
  refusal before any VM starts; the token replaced, also when it is split between two reads;
  `relay.log` complete when the VM ends; the early-stop message; the asset lookup without the
  relay's files; `tools/build-link`'s new verdicts.
- **CI**: `make lint` for the three systems, `make test`, `make build`, the static tier.
- **`linux-kvm`**, unattended, with sudo, after `make build` and `make assets`:
  1. AGENTS.md's cases 1 to 4. Case 5's linked copy runs from a buildwarden checkout at the pin
     with its own Go relay initramfs; the kernel and launcher may be copied from `dist/`. The new
     relay's lines, log, refusals and size join the differences allowed.
  2. A default build twice: only the first downloads. `warden inspect` passes; `relay.log` has
     `started: mode vm`, `<claim token>` and no token; the relay's clock is within 2 s of the
     host's.
  3. A local copy of the release with `relay_verify = "manifest"` builds; a wrong digest is
     refused with no VM started.
  4. A release whose initramfs is an empty file ends the build within seconds, with the console's
     last lines; `pgrep -x firecracker` finds nothing and the slot is free.
  5. The size, read from the relay VM's configuration during a build: unset, 512 MiB and 1 CPU;
     `relay_memory_mb = 1024` with `relay_cpus = 2` builds; 256 and 33 are refused with no VM
     started, and `relay_cpus = 0` by `doctor`.
  6. `--keep-vms`: both VMs still run after the driver ends, then `warden clean`.
  7. `make build-link`, then `sudo dist/build-link`, with Decision 11's expectations.
  8. A one-line direct-boot build timed three times at the trunk and at the head, as evidence, with
     no limit set.
