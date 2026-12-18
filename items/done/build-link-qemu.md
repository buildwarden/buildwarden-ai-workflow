# The qemu driver enforces and proves the build-link guarantee S3 defines, in its own native validation

## What and why

S3 put the build-link guarantee into the driver contract (DRV-79 to DRV-83): only the build's own relay answers the build; each configuration is by construction or by configuration; the driver's docs state it; a per-build check refuses with a fixable error and a privileged doctor reports every part; native cases 1 to 4 prove it. The qemu driver does not meet it: the program's class table makes it by construction only once the named vlan.sock in the work directory is replaced by an inherited socket pair (another process of the same user can connect first between the relay listening and the build VM connecting); an operator --image, a FROM host path and the VNC and monitor knobs are unclassified; nothing is documented or proved natively.

In the extracted repository, in this order: classify each configuration; fix the driver-side holes; the per-build check and doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4. buildwarden's docs/development/bootstrap.md mapping row names the class, as a second work entry. vlan.sock becomes an inherited socket pair, so direct boot and a cached image are by construction; an operator --image, a FROM host path and the VNC and monitor knobs are by configuration or refused. Windows guests wait on qemu-windows-guests. Linux-host qemu cases go to Jeff's cloud Linux machine once its host is named.

A note from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden, attached 2026-12-09 on Jeff's word:
its native validation cannot include a Windows guest until `qemu-windows-guests` lands
(`build-link-subnet-qemu-windows`: a qemu Windows build on the default and a non-default
build link has never run). The qemu Windows build has also had no native validation since
K1; when K2 is scoped, its macos-qemu validation can cover moving `prepareQemuWindows` but
not a Windows build.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- An operator --image is by construction: before anything is created the driver reads the image's backing chain and refuses, fixably, an element that is not a local file, has an external data file or lies in a qemu build's work directory; no part, no per-build check of one, no doctor line, case 4 not applicable (q1, 2026-12-18).
- A Containerfile whose FROM is a host path uses that file as the image, with the same checks as --image; its RUN steps are the build script; --image as well as such a FROM is refused, fixably. A Containerfile is per driver: no cross-driver reuse or FROM override (the idea containerfile-across-drivers holds that). Accepted risk: the Containerfile's author chooses the host file (q1, 2026-12-18).
- A host-path FROM means exactly what the same path given as --image (or an image in the config file) means: the same resolution, the same chain checks and refusals, the same behaviour, so a user expects nothing different from one or the other. So: --image beside a catalog FROM still wins, as today, and only a host-path FROM is refused beside --image; a host-path FROM is the image whatever runs as the script (--script, a Windows guest), which stays warden's; a raw chain element that is any file the user can read is within the accepted risk, as with --image, and the guide names it (q2, 2026-12-18).
- A `FROM` whose argument starts with `.` or `/` is a host path (`/x`, `./x`, `../x`, `.x`), since no valid image reference starts with either, and means exactly what `--image` with that path means; a file in the current directory needs an explicit `./<file>`, and a bare name such as `base.qcow2` is never a path (design review, 2026-12-18).
- `make build-link` exits as build-link-container's q3 answer gives: the program 0 when no case fails, 1 when one fails (a case that should run on this host but could not run fails), 2 when it cannot start; no code for a case that did not run; `make build-link` the one command, exiting 0 or make's 2 (design review, "B1", 2026-12-18).

## Decided without Jeff

- The link is an unnamed socket pair, both ends close-on-exec, each QEMU inheriting its end by descriptor and the driver closing it once that QEMU has started; the netdev and socket type are the builder's within the QEMU versions the driver runs on today.
- Direct boot, a cached cloud image and a Windows build from the prepared layer are by construction: every path is made per build and the bases, kernel, initramfs and firmware are only read; with no part there is no per-build check or doctor part for them, and doctor needs no privilege.
- The build VM's device set (disks, seed, one NIC, a console the driver only reads, virtio-rng from QEMU's built-in source) is kept and pinned by a test, since the class rests on it.
- WARDEN_QEMU_BUILD_VNC and WARDEN_QEMU_BUILD_MONITOR are refused, fixably, in the probe and run: each is a host endpoint acting on the build VM that any process of the user can reach, so no configuration of it is sound and DRV-80 leaves only refusing.
- A Windows host is refused in run, its probe and doctor: no inherited socket can be handed to a child there, and the guide already names Windows as no supported host.
- The relay VM's reach through QEMU's user network (10.0.2.2, the host's loopback; the LAN; metadata) is relay-side, left to relay-refuses-self-dial and named in the guide; another build's forwarded claim port is expected to answer 502 once that build is claimed, by the relay VM init at the kit pin, and the window before its claim is named, as Jeff passed for the shared Hyper-V switch.
- The native program follows build-link-vz and build-link-firecracker as Jeff answered them there: evidence under dist/build-link-evidence/<UTC time>/, and case 1 judges the HTTPS and HTTP fetches each as its own complete channel, the name and control plane by the relay's answer alone.
- buildwarden's work entry merges after the driver repository's, whose guide section its mapping row links to, as Jeff answered for build-link-vz (q1).
- A host-path FROM that names no file, and an image that is not qcow2, are refused fixably: today the first silently boots the direct-boot VM, and neither has a chain to judge.
- A chain element must be qcow2 or raw: other formats (a vmdk's extents) name files outside the backing chain that the check of q1 would not see.
- The driver reads each element as a file itself, not with qemu-img info, which has opened a qcow2's data file in some QEMU versions: the check connects nowhere before it judges a name.
- The work-directory refusal covers qemu builds' work directories, as Jeff's answer reads; another driver's files are the host's (decision 8).
- A relative host-path FROM is taken against the directory warden runs in, as a relative --image is, now documented in the guide; a FROM that does not parse or resolve (a bare base.qcow2 among them) still boots as if there were none, vm-from-host-path's.
- qemu reads no image from the config file, so the q2 intent adds nothing there.
- The driver decides which FROM is a host path itself, before the kit's linuxguest resolution, whose / and ./ test is left as it is: the kit is shared with firecracker and out of scope.
- From build-link-container's q3 answer, qemu takes the exit codes (0, 1, 2; make's 0 or 2) and that a case that could not run fails. It takes no expected skips: every case runs in every configuration on macOS and Linux, and Windows cannot start (exit 2). It takes no BUILD_LINK_ALLOW_SKIP: no CI job runs make build-link here. `relay-side` and case 4's `not applicable` lines are verdicts Jeff passed, not skips, and do not fail.
- The native program runs cases 1 to 4 in the image and from-path configurations as well as direct and cached (DRV-83: each configuration whose class the guide states), and each refusal as a refuse line.
- Built: each QEMU's NIC is a `stream` netdev on its inherited descriptor (fd 3), checked on QEMU 8.2.
- Built: a chain element below the image with no backing format named for it is refused (QEMU would probe it), as the design's tests list; the image itself must be qcow2.
- Built: at the kit pin warden's probe carries no FROM (its BaseImage is set after the probe), so a host-path FROM is refused by `run`, still before the driver creates anything; with `--image` and a host-path FROM, an unsound `--image` is refused for its own chain in the probe before the two are found together.
- Built, case 2: the host listens on two ports of every address, one only on-link targets name (any hit fails) and one only targets the relay carries upstream name (hits are relay-side). The relay's own address on a port it does not serve passes when it answers as 192.0.2.1 does, not at all, or with its own kernel's refusal; a connection accepted there fails. Build B runs in A's configuration, and B's relay and guest, reached through A's relay, must answer 502 and be in A's ledger, as B's claim port must.
- Built: a qemu build already running when `make build-link` starts fails every case as not run (exit 1), the design's "no other QEMU build running"; the ARP sweep also covers the /30's own addresses; the guest's devices are judged as one virtio NIC, its virtio disks (none on direct boot, overlay and seed from an image), at most one entropy source and PCI bridges; IPv6 off in the guest passes, with a note.
- Built: who holds each link end is read from `lsof -U`, the socket keyed by DEVICE on macOS and by inode (with `+E` peers) on Linux; the image case 3 lines compare SHA-256 before and after, beside `warden image verify`.
- Built: a relative backing name is judged at the path QEMU forms (the parent's path up to its last `/`, then the name, uncleaned), resolved as the kernel does; `-h` prints the flags and exits 0, as Go's flag package did before; any other argument or flag the program does not take exits 2.
- Built, after macos-qemu's fail: the probe is made executable with busybox's chmod where the direct-boot initramfs has none, and the probe drops only the frames the guest sent, by packet type, since QEMU gives the relay's NIC and the build VM's the same default MAC; the driver's NICs keep QEMU's default MACs.
- Built: case 3 judges the cached image by its own line of `warden image verify`, as the design says, not by the command's exit, which a stale record of a deleted directory makes 1.
- Built, case 2's ARP sweep: an answer is judged by the address it is for, since every qemu NIC has QEMU's default MAC: only the relay's address may be answered, by one MAC, and an answer for any other swept address fails whatever its MAC (f4).

## Merge order

1. buildwarden/buildwarden-driver-qemu: the guide's "The build link" section.
2. buildwarden/buildwarden: the mapping row, which links to that section.
