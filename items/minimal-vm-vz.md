# The minimal Linux VM boots on vz and passes the relay suites

## What and why

The vz driver's relay is to run in the minimal Linux VM (vz-relay-vm). This proves the image there first. Split from minimal-vm-firecracker-vz.

## Decided by Jeff

- 2026-12-23: the brief as written in "Brief: the vz driver's relay in a Linux VM" (https://claude.ai/artifact/KiwGqYrz4LDkJwojaazLZ2),
  approved on a card.
- 2026-12-23: the vz work comes out of the firecracker item, at priority 4.
- 2026-12-23: the claim goes over the VM's network, as for the other VM drivers, not over a VM socket.
- 2026-12-23 (q1, on a card): the suites run with the relay VM's upstream interface on a socket to the harness, not on
  VZ's NAT as the brief's approach has it. One separate check is on the NAT: the image boots, gets its lease by DHCP and
  answers on its claim port.

## What the Mac probe found

2026-12-24, `evidence/minimal-vm-vz/probe/RESULTS.md`:

- The image boots on VZ and gets a lease from its NAT as it is, so the init does not change. Both NICs work as sockets.
- From the attended session the claim port answers over the NAT at once. From a launchd agent, which is how the
  scheduled runs start, it never does: `no route to host`. Local Network privacy is the likely cause, not a confirmed one.
- Whether that permission can be given to the scheduled runs has not been tried, so it is not known to be refused, and
  Jeff's choice of the VM's network is not reopened. This item does not need it. vz-relay-vm does, if its macos-vz
  builds are to run in the scheduled runs. To try it, at the Mac's screen: `probe.sh agent DIR`; allow what macOS asks
  about, or what it lists under System Settings > Privacy & Security > Local Network; `agent` again; then `rebuild` and
  `agent`, which shows whether a rebuilt program must be allowed again. If it cannot be given, ask Jeff then.

## Decided without Jeff

- The runner is a separate Swift program the harness starts as it starts qemu, so the harness needs no cgo and only the runner needs the entitlement.
- Its source is in the harness's module, and the relay's `conformance build` compiles and signs it from the pinned module, so runner and launcher are always of one commit.
- A vz target must be on a frame link with `kernel_interface = true`: what VZ boots here is a Linux image.
- The macos-vz round runs the image's qemu target too, since the two launchers share their code.
- No loop profile changes: a full round takes minutes, and a profile for buildwarden-specs is an idea of its own (specs-no-profile-no-seam-review).
- The NAT's check is a command of the relay's, `cargo xtask appliance check-vz`, not a harness target: it needs no suite,
  and `appliance check` has the parts it uses.
- It names Local Network privacy as the likely cause when the VM has its lease and the last error is `no route to host`.
- The macos-vz round is an attended session's, as the relay's Mac rounds have been: the scheduled runs allow neither
  `cargo` nor `gh`, and this item does not widen them.
- The NAT's check gives the runner the build link's socket as its standard input: any other descriptor takes `unsafe`,
  which xtask forbids. So that socket keeps macOS's own buffer sizes, not the harness's 4 MiB; nothing is sent on it.
- The runner answers SIGTERM by stopping its VM and then exiting, where the probe's was ended by the signal itself, as
  the design's "ends its VM and exits" asks. `check-vz` kills the runner, as `appliance check` does qemu.
- The start, readiness, log and stop that both VM launchers use moved from the harness's `qemu.go` to `vm.go`.
- The harness is `conformance v0.3.0-dev.5` next, by the specifications' release rules, so every specification's
  `go.mod` names it and each needs its next development tag for the relay's pins.

## Merge order

1. buildwarden-specs#24. Then Jeff makes the development tags, the harness's `conformance/v0.3.0-dev.5` first, then
   `relay-claim/v0.2.0-dev.4`, `relay-guest-api/v0.2.0-dev.3`, `collector-outputs/v0.2.0-dev.4`,
   `collector-inputs/v0.2.0-dev.3`, `bootstrap-config/v0.2.0-dev.3` and `relay-release-forms/v0.1.0-dev.4`.
2. buildwarden-relay#21, whose last commit moves the pins to those tags and empties `INTERIM`.
