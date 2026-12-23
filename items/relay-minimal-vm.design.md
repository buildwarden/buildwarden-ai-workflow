# relay-minimal-vm: design

Refs: relay = buildwarden-relay@3b74434 (`origin/program/componentization`), prototype =
`appliance-min/` at relay b6aa73a, specs = buildwarden-specs at
`origin/program/componentization`.

## Decisions

1. **The brief's approach, unchanged.** The prototype takes the appliance's place: the
   kernel of the pinned Alpine release, unchanged, and an initramfs that holds the init,
   the relay and the kernel modules the init loads. No shell and no other program. The
   init is Rust with no `unsafe`. DHCP is added, and the build writes the manifest.
2. **The names stay**: "the appliance", `appliance/`, `cargo xtask appliance`,
   `target/appliance/<arch>/{vmlinuz,initramfs}`, `relay-appliance-<arch>.toml`. Why: it
   is the same thing to everyone who boots it, so CI, the bench and qualification need no
   new word. `appliance-min/` is not merged.
3. **The init is a workspace member at `appliance/init`, package `relay-init`**, held by
   the one gate and lock file. It is not under `crates/`, whose code may read no file and
   start no process: an init does both. `check-pins` admits this one directory by name, as
   it does `xtask`. Everything else holds: `unsafe_code = "forbid"`, the workspace's
   lints, no build script, no `allow`, cargo-deny, and a source scan of its own `src/` for
   all but the filesystem, process and socket rows. No relay crate may depend on it.
4. **It adds no crate to `Cargo.lock`**: `nix` (mount, module, reboot and socket features)
   and `netlink-sys`, both relay-native's already. The prototype's `rustix` goes. Netlink
   messages and DHCP are written by hand, as relay-core's DHCP server is.
5. **The rules are today's, as one nftables transaction**: all in force or none. They are
   committed in nft's own words as `appliance/firewall.nft`, and a check holds the init to
   that file (Tests).
6. **Only nf_tables; the legacy backend goes.** This differs from m2-relay-appliance's q1
   (both backends, chosen at boot). The brief decides it: legacy needs either the
   `iptables-legacy` program or a raw `setsockopt`, which is `unsafe`. Alpine 3.25's
   kernel has no legacy tables, so that backend is untested today.
7. **DHCP stays, taken once.** The qemu driver boots its relay with `warden.net=dhcp` and
   is the only one that does; firecracker and hyperv use `static`. The init asks from an
   ordinary UDP socket bound to `eth1` with the broadcast flag set, so `af_packet` leaves
   the image. The lease is not renewed: today's `udhcpc -q` exits after its first lease.
   All its messages are one transaction, as `udhcpc`'s are, so a server slower than 2 s
   is heard. The first DISCOVER waits, up to 20 s, until `eth1` has a carrier and sends:
   the kernel acknowledges a link as up before that, and drops what it is given until then
   without an error. The init then asks for 20 s in all with no server, and 80 s at most with one that
   offers and never leases. A server that sends its replies unicast, against the
   broadcast flag, is not heard: the kernel takes none for an address the link lacks.
8. **On the Mac, a target says that its relay serves its kernel's interface** (q1). The harness reaches a VM there only over a frame link (`link =
   "frames"`), and then requires GUEST-4 to GUEST-7, which `relay-guest-api` states for a
   relay that reads the frames itself: it learns the build's MAC from the first frame
   (GUEST-4), announces its address (GUEST-5), accepts TCP to any address and port
   (GUEST-6) and answers nothing but ARP, DNS and DHCP (GUEST-7). In this image Linux reads
   the frames and the relay serves its interface (GUEST-2), so the four fail by design;
   every other case that ran passes. A new target key, `kernel_interface = true`, makes
   those four not applicable, and the cases for a relay on a kernel interface apply as on an
   `ip` link: GUEST-2, and DNS over TCP. It changes no requirement and no other target. It adds
   buildwarden-specs to this item, with a pull request that merges first, and Jeff makes a
   development tag once it has merged; until then the relay pins that commit.
   Turned down: a list in the relay of the cases to leave out, which has to be kept in step
   with the suite; and leaving the Mac's suites to minimal-vm-firecracker-vz, which leaves
   arm64 without a full run here.
9. **An image is built once per architecture, on Linux, and that same output is tested on
   every platform** (Jeff, 2026-12-23). CI's `appliance` job builds the pull request's
   head, checks it and uploads it as the artifact `appliance-<arch>`: `vmlinuz`, `initramfs`, `manifest.json`.
   The Mac takes the arm64 one of the run at the head it validates and boots it; it builds
   no image and needs no `unsquashfs`. `appliance check` first holds the files to the
   manifest beside them, so a truncated or mixed download is refused, and prints the
   manifest's own sha256, which CI's log of the run has too. Another machine's build of
   the same head may give another sum: the two binaries hold the path of the builder's
   cargo directory, and a cross build has another linker. Building on macOS stays possible, and optional.
   **The common image is every platform's default.** One that cannot boot it gets a variant,
   made of the same kernel, init and relay, with its own packaging or further modules,
   built on Linux too, under a name of its own (`target/appliance/<arch>-<platform>/`)
   with its own manifest. None is built here; minimal-vm-hyperv is the first to need one.
10. **The relay in the image is the static binary byte for byte**, not stripped again. It
    costs 0.27 MB of initramfs (3.60 MB against 3.32), and the manifest's checksum for it
    is then the checksum of the binary a release publishes.

## How it works

**The build**, `cargo xtask appliance build [-arch <arch>]`:

```
fetch pins.toml [appliance.<arch>] netboot tarball, check its sha256
take boot/vmlinuz-virt and boot/modloop-virt from it, and nothing else
build relay-init and relay-native, static, for <arch>-unknown-linux-musl
modules = appliance/modules and all they need (modules.dep), in load order
initramfs = init, sbin/relay, lib/modules/{*.ko, load-order}, and the empty
            directories dev, proc, sys; sorted, root's, no times
kernel    = boot/vmlinuz-virt; an EFI zboot image (aarch64's) unpacked to its Image
write vmlinuz, initramfs, manifest.json
```

`appliance/modules` becomes one list: `virtio_net`, `virtio_rng`, `nf_tables`, `nft_ct`,
`nft_redir`, `nft_masq`, `nft_chain_nat`. A name the kernel builds in needs no file; one it
lacks fails the build. minimal-vm-firecracker-vz and minimal-vm-hyperv add their drivers'
names to it, so a module whose hardware is absent must load without harm.

**The init**, PID 1. Any step that fails ends in `stop`:

```
mount /dev, /proc, /sys
load the modules in order (one already loaded is no failure)
read the boot keys: every word starting "warden." is known and well formed, or stop
wait up to 10 s for eth0 and eth1
IPv6 off (all, default)            before any link is up, so none of it is ever sent
lo up; eth0 up, no address; eth1 up
static: address and default route from the keys
dhcp:   wait up to 20 s until eth1 has a carrier and sends, or stop;
        up to 10 DISCOVERs 2 s apart; of an OFFER, up to 3 REQUESTs 2 s apart, then
        DISCOVERs again; one transaction; address and route from the lease
set the firewall: one transaction, every message acknowledged
ip_forward on                      only behind the firewall
run /sbin/relay with WARDEN_CLAIM_TOKEN and no other environment; wait for it
log its status; power off

stop(reason): "init: stopped: <reason>"; power off; never return
```

The lease comes before the firewall because the last rule drops new upstream traffic, the
server's answer included. Until the rules stand nothing listens and nothing is forwarded.

**PID 1's duties.** The relay starts no process, so it is the init's only child and the only
one to reap. The kernel delivers PID 1 no signal it has no handler for, and the init
installs none: a VM is stopped from outside, as today. A relay ended by a signal is logged
as 128 plus the signal, as the shell does.

**Update.** `appliance update` and `check-update` lose their minirootfs and package parts;
both workflows stay as they are. A new kernel that lacks a listed module fails the update
PR's CI, which labels it `needs-review`.

**relay-shape-linux-vm** publishes the three files as they are; the manifest says nothing of
releases or shapes.

**Merge order**: buildwarden-specs, then buildwarden-relay with its pins at that commit.

## What a user sees

- **Boot keys, NIC order, refusals of keys**: unchanged, in `docs/running.md`'s words.
- **Console**: today's lines, `init: firewall: nf_tables` among them. The `init: no <set>
  backend: ...` lines go. The reasons that named a program change:
  `init: stopped: loading <module>: <error>`, `init: stopped: <what>: <error>` for a link,
  `init: stopped: firewall: <rule or chain>: <error>`, and, new,
  `init: stopped: cannot run /sbin/relay: <error>`,
  `init: stopped: eth1 is up and cannot send after 20 s: its carrier is <0 or 1> and its
  state <state>` (`warden.net=dhcp`),
  `init: stopped: the DHCP lease on eth1 has no netmask` and
  `init: stopped: the DHCP lease on eth1 has no router`.
- **`cargo xtask appliance build [-arch x86_64|aarch64]`**, on Linux and macOS, needing
  `curl`, `tar`, `gzip` and `unsquashfs` (on macOS `brew install squashfs`). A missing
  `unsquashfs` is refused with the command that installs it.
- **`cargo xtask appliance check`** and **`cargo xtask appliance check-firewall`** (Tests).
- **`target/appliance/<arch>/manifest.json`**, indented, every key always there:

  ```json
  {
    "arch": "x86_64",
    "distribution": { "name": "Alpine Linux", "release": "3.25.0" },
    "kernel": {
      "file": "vmlinuz", "size": 13505024, "sha256": "...",
      "package": "linux-virt", "version": "7.3.7-1-virt",
      "source": { "url": "...", "sha256": "...", "path": "boot/vmlinuz-virt",
                  "path_sha256": "..." },
      "unpacked": false
    },
    "initramfs": {
      "file": "initramfs", "size": 3597813, "sha256": "...",
      "directories": ["dev", "lib", "lib/modules", "proc", "sbin", "sys"],
      "files": [
        { "path": "init", "size": 0, "sha256": "...",
          "origin": "buildwarden-relay <version>, appliance/init" },
        { "path": "lib/modules/nf_tables.ko", "size": 0, "sha256": "...",
          "origin": "linux-virt 7.3.7-1-virt, boot/modloop-virt" }
      ]
    }
  }
  ```

  `unpacked` is true for arm64, whose `vmlinuz` is the plain `Image` inside the file Alpine
  ships; `path_sha256` is that shipped file's. The other origins are `buildwarden-relay
  <version>, crates/relay-native` and `written by the build` (the load order).
- **Target key `[relay] kernel_interface`** (buildwarden-specs, `conformance/`), a boolean:
  the relay serves an interface of its own kernel although its build link is a frame link.
  Allowed only with `link = "frames"`; elsewhere the target is refused. A case it leaves out
  reports `not applicable`, with that reason; GUEST-2's case and DNS over TCP, for a relay
  on a kernel interface, run. The harness's changelog and target reference
  say so.
- **`conformance/targets/relay-appliance-aarch64-frames.toml`**: `os = ["darwin"]`, `link =
  "frames"`, `kernel_interface = true`, unprivileged.
- **`pins.toml` `[appliance.<arch>]`** has exactly `alpine` and `netboot`; `minirootfs` and
  `packages` are refused.
- **Docs in the same change**: `docs/running.md` ("The appliance", target files),
  `docs/invariants.md` (the init: what it may do and why, and what holds it),
  `CONTRIBUTING.md`, `AGENTS.md`, `README.md`, `conformance/README.md`,
  `conformance/targets/README.md`.

## Defaults and fallbacks

- `kernel_interface` defaults to false: every target of today keeps its cases.
- `warden.net` defaults to `dhcp`, as today.
- `-arch` defaults to the host's.
- A lease with no netmask or no router stops the boot. Today the first is silently taken as
  /24 and the second leaves no route, which FORM-35 does not allow.
- `appliance check` uses KVM when `/dev/kvm` opens and emulation otherwise, HVF on macOS,
  and says which.
- Gone: the choice of firewall backend, and leaving out one the kernel lacks.

## Security

The init is the trust boundary the shell script was; nothing in the build environment
reaches it.

- **Same rules, same traffic.** What each side can reach is unchanged, and the check
  compares the kernel's own compiled rules, not text. The transaction is atomic and every
  message is acknowledged, so no relay starts behind part of a firewall.
- **Fail closed.** A module, link, lease or rule that fails powers the VM off before the
  relay starts. The init panicking ends PID 1, and so the kernel.
- **Smaller.** No shell, package manager, library or DHCP program; no packet socket. IPv6
  goes off before the links come up, and forwarding on after the firewall, both tighter
  than today.
- **New parsing**: the DHCP reply, from the operator's upstream network, before the relay
  runs. It is bounds-checked safe Rust, takes only a reply that matches its transaction and
  MAC, and uses four values: address, mask, router, server.
- **The claim token** stays on the kernel command line (BOOT-06): visible in the host's
  process list and the guest's `/proc/cmdline`, which only the init and the relay can
  read. It is never printed.
- **No respawn**: a relay that exits is never claimable again.
- **Supply chain**: one download per architecture, checked against its sha256, in place of
  nine.

## Tests

- **Unit** (the gate, `appliance/init`): the boot keys as a table, every refusal of
  `docs/running.md` and `warden.nat_prefix=+5`, which the prototype accepts and today's
  init refuses; DHCP replies that are truncated, of another transaction, a NAK, or without
  mask or router; a server slower than a try, and one that refuses or falls silent; the
  order of the network's steps (IPv6 off, links, `eth1` ready, lease, firewall,
  forwarding); when a link is ready; netlink framing and refusals.
- **Unit** (xtask): the pins' new form, `update` and `check-update` without packages, the
  load order, and the manifest against the initramfs read back: same files, sizes, sums.
- **The gate's `musl` step** builds `relay-init` for both architectures too. New lint
  fixtures: a relay crate that depends on it, and an `allow` in its source.
- **`cargo xtask appliance check-firewall`** (Linux, root, `nft` and `ip`): in one network
  namespace the init's code sets the firewall, in another `nft -f appliance/firewall.nft`
  does; `nft --debug=netlink list ruleset` must agree but for rule handles. Then, between a
  build and an upstream namespace, probes: the build's 80, 443 and 53 to any address reach
  the relay; 8300 is open; 8301, ICMP and forwarding are dropped; upstream reaches 8301
  alone; the relay's own connections work.
- **`cargo xtask appliance check`** (Linux and macOS, no root): boots the host
  architecture's image on qemu's user networking and requires: a DHCP lease and an answer
  on the forwarded claim port; with no DHCP server, and an upstream link that qemu gives its
  carrier only 3 s after it is up, all ten DISCOVERs sent, `stopped` and power-off, and no
  IPv6 frame on either link in those 20 s; with no token,
  the same; a claim that makes the relay exit 1 gives `init: relay exited (1)` and
  power-off.
- **CI**: the `images` job runs both checks beside the smoke set, on both architectures,
  on a pull request's merge with the trunk as every other job; the `appliance` job builds
  the head alone, for the artifact, and runs `appliance check`.
  `qualification.yml` is unchanged: every suite on each architecture's `ip` target.
- **linux-kvm**: `appliance build` for both architectures and both checks; then the artifact
  `appliance-x86_64` of CI's run at the head in place of what it built, `appliance check`,
  and `conformance run -target relay-appliance-x86_64`: five suites, 0 failed. The evidence
  gives the run and the manifest's sha256.
- **Unit** (buildwarden-specs): the key read, refused on an `ip` link, and the four cases
  reported not applicable with it and run without it; GUEST-2's case and DNS over TCP the
  other way round, and no other case changed.
- **macos-qemu**: the artifact `appliance-aarch64` of CI's run at the head, unpacked to
  `target/appliance/aarch64/`; `appliance check` and `conformance run -target
  relay-appliance-aarch64-frames`: five suites, 0 failed, GUEST-4 to GUEST-7 not
  applicable. The evidence gives the run and the manifest's sha256. No image is built.
