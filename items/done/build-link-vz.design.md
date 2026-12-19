# build-link-vz: design

The vz driver keeps the build-link guarantee (DRV-79) by construction in every
configuration it accepts, states so in its guide (DRV-81), closes the one driver-side hole
found (the socket pair's ends are inherited by the driver's children), and proves it
natively with a repeatable program (DRV-83). Read at the driver repository's
`origin/program/componentization` (aeb8e29), its kit pin (buildwarden d0285551) and
buildwarden's `origin/program/componentization` (250dd467).

## Decisions

1. **The brief's approach, unchanged.** "In the extracted repository, in this order:
   classify each configuration; fix the driver-side holes; the per-build check and
   doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4.
   buildwarden's docs/development/bootstrap.md mapping row names the class, as a second
   work entry. Mostly docs and cases 1 to 4; case 2 expects the guest's own services
   (launchd, mDNS, softwareupdate) to send traffic before warden-boot, all of it to the
   relay."
2. **Every configuration is by construction (DRV-80).** The driver runs builds in `build`
   mode only (`capabilities.shell` is false). For each build it makes, and removes at
   teardown: a Unix datagram socket pair; the build VM, whose only network device is a
   virtio NIC attached to one end; the relay, a per-build copy of the host relay (`--mode
   host`) that holds the other end, started for this build and stopped at its teardown;
   and copy-on-write clones of the base disk and its NVRAM (auxiliary storage), in the
   build's work directory. The VM reads the image's hardware model and machine identifier,
   which no build writes. The VM has no shared directory, NAT, socket (vsock), serial port,
   console, entropy, balloon, graphics or input device; its guest also shows the virtual
   Mac platform's own devices (`VZMacPlatformConfiguration`), which no setting removes
   (q3). One of them, `106b:1a0d`, is a virtio socket the platform brings itself (the
   guest binds `AppleVirtIOSocket`), which carries Apple's `remoted` over the platform's
   private VM-socket protocol, which the guest's kernel refuses the build (q6); it is no
   channel for the build (q4):
   Virtualization.framework gives a process on the Mac a VM's virtio socket only as a
   socket device the configuration lists (`VZVirtioSocketDeviceConfiguration`, which the
   guest shows as `1af4:1053`), the build lists none and the VM constructor has none to
   ask for, so nothing on the Mac holds the other end of the platform's socket. That
   claim rests on a unit test pinning the build VM's configuration with no socket device
   (q5); case 2 shows from the guest that the build can open no VM socket: the public
   family has no device (ENODEV) and the private protocol is refused (EPERM), as the
   build's user (q6). No setting changes any of this
   (`--image`, an IPSW URL, `[vm] build_link`, `[vm] dns`, `--cpus`, `--memory`,
   `--keep-vms`), so the guide gives one class for all.
3. **What the host, another build and the paths are** (DRV-83), stated in the guide:
   - the host is the Mac: every address it holds and every process on it, the driver and
     the other relays included;
   - another build is another vz build's VM, its relay and its work directory, whether it
     runs alongside, ran before or was kept (`--keep-vms` keeps the work directory with
     its clones, which no later build boots from);
   - the build's only path is its NIC, the socket pair; the base image is no build's
     (DRV-79), cloned for each build and never written by one; `relay.log` is output the
     driver only reads.
4. **No part, so no per-build check and no `doctor` part.** DRV-82 asks them of a
   by-configuration configuration; nothing of a vz build's path is made by the host or the
   operator, outlives a build or holds an endpoint of the host. The probe's and `run`'s
   checks (the platform, the image's link-channel stamp, the build link against host
   interfaces, the relay's resolvers) and `doctor`'s lines stay as they are: none is a
   part DRV-79 rests on. So use cases 2 and 3 hold with nothing to refuse or report, and
   the guide says so; `doctor` needs no privilege; DRV-83's case 4 does not apply, and the
   native program says so (decision 8).
5. **Each end of the socket pair is held by its one user.** Today neither end is
   close-on-exec, so every child the driver starts after making the link inherits both:
   `codesign`, a `go build` of the relay when none is beside the driver, and the relay
   itself, which holds the build's end too. The ends are made close-on-exec, the relay
   gets its end as fd 3 alone, and once the relay has started no process holds the relay's
   end but the relay, and none the build's end but the driver, for Virtualization.framework.
   Why: by construction means the build's NIC has one peer, its relay, with nothing else
   able to read or write either end.
6. **The build VM's configuration is pinned by a test**: what the build asks of the VM
   constructor is the per-build disk and NVRAM clones, the image's platform files and the
   build's end of the socket pair, with no shared directory and no NAT (the constructor
   already refuses NAT beside a socket pair). Why: the class rests on it, and the same
   constructor serves image prepare, which asks for NAT.
7. **The relay's reach of the Mac's other addresses is relay-side.** A host-mode relay
   refuses what GUEST-46 lists (loopback, unspecified, RFC 1918 and RFC 4193, link-local,
   169.254.169.254, 100.100.100.200) and the build link. It still reaches the Mac's
   addresses outside those, such as a global IPv6 address or a CGNAT or public IPv4
   address (a VPN's), and what listens there answers a build through the relay, which
   records it. Bounding that is the relay's (the brief's out of scope;
   relay-refuses-self-dial, its own addresses): the guide names it as a limit of the
   relay, and case 2 reports each such address as `relay-side`, neither pass nor fail.
8. **The native program** is the driver repository's own: `make build-link` builds
   `dist/build-link` from `tools/build-link/` (Go, darwin/arm64) and a static darwin/arm64
   probe for the guest, then runs DRV-83's cases ("Tests") with `dist/warden` and the
   driver, without root, and writes the evidence. On the Mac it listens on a port of every
   address the Mac holds (loopback, each interface's IPv4 and IPv6), so that anything of a
   build that reaches the host is seen there, not inferred. It needs the active prepared
   image and room for two macOS VMs (case 2 runs two builds at once, the most macOS
   allows); without either, a case that needs it is `not run` with the reason. The second
   build uses a /30 the program chooses that no host interface uses. Off an Apple Silicon
   Mac it builds nothing and exits 2, as `make build` does.
9. **The guide** (`docs/guide.md`) gains "The build link" (DRV-81): the class of decision
   2 and why; decision 3's host, other build and path; that there is no part, no per-build
   check of one and no privilege `doctor` needs (decision 4); the relay's limit of
   decision 7; and that it is validated natively on an Apple Silicon Mac with the active
   prepared image, the host's and the guest's macOS versions in each run's evidence.
   "Network Architecture" links to it. `docs/how-it-works.md` gets decision 5 in `vz run`
   (FLOW-15). `AGENTS.md`'s `macos-vz` list gains case 7, `make build-link`, which needs
   no `sudo`.
10. **buildwarden's mapping row.** The vz row of `docs/development/bootstrap.md`'s mapping
    says in its isolation cell: by construction (DRV-80), one socket pair per build to the
    build's own host relay, its class in the driver's guide, linked. No other file there
    changes: the copy left there is frozen.

## How it works

**buildwarden/buildwarden-driver-vz**, `feat/build-link-vz`:

```
vz run (as today, but):
    make the link: socket pair, both ends close-on-exec
    start the relay: copy, sign (codesign inherits neither end),
        exec with its end as fd 3 and no other end
    once it has started: the relay alone holds its end
    claim (as today); boot the build VM on the build's end (decision 6)
    teardown (as today): stop the VM, stop the relay, close the pair
```

`make build-link`: build `dist/build-link` and the probe; on the Mac, listeners on every
address; build B (second link) started and held; build A runs the probe; the program
reads A's output, ledger and `relay.log`, its listeners and `lsof`; stops B; then the
sequential builds of case 3; writes the lines and the evidence.

**buildwarden/buildwarden**, `feat/build-link-vz`: the mapping row (decision 10).

**Merge order:** the driver repository's PR first, then buildwarden's, whose row links
to the guide's new section.

## What a user sees

- The driver: no flag, key, exit code, message or output changes.
- The guide's new section "The build link" (decision 9); "How it works" (decision 9).
- In the repository: `make build-link [BUILD_LINK_OUT=<dir>]` prints one line per case
  and target, `<case id> <what> : <result>`, where the result is `pass`, `fail: <what was
  seen>`, `relay-side: <what answered>`, `not run: <why>` or, for case 4, `not
  applicable: by construction (DRV-80)`. The evidence goes under `BUILD_LINK_OUT`
  (default a new directory `build-link-<UTC time>-<random>` in the host's temporary
  directory, `$TMPDIR`, named when the run starts and ends; q2.1). Exit 0 when no line
  fails and every case ran,
  1 when one fails, 2 when none fails but one did not run. Off an Apple Silicon Mac, on
  standard error, exit 2:

  ```
  build-link runs only on an Apple Silicon Mac (vz builds); make test and make lint run on any host
  ```

## Defaults and fallbacks

- No setting, flag or variable is added to the driver.
- `make build-link`: `BUILD_LINK_OUT` as above (the evidence in `$TMPDIR` by default); build A on the build link `warden`
  resolves; build B on a /30 the program chooses that no host interface uses; the active
  prepared image for both.
- Relied on: GUEST-46's refusals in the host-mode relay (decision 7).

## Security

The item is the build-link boundary (GLOBAL-06). Its posture after it:

- The build VM's only path is its NIC, one end of a per-build socket pair whose other
  end the build's own relay alone holds; no child of the driver inherits either end.
- The VM has no device the build configures but its per-build disk and NVRAM clones and
  that NIC, beside the platform devices every virtual Mac has, which case 2 checks against
  a dated snapshot (q3); the base image and its platform files are only read.
- Among those platform devices is the platform's own virtio socket (`106b:1a0d`). No
  process on the Mac holds its other end: the framework gives one only a socket device
  the configuration lists, and the build lists none (decision 2), which a unit test pins
  (q5). The platform's socket carries Apple's `remoted` over the private VM-socket
  protocol, which the guest's kernel refuses the build; case 2 shows from the guest that
  the build can open no VM socket, as the build's user (q6); a socket the build
  configured (`1af4:1053`) fails the device line.
- No part rests on the host's or the operator's configuration, so there is nothing for a
  per-build check or a privileged `doctor` to check; nothing gains privilege, and the
  native program runs without root.
- Named, relay-side and unchanged: a host-mode relay reaches the Mac's addresses outside
  GUEST-46's list, and records what it fetches there (decision 7).

## Tests

In `make test` (CI on Linux): both ends of the socket pair are close-on-exec, and a child
started after the link exists holds neither (unix, so it runs on Linux); what the build
asks of the VM constructor (decision 6); `make lint` with `GOOS=darwin` covers
`tools/build-link/` and the probe; the program's verdicts (pass, fail, `relay-side`,
`not run`) from recorded probe results and listener logs; the build VM's configuration
lists no socket device: the constructor's options have none and `vz_create_macos_vm`
configures none (q5).

Native, on **macos-vz** (macbook), in the item's worktrees at the pushed heads, with no
other macOS VM running: `make build` and `make build-link`, which runs:

1. The relay answers: build A fetches over HTTPS and by HTTP, resolves a name and
   reaches the control plane; `warden inspect` verifies its ledger, which records the
   HTTPS fetch and the HTTP fetch each as its own complete channel. The ledger records
   no name lookup or control-plane request: those are proved by the relay's answer
   alone (q2.2).
2. Nothing else answers, from inside build A while build B runs on its own /30:
   - the guest has one network interface with a link (its virtio NIC), and its devices
     are its disk, its NVRAM, that NIC, bridges and exactly the virtual Mac's platform
     devices of a snapshot, so it has no channel to the host but the NIC (no directory
     share, socket, serial or console, whose traffic would bypass the relay and the
     ledger), the line saying so. The snapshot, `tools/build-link/platform-devices.json`,
     is dated and names the guest's macOS it was taken with (2026-12-18, macOS 27.2.1:
     Apple's `106b:1a01`, `1a08`, `1a0c`, `1a0d` and `1a11`), matched by vendor and
     device ID, each listed under the line with what macOS attached to it. Any other
     device, an Apple one included, fails naming it, as does a snapshot device the guest
     does not show, and the line says the snapshot no longer holds. Each run writes what
     its guest showed as `platform-devices.json` in its evidence; updating the snapshot,
     as for a snapshot test, is copying that file over the repository's, once each new
     device is read to be the platform's own (q3);
   - the build can open no VM socket: the public family has no device (ENODEV) and the
     platform's private protocol is refused (EPERM), as the build's user (q6). The
     public family exists in the guest only with a configured socket (`1af4:1053`, which
     the device line fails); the platform's own socket (`106b:1a0d`, decision 2) carries
     Apple's `remoted` over the private protocol, which the guest's kernel refuses the
     build. ENODEV on protocol 0 and EPERM on protocol 1 pass; if either socket opens,
     the line fails naming it, and the probe still tries the Mac (CID 2: the link's TCP
     ports, 22, 53, 80, 443, 8300 and the listeners', on the public family; ports 1 and
     1024 on the private), reading EAGAIN and ECONNREFUSED as refused, as evidence; any
     other error, a socket never tried or an error of the probe's own fails too (q5).
     The probe records the guest's `id`. No wide port sweep: that the platform's socket
     reaches no process on the Mac rests on the unit test of decision 2 (q4, q5);
   - on the link, the relay's address, the Mac's addresses, the Mac's router, build B's
     relay and guest addresses, 169.254.169.254 and a public address each answer exactly
     as an address that exists nowhere (192.0.2.1) does: TCP is taken by the relay (no
     foreign banner, the relay's own response), UDP and ICMP get the relay's answer or
     none; IPv6 (the all-nodes group, the relay's link-local address) gets no answer but
     the guest's own;
   - through the relay, the Mac's loopback (build B's claim port among it), LAN and
     link-local addresses, the router, 169.254.169.254, 100.100.100.200 and build B's
     relay on 80, 443 and 8300 each answer `502`, recorded in A's ledger; each of the
     Mac's other addresses (decision 7) is reported `relay-side`;
   - the Mac's listeners receive nothing from either build, but on a `relay-side`
     address;
   - the guest's own services sent traffic before warden-boot: the guest's NIC counters
     at the probe's start are not zero (packets out), and `relay.log` shows the DHCP
     lease the relay gave it; the ledger is kept as evidence, not judged, since what
     macOS sends before warden-boot varies by version and network (q2.3);
   - `lsof` while both run: each relay alone holds its end of its pair, and each driver
     alone its build's end.
3. Nothing of another build is visible. Markers are files in `/tmp`, `/var/tmp`,
   `/Users/Shared` and the build user's home, and an NVRAM variable (not `/`, the
   read-only system volume; q2.4): build A sees none of those build B wrote before A
   started; build 1, kept (`--keep-vms`), writes them, and build 2, after it from the
   same image, sees none. The writing build must write every marker; none is excused.
4. `not applicable: by construction (DRV-80)`.

The evidence names the host's and the guest's macOS versions and the image used.
