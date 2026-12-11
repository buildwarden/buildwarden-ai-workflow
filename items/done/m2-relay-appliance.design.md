# m2-relay-appliance: design

Refs: specs = buildwarden-specs@9c2b093, relay = buildwarden-relay@e252e4d (each
`origin/program/componentization`), bw = buildwarden@87616d04 (`origin/main`), the Go
appliance being bw:tools/relay-vm/.

## Decisions

The brief's approach, unchanged in substance:

1. **Go's appliance shape on a current Alpine base.** A kernel and one initramfs per
   architecture: a busybox shell `/init` as PID 1, the iptables rules of
   bw:tools/relay-vm/init:246-262 unchanged, and relay-native as the init's one child.
   Why: the shape is proven, and the firewall is the environment's (seam 7), not relay
   code. The rules run on either of two backends, chosen at boot by what the kernel
   offers, the newer first (q1): iptables on nf_tables (`iptables-nft`) when the kernel
   has nf_tables, legacy iptables (`iptables-legacy`) otherwise. The console names the
   backend chosen, `init: firewall: nf_tables|legacy`; with neither, the init stops with
   the reason and powers off. CI proves the nf_tables path (Alpine 3.25's kernel has no
   legacy xtables); the legacy path is unproven until a kernel that has it boots it.
2. **The relay-release-forms amendment**, while the document is a pre-release:
   - FORM-32: in vm mode the environment gives the build interface up; it MAY leave it
     unaddressed when every claim it makes carries a `build_link` (CLAIM-37 addresses
     it, CLAIM-38 refuses otherwise). The "gateway" goes from FORM-32 and FORM-35's vm
     sentence: the relay is the build link's gateway.
   - The Conformance paragraph's binary meets FORM-28 to FORM-31 and FORM-33; a
     launcher's environment meets FORM-32 to FORM-38. FORM-32 is the environment's.
   - G3 is deleted: the Go init brings eth0 up unaddressed and runs udhcpc on the
     upstream interface, which the amended FORM-32 allows.
   - Why: every VM driver sends `build_link`, so a per-build boot address would serve
     nothing.
3. **The harness gains a `qemu` launcher** beside `exec`, `oci` and `external` (seam-specs
   a6). Why: whoever first boots an image builds it; the appliance's boot keys stay in
   its target, so the harness learns no image format.

Settled in the sitting:

4. **qemu runs in the relay network namespace the sandbox builds**, with one tap per link
   bridged to that link's veth, the build link's first. The guest's NICs therefore sit on
   the same links an exec relay's do, and no case changes for the launcher. Readiness is
   the relay's start line on the serial console, matched by the target's pattern: the
   sandbox's listening-socket check cannot see a guest, and a probe could count as a
   claimant.
5. **The init keeps Go's two upstream modes.** `warden.net=dhcp` (udhcpc, the default,
   for the qemu driver at M6) and `warden.net=static` (`warden.nat_ip`,
   `warden.nat_prefix`, `warden.nat_gw`). The harness's target uses static, with the
   sandbox's /30. Why: no DHCP server in the harness for one shell line.
6. **The init.** No inittab and no respawn: a respawned relay could be claimed again with
   the same token. It brings the build interface up unaddressed, starts
   `relay --mode=vm --claim-addr=<upstream address>:8301 --build-if=eth0` with
   `WARDEN_CLAIM_TOKEN` from `warden.claim_token`, and when the relay exits logs
   `init: relay exited (<status>)` and powers the VM off. It accepts any token made of
   RFC 6750 b64token characters (the harness's are 32 hex digits; Go's init wants 64).
   The build NIC is the first, the upstream NIC the second, as Go's.
7. **The artifact.** Per architecture, a kernel and one gzip'd newc initramfs holding the
   init, busybox, both iptables backends' binaries and libraries, the kernel modules the
   init loads (each backend's as the kernel has them),
   and relay-native: no disk image, no firmware, direct kernel boot. `q35` on x86_64,
   `virt` on aarch64. Each architecture is built on its own runner, from its own static
   musl relay-native.
8. **Alpine's latest stable, pinned as little as possible.** One Alpine point release
   (version and sha256 of its netboot and minirootfs tarballs: kernel, modules and base)
   and the packages of both iptables backends, `iptables` and `iptables-legacy` with
   their libraries (version and sha256). Pins exist only so a release known to
   carry a critical CVE can be updated surgically. Byte-identical output is a
   nice-to-have: nothing checks it.
9. **The Alpine update runs in GitHub Actions, and a simple one merges itself.** A
   weekly workflow reads Alpine's latest-stable release file; on a newer point release
   or stable branch it rewrites the `[appliance]` pins and opens a PR labelled
   `appliance-update`, as a GitHub App, so the PR's own CI runs unattended and its merge
   starts trunk CI (the default token's PRs wait for a person to approve their runs, and
   its merges start nothing). When CI on the PR ends, a second workflow runs
   `cargo xtask appliance check-update` on the PR's whole diff against the trunk: a
   simple version increase with CI green is merged by the App at that head; anything
   else, or CI red, is labelled `needs-review` and waits for Jeff. A simple increase is
   a diff in `pins.toml`'s `[appliance]` table alone, where Alpine moves to a higher
   point release of the same stable branch, each package to a higher version, and every
   URL changes only in those versions. A new stable branch is not simple. Because the
   check reads the whole diff at merge time, a fix pushed onto an update PR is never
   merged without Jeff. The loop's take-over of a red one is
   `loop-takes-failing-update-prs`.
   GitHub fires scheduled and `workflow_run` workflows only from the default branch, the
   relay's `main`: both start when the program merges to `main`. Until then the pins
   move by hand, in a PR like any other.
10. **Test tiers.** Every PR and trunk push builds both appliances; x86_64 under KVM runs
    the smoke set (Tests), aarch64 boots and runs one claim to completion. The full
    suites on both architectures are the qualification run, outside `ci-ok`: on a PR
    labelled `qualify`, on a relay pre-release or release tag, and, once the workflow is
    on `main`, weekly and on demand. M2's done-when is one green
    qualification run on both, linked in the PR. Why: relay-native already runs every
    suite in vm mode on each PR; the appliance adds the kernel, init, firewall and boot
    channel, and the arm runners emulate.
11. **The harness gains `run -case <name>`**, repeatable, to run named cases of a suite.
    Why: the smoke set, and debugging one case.
12. **CLAIM-38's refusal is machine-checked.** A relay target may declare
    `[relay] pre_claim_address = false`: its build interface holds no address before the
    claim. The vm-mode no-`build_link` case then expects `400 claim refused: `, and
    otherwise keeps expecting acceptance. CLAIM-38's text is unchanged.
13. **Pins and order.** Per Jeff's relaxed pinning, the relay's `INTERIM` moves to the
    head of this item's specs PR and its conformance modules pin that commit; no tags.
    The specs PR merges first, then the relay's. No native host: CI is the proof.

## How it works

### buildwarden-specs (`feat/m2-relay-appliance`)

- **relay-release-forms/v1.md**: Decision 2's text. not-machine-checked.txt keeps
  FORM-32 and FORM-35, each reason adding that the relay suites run an appliance target
  with `pre_claim_address = false`. CHANGELOG under its `v0.1.0` heading.
- **The `qemu` launcher** (conformance/launch, conformance/target), Linux, as root:
  ```
  start instance:
    sandbox: relay namespace, build veth bwb… and upstream veth bwu… as for exec
    in the relay namespace: per link, a bridge holding the veth's relay end and a tap
    the build-link's tap is created first; MACs are fixed per link
    run <qemu.binary> in the relay namespace:
      -machine <qemu.machine> [-accel kvm when /dev/kvm opens, else tcg] -m <memory_mib>
      -kernel <qemu.kernel> -initrd <qemu.initrd> -append <qemu.append, placeholders filled>
      -nodefaults -display none -serial stdio, virtio-rng, the two taps as virtio-net
    keep the serial console as the instance's log (FORM-39)
    ready when a console line matches <qemu.ready> within StartLimit; else fail the case
  claim endpoint: the relay's upstream address, port 8301 (as exec)
  stop: SIGTERM qemu, then SIGKILL after a grace; remove taps and bridges with the sandbox
  ```
  Placeholders for `append`: `{token}`, `{upstream_addr}`, `{upstream_prefix}`,
  `{upstream_gw}`; `{claim}` and `{build_if}` are refused (the init owns both).
  `pre_claim_address = false` skips the sandbox's pre-claim address on the build link.
  Declared: `FreshInstances` true; `ResolverConfig` false (`no_resolver_config` is
  required). Unit tests use a fake qemu, as oci's use a fake runtime.
- **`run -case <name>`**: unknown names are a usage error naming the suite's cases.
- **relay-claim**: the vm-mode no-`build_link` case splits on `pre_claim_address`
  (Decision 12); CHANGELOG under `v0.2.0`. conformance CHANGELOG under `v0.3.0`.

### buildwarden-relay (`feat/m2-relay-appliance`, after the specs PR)

- **appliance/**: the init, the module list, and the iptables rules as the init writes
  them. `cargo xtask appliance build` (Linux, network) fetches the pinned tarballs and
  packages, checks each sha256, takes the kernel and its modules from the netboot
  tarball, the base from the minirootfs, layers the iptables packages, adds the staged
  static relay-native, and writes `target/appliance/<arch>/{vmlinuz,initramfs}`. An
  aarch64 kernel that is an EFI zboot image is unpacked to a plain `Image`, so direct
  boot does not depend on the qemu version.
- **pins.toml `[appliance]`**: per architecture the Alpine version and the tarballs' and
  packages' URLs and sha256s; `check-pins` holds their form.
- **conformance/targets/relay-appliance.toml**: `launcher = "qemu"`, mode vm, link ip,
  `build_link`, `pre_claim_address = false`, `no_resolver_config = true`,
  `token_required = true`, `append = "console=<ttyS0|ttyAMA0> quiet warden.net=static
  warden.nat_ip={upstream_addr} warden.nat_prefix={upstream_prefix}
  warden.nat_gw={upstream_gw} warden.claim_token={token}"`, and `ready` matching the
  relay's start line.
- **`cargo xtask conformance run`** runs, by default, every target that needs no
  appliance. An appliance target runs only when asked for (q3): named with
  `-target <name>` (repeatable), every suite in full, or through `-smoke`, which passes
  the smoke set's `-case` names. A named appliance that is not built is refused with
  `run cargo xtask appliance build first`. The qualification run names its runner's
  appliance.
- **CI**: the `appliance` job on ubuntu-24.04 (KVM granted by a udev rule) and
  ubuntu-24.04-arm builds the appliance and runs the smoke tier, inside `ci-ok`. A
  `qualification.yml` runs the full suites on both (Decision 10's triggers), with a
  timeout sized from a measured run.
- **The update** (Decision 9): `appliance-update.yml` (schedule, `workflow_dispatch`)
  takes an App token from `actions/create-github-app-token`, with the App's id and key
  in the relay's Actions secrets `APPLIANCE_UPDATE_APP_ID` and
  `APPLIANCE_UPDATE_APP_KEY`. It runs `cargo xtask appliance update` (fetch the release
  file, rewrite the pins, check each new sha256 by download), then pushes
  `appliance-update/<version>` from the trunk and opens the PR; an open update PR that
  is behind the trunk is brought up to date through the REST update-branch call, never
  a force-push. `appliance-merge.yml` (`workflow_run` on `ci` completing, for
  `appliance-update/*` heads only) runs `check-update` and either merges with the
  ruleset's merge method at the checked head SHA or labels `needs-review`. Neither
  workflow checks out or runs the PR's code with the App token: `check-update` runs
  from the trunk's checkout and reads the PR's diff through the API.
- **Jeff's setup, once, when the program reaches `main`**: create the App (contents and
  pull requests write, on the relay only), install it, add the two secrets and the
  labels `appliance-update`, `needs-review` and `qualify`. The workflows refuse, naming
  what is missing, until then.
- **INTERIM** moves to the specs PR's head; the conformance modules pin it.
- **Docs**: README and docs/running.md gain "The appliance" (boot keys, NICs, firewall,
  console, exit); CONTRIBUTING the build and the tiers.
- **Loop profile**: `appliance/` joins `triggers.security`.

## What a user sees

- **Boot keys** (kernel command line, Go's names): `warden.net=dhcp|static`,
  `warden.nat_ip`, `warden.nat_prefix` (1 to 30), `warden.nat_gw`, `warden.claim_token`.
  A missing or malformed key: `init: stopped: <reason>` on the console, then power-off.
  `warden.dns` is refused as in Go.
- **Console**: `init: <step>` lines, among them `init: firewall: nf_tables|legacy`, then
  the relay's own log; last, `init: relay exited (<status>)`.
- **Harness target keys**: `launcher = "qemu"`; `[qemu]` `binary`, `machine`, `kernel`,
  `initrd`, `memory_mib`, `append`, `ready`, each required, with no default;
  `[relay] pre_claim_address` (default true, today's behaviour). Refusals name the key.
- **Harness flag**: `run -case <name>`, repeatable.
- **xtask**: `cargo xtask appliance build`, `update` and `check-update`;
  `cargo xtask conformance run -smoke` and `run -target <name>`.
- **On GitHub**: update PRs labelled `appliance-update`, simple ones merged by the App,
  others labelled `needs-review`; a `qualify` label starts a qualification run.

## Defaults and fallbacks

- `pre_claim_address` defaults to true, so every existing target is unchanged.
- The `qemu` launcher uses KVM when `/dev/kvm` opens and TCG otherwise, and logs which.
- `warden.net` defaults to `dhcp`, as Go's.
- `cargo xtask conformance run` with no flag runs the targets that need no appliance,
  naming each it leaves out; no appliance target is skipped once asked for (q3).
- No other default: every `[qemu]` key is required.

## Security

- **The firewall** (seam 7) is Go's rules, unchanged: FORWARD dropped except established,
  the build side's 80, 443 and 53 redirected to the relay, 8301 and ICMP dropped from the
  build side, masquerade upstream. They run through iptables on nf_tables when the kernel
  has it, legacy iptables otherwise (q1): the same commands and rules either way. A rule
  that fails, or a kernel with neither backend, stops the boot: no relay starts.
- **No respawn**: a relay that exits is not claimable again; the VM powers off.
- **The claim token** is on the kernel command line, as Go's: visible in the host's
  process list and the guest's /proc/cmdline. BOOT-06 allows it.
- **Supply chain**: every download is checked against its pinned sha256 before use. An
  update merges without Jeff only when its whole diff is a version increase within one
  Alpine stable branch and CI is green; the merge names the head SHA it checked, so a
  later push cannot ride along.
- **The App's key** is reachable only by the two update workflows, which run from the
  default branch and never execute PR code; the App can write to the relay alone.
  `pins.toml` and `.github/` stay security-trigger paths.
- **The launcher** needs root for taps and bridges, as oci does, and runs qemu in the
  relay namespace only.

## Tests

- **Specs**: target-format tests for the `qemu` table and `pre_claim_address`; the
  launcher with a fake qemu (argv, placeholders, readiness, stop); `-case`; the relay-claim
  case's two branches against the in-process attachment.
- **Smoke tier** (relay CI, every PR): x86_64 under KVM runs the cases for a claim with
  `build_link` and its lease (CLAIM-37), the claim without one refused (CLAIM-38), a
  proxied HTTP and HTTPS request to the relay's build address, and completion; aarch64
  runs one claim to completion. The VM powers off after each. No case checks the
  firewall's rules: neither the claim port dropped from the build side (q2) nor the
  build side's 80, 443 and 53 to any address redirected to the relay (q3), since no rule
  says them; the idea `claim-port-unreachable-from-build` adds both rules and their
  cases.
- **Qualification** (relay CI): the five relay suites in full on both architectures; one
  green run, linked in the PR, is M2's done-when.
- **The update**: xtask unit tests with fixture release files and pin tables for
  `update` (rewrites) and `check-update` (a point release passes; a new stable branch, a
  lower version, a changed host, a changed sha256 with no version change, a second
  changed file each fail with their reason).
