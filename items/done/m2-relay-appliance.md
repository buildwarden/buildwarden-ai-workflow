# M2: the Linux appliance under qemu, with the VM-image launcher

## What and why

relay-core on the Linux appliance is untested until an appliance boots. The Go appliance
is built from an unpinned download, and seam 8 (FORM-32/35) contradicts how the Go init
addresses the build interface. This item builds a reproducible qemu image around
relay-native and boots it under the conformance harness through a new VM-image launcher,
so the pinned relay suites run against it. With `m2-relay-core`, it is M2's done-when.

## Decided by Jeff

All 2026-12-10, while scoping `m2-relay-core`.

- Split from M2, after `m2-relay-core`, priority 5.
- The appliance is Go's shape on a pinned, reproducible Alpine base: busybox init, the
  iptables rules unchanged, udhcpc on the upstream NIC. qemu only, x86_64 and aarch64;
  firecracker and Hyper-V come with their drivers.
- Amend relay-release-forms while it is a pre-release: FORM-32/35 allow an unaddressed
  build interface when the claimant always sends `build_link` (CLAIM-37 addresses it,
  CLAIM-38 refuses), and G3 is corrected (the Go init brings eth0 up unaddressed; its
  udhcpc runs on the upstream NIC). This item carries the amendment, since only its init
  needs it.
- No publication and no shape documents.

Design, 2026-12-11, pair sitting:

- The harness gains a `qemu` launcher beside `exec`, `oci` and `external`: qemu runs in
  the relay's network namespace the sandbox already builds, with a tap per link bridged
  to the build and upstream veths. The target gives the qemu binary, machine, kernel,
  initramfs, memory and a kernel command-line template over the harness's placeholders,
  so the appliance's boot keys live in its target, not in the harness. Readiness is the
  relay's own start line on the serial console.
- Upstream addressing: the init keeps Go's two modes, `warden.net=dhcp` (the default,
  for the qemu driver at M6) and `warden.net=static`; the launcher's target uses static
  with the sandbox's /30. No DHCP server in the harness.
- CLAIM-38's refusal becomes machine-checked: a target declares that its build interface
  holds no address before the claim, and the vm-mode no-`build_link` case then expects
  `400 claim refused: `. CLAIM-38's text does not change.
- Reproducibility is a nice-to-have, never a requirement: inputs are pinned, only so a
  release known to carry a critical CVE can be updated surgically. No byte-identical
  check.
- Alpine's latest stable branch, not Go's 3.21; regular moves to newer stable releases
  are part of the process, with as little manual friction as possible. Pin as little as
  possible, given how fast CVEs are found.
- The init keeps Go's shape: a busybox shell `/init` as PID 1, no inittab and no respawn
  (a respawned relay would be claimable again with the same token). When the relay exits,
  the init logs its status and powers the VM off. It passes `--claim-addr=<upstream
  address>:8301` and `--build-if=eth0` (FORM-29), brings the build interface up
  unaddressed, and accepts any token the relay accepts.
- The artifact, per architecture: a kernel and one initramfs with relay-native, the init,
  busybox and iptables baked in; direct kernel boot, no disk or firmware; `q35` on
  x86_64, `virt` on aarch64; each architecture built on its own runner.
- The amendment: FORM-32 and FORM-35's vm sentence allow an up, unaddressed build
  interface when the claimant always sends `build_link`, without the "gateway"; the
  release's conformance paragraph stops counting FORM-32 as the binary's; G3 is deleted,
  since the Go init then conforms.
- Pins: per the 2026-12-11 relaxed pinning, this item moves the relay's `INTERIM` to its
  specs PR's head; no tags. Specs merge first, then the relay. No native host: CI is the
  proof.
- Test tiers: every PR and trunk push builds both architectures' appliances; x86_64,
  under KVM, runs a smoke set of cases (boot, claim with `build_link`, lease, HTTP and
  HTTPS through the redirect, the claim port dropped from the build side, completion,
  power-off) and aarch64 boots and runs one claim to completion. The full suites on both
  architectures are a qualification run: on demand, weekly, and on a relay pre-release
  or release tag, outside `ci-ok`. M2's done-when is one green qualification run on both,
  linked in the PR. The harness gains `run -case <name>` (repeatable) for the smoke set.
- The Alpine update runs wholly in GitHub Actions: a scheduled job finds a newer stable
  point release or branch, rewrites the pins and opens the update PR. The loop engages
  only when that PR fails: then it takes over to assess and fix.
- The loop's side is its own change: `loop-takes-failing-update-prs`, an idea in the
  queue at the lowest priority.
- Simple updates merge automatically. A check script compares the update PR's pins with
  the trunk's: a simple version increase to the pins merges once CI is green; anything
  else is flagged for Jeff's review and merge. (Design approved in the sitting with this.)
- The update PRs are opened and merged by a GitHub App, so their CI runs unattended and
  their merges start trunk CI; Jeff creates and installs it.
- The scheduled update and the weekly qualification wait for `main`: GitHub fires
  schedules only from the default branch, and the relay's default stays `main`. Until
  the program merges there, Alpine moves by hand and a qualification run starts from a
  `qualify` label or a release tag.

Answers, 2026-12-11:

- q1, the firewall backend (Alpine 3.25's kernel has no legacy xtables): support both,
  chosen at boot by what the kernel offers, preferring nf_tables; the rules are unchanged.
  The console names the backend; with neither, the init stops and powers off.
- q2, the claim-port smoke case: left out of M2's smoke set; the rule and its case are
  the idea `claim-port-unreachable-from-build`.
- q3, from the review's f2 and f3: the redirect smoke case is deferred as q2 was, and the
  idea `claim-port-unreachable-from-build` widens to both firewall rules; `conformance run`
  skips nothing silently: appliance targets run only when named or through `-smoke`, and
  a named one not built is refused.

## Decided without Jeff

- The design's launcher is ready when a console line matches `ready`; the harness
  also waits, within the same start limit, until the claim endpoint accepts a
  connection, as the release launcher does: relay-native logs its start line before
  it binds, and under TCG three relay-claim cases dialled a refused endpoint.
- The design's harness checks name `[qemu]` keys; a `qemu` target must also declare
  `pre_claim_address = false` and `no_resolver_config = true`, since the guest's init
  owns the build interface and the harness gives a guest no resolver configuration.
  The qemu launcher needs root, as `oci` does.
- The relay-claim vm no-`build_link` case's refusal branch also checks the relay stays
  claimable after the 400 (CLAIM-48), and is then claimed with a `build_link`.
- The target format has no architecture key, so the relay has one target per
  architecture (`relay-appliance-x86_64.toml`, `-aarch64.toml`); `run -smoke` leaves
  out, with a line, the appliance of another architecture, and runs only the appliance.
  A `-target` named twice, unknown, of another `os` or of another architecture's
  appliance is refused, as one not built is (q3).
- qemu gets `-cpu host` under KVM and `-cpu max` under TCG, `-no-reboot`, and the
  kernel `panic=-1`, so a panic ends the VM.
- The init's NICs are `eth0` (build) and `eth1` (upstream) by name; `stop` powers the VM
  off, as the relay's exit does.
- The modules the init loads are listed in `appliance/modules`; the build adds what
  each needs from the kernel's `modules.dep` and writes their load order.
- The initramfs's cpio is written by xtask (sorted, owned by root, no times); downloads
  are cached under `target/appliance/cache` by sha256 and file name.
- A firewall rule that fails stops the boot (`init: stopped: firewall: <command>
  failed`), where Go's init went on without it: a relay must not start behind a partial
  firewall.
- `appliance/modules` names each module with its set: `base` (required) and one set per
  backend. The build keeps a backend set only when the kernel has all of its modules,
  says which it left out and why, and fails when it keeps neither; the init loads each
  kept set, skipping a module another set loaded.
- `check-pins` requires the `[appliance]` tables, now that they exist: `appliance update`
  rewrites them and cannot start from none.
- The qemu launcher gives each virtio NIC `romfile=`: a kernel booted directly needs no
  option ROM, and the arm runner's qemu has none, so the NIC was refused.
- The design puts the App's id and key in the relay's Actions secrets; they are
  secrets of an environment, `appliance-update`, whose deployment branches are the
  default branch alone, which both update jobs declare: repository secrets reach any
  pushed branch's workflow, and the security note says only the two update workflows
  reach the key (review f1).

## Merge order

1. buildwarden/buildwarden-specs#16 (the launcher, `-case`, `pre_claim_address`, the
   FORM-32/35 amendment).
2. buildwarden/buildwarden-relay: the appliance; its conformance modules pin #16's head.
