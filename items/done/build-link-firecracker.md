# The firecracker driver enforces and proves the build-link guarantee S3 defines, in its own native validation

## What and why

S3 put the build-link guarantee into the driver contract (DRV-79 to DRV-83): only the build's own relay answers the build; each configuration is by construction or by configuration; the driver's docs state it; a per-build check refuses with a fixable error and a privileged doctor reports every part; native cases 1 to 4 prove it. The firecracker driver does not meet it: both configurations are by configuration but the docs call them topological; nothing checks the slot after acquireSlot (sysctls drifted in native runs); doctor checks only that the bridge table and the jumps exist.

In the extracted repository, in this order: classify each configuration; fix the driver-side holes; the per-build check and doctor's parts; the docs (DRV-81); a repeatable native script for DRV-83 cases 1 to 4. buildwarden's docs/development/bootstrap.md mapping row names the class, as a second work entry. A per-build slot check after acquireSlot (sysctls, bridge ports, addresses, firewalld); doctor reads the chains and the table against setupSteps; it takes in firecracker-firewalld-refused (refuse only when wfc+u is not in the trusted zone), which then closes; cases 1 to 4 as a script under root, the firewalld case on Jeff's cloud Linux machine once its host is named.

A note from the old loop's `backlog/native-gaps.yaml` and `backlog/observations.yaml`, on the frozen `workflow` branch of buildwarden/buildwarden, attached 2026-12-09 on Jeff's word:
if this item reworks `checkPosture` or the DRV-82 per-build check, take in
`firecracker-firewalld-refused` (refuse only when `wfc+u` is not in the trusted zone), and
that idea closes. Validating it needs a firewalld (Fedora or RHEL-family) KVM host.

## Decided by Jeff

- Each driver converts (where it is not yet a binary) and moves to its own repository in one step, as the Hyper-V pilot does; the five move in parallel (2026-12-14).
- Two items per driver: extract-<driver>, then build-link-<driver>, one item per driver each, not split further (2026-12-14).
- Validation needs no minimal collector and no Rust relay pre-release: warden, driver-conformance and the Go relay are built from buildwarden at the driver repository's kit pin (relaxed pinning, a commit, no tags); M6 re-proves each changed link (2026-12-14).
- Registry and install publishing is a later step per driver, once Jeff's registry/install design lands (2026-12-14).
- The copy left in buildwarden is frozen and removed in a later step after the install design (the generalized K3b) (2026-12-14).
- The Linux cases (Linux qemu, a native Linux container runtime, a firewalld KVM host) go to a dedicated cloud Linux machine Jeff is setting up, not WSL2 (2026-12-14).
- The loop profiles of the five driver repositories land first (driver-loop-profiles), so every extraction is gated from its first build; Jeff names them in config.yaml, program/componentization first, after that item merges (2026-12-14).
- The firewalld case runs on linux-amd64-tester1, the linux-kvm host, where firewalld is installed strictly for testing (q1.1, 2026-12-18).
- buildwarden's work entry merges after the driver repository's, whose guide section its mapping row links to (q1.2, 2026-12-18).
- Without `-out`, `sudo dist/build-link` keeps its evidence under `dist/build-link-evidence/<UTC time>/`, beside the binary, which keeps its name (q2.1, 2026-12-18).
- Case 1 checks the ledger for the HTTPS fetch, the HTTP fetch and the artifact as complete channels; the ledger records no name lookups, so the name is proved by the relay's answer alone (q2.2, 2026-12-18).
- `setup --slots N` leaves exactly N slots: it removes the slots numbered N and up that it finds (their interfaces), still refusing while any slot is in use and reloading every rule, and says how many it removed (q3, 2026-12-18).

## Decided without Jeff

- Both configurations, disk-image and direct-boot builds, are by configuration, one class: each puts the build VM's only NIC on a slot setup makes as root, reused by later builds, whose upstream TAP holds a host address; everything else on a build's paths is made per build.
- The parts are slot interfaces, slot sysctls, slot addresses, firewalld and slot rules; every expectation comes from setup's own list, so setup and the checks cannot drift apart.
- The per-build check runs right after acquireSlot, before staging and the relay VM, so a refusal is DRV-54's first row and fails fast; it checks only the taken slot, does not try another, and the probe checks only ip_forward, the one part that is no slot's.
- A TAP of the taken slot already attached to a process is refused: it would be a second endpoint on the build's segment, or a holder the build cannot share.
- doctor reports each part over every owned slot; as root it compares every rule with setupSteps', derived from the slots present, their owner and the default route; without root slot rules is skip, never sound. The FORWARD policy stays a separate host-posture line, since it is the host's routing, not the build link.
- Setup makes each slot exactly as the parts state (removes a foreign bridge port, flushes the bridge's and the bridge TAPs' addresses, recreates a TAP another user owns), so its fix stands for every per-build refusal but firewalld's and an attached TAP's; today a slot with another user's TAPs sends that user back to a setup that changes nothing.
- firewalld's zone is asked of firewalld itself per upstream TAP, and the fix names the TAPs one by one in a loop: today's wfc+u puts + mid-name, which no firewalld or iptables wildcard covers. The fix ends by re-running setup, since a firewalld reload can remove the slot rules.
- The native cases are a Go program, built by make build-link and run as sudo dist/build-link: it breaks each part for real as root, one at a time, restores it, and runs builds and doctor as the sudo user; it refuses to start while a slot is in use.
- The guide states the slots' rules itself, moved from buildwarden's Network Isolation, and stops linking there; in buildwarden, beside the mapping row, that page's firecracker heading "Topological Isolation" becomes "Isolation by Configuration" with a link to the driver's guide, since it states the class the item corrects; nothing else of the frozen copy changes.
- The relay's upstream reaching the LAN and metadata addresses is left to relay-refuses-self-dial (out of scope); the guide says the relay records what it fetches.
- dist/build-link starts firewalld only for its firewalld case and puts it and the trusted zone back as it found them, and runs the other cases with firewalld as found: firewalld is on the host for testing, not as its firewall; without firewalld installed that case is reported not run (exit 2), never passed, so a session gives the step back.
- The firewalld case expects what is right for whether firewalld answers the build's user, and records which: the per-build check cannot see a zone firewalld refuses to tell it (DRV-82), so neither answer is a fail.
- doctor does not report a TAP held by a process: held is unsound only at a build's start, and between builds a `--keep-vms` build holds its TAPs rightly; the per-build check refuses it.
- Setup also takes `wfc<i>u` off any bridge and remakes a `wfc<i>b` that is not a bridge, so its fix covers every interface refusal.
- dist/build-link judges the relay's own ports on every address it probes: port 80 by the relay's 502, port 443 by a certificate the build's relay CA signed, port 53 as the relay's by its redirect; every other port must not answer, not even with a refusal.
- A TAP that is down, or whose carrier cannot be read, refuses the build at its start with setup's fix (`<tap> is down`, `<tap>'s carrier cannot be read: <error>`): the kernel refuses a down TAP's carrier, so whether a process holds it is unknown, and setup sets every slot link up. doctor does not report it, as for a held TAP (review f3).
- Only firewalld's authorization refusal (firewall-cmd's exit 253, "Authorization failed") is firewalld not answering the user. Any other failure of `firewall-cmd --get-zone-of-interface` is part `firewalld` unsound, `firewalld did not tell the zone of wfc<i>u: <error>`, with the fix to make that query answer: the build refuses, doctor FAILs, setup refuses (review f2).
- dist/build-link's last line, `end`, re-runs setup and then `sudo warden doctor`, kept as evidence; either failing fails the line and the run, exit 1 (review f4).
- Case 1 finds the HTTPS and HTTP fetches as closed channels of their method and URL, and the artifact by its name, in `warden inspect --json` (review f5).
- The directories `dist/build-link` makes above its evidence directory go to the sudo user with the evidence, so the user's `make clean` can remove them.
- A killed process (a VMM, or a build's driver) counts as gone only once its whole thread group has exited: while a large guest's memory is freed its executable can no longer be read but its TAPs are still open, and reap, clean and the next build's acquireSlot took it for gone, so the next build's check found its slot's TAPs held (linux-kvm, the suite after its kill case). Each kill now waits for that, reapWait (10 s) at most, acquireSlot's too (it waited 5 s).
- dist/build-link runs the holder build as warden itself, with the user's credentials and its own process group, not under runuser, which passes no SIGINT on, so its warden outlived case 2; case 2 fails when the holder ended before the case did.
- The probe waits 4 minutes for a request the relay carries upstream: the slot rules drop the relay's packets to the host and the other slots, and the relay's dial has no timeout of its own, so its 502 comes only when the relay VM's kernel gives up the connect (about 127 s).
- The rules the unit tests compare with were recorded from setupSteps applied in a network namespace with iptables 1.8.10 (nf_tables backend, whose IPv4 output matched legacy's byte for byte) and nft 1.0.9; legacy ip6tables could not be recorded there.

## Merge order

1. buildwarden/buildwarden-driver-firecracker #3.
2. buildwarden/buildwarden #196, whose mapping row links to the guide section #3 adds.
