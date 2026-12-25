# The relay loses its unikernel and host mode, and is one crate: design

Two repositories, one PR each on `program/componentization`:
`buildwarden-specs` first, then `buildwarden-relay`. It starts from what
`relay-shape-linux-vm` left: a release carries the shape `linux-vm/v1`, and
its check boots that image in the harness's sandbox.

It replaces `relay-unikernel-removal`, whose design is folded in here, and the
idea `relay-host-mode-removal`.

## Decisions

1. **The brief's approach, unchanged.** The unikernel, host mode and the crate
   split go, with every exception only they needed. Why: no driver uses either
   form, and each costs code, forks, compilers, CI or a rule of its own.
2. **One crate, `crates/relay`,** package `relay`, binary `relay`, with a
   library beside a thin `main.rs`. Why a library: `xtask/tests/truststore.rs`
   runs keytool and OpenSSL, which relay code may not, so it lives in xtask and
   links the relay. The library exports only what `main.rs` and that test use;
   everything else is private, so the compiler reports what nothing uses.
3. **The I/O traits stay** (`Stream`, `Dialer`, `Listener`, `Datagrams`,
   `DatagramDialer`, `Platform`); `Frames` goes. Why: vm and container mode are
   two platforms still, and the in-memory tests stand on them.
4. **Only the networking modules open a socket.** The scan's rule on
   `tokio::net` and `std::net`'s sockets holds every relay file but those under
   the one directory the Linux entry code sits in. Why: it is today's rule
   for relay-core, by path where it was by crate. The scan also names the
   sockets of `nix`, `netlink-sys` and `std::os::*::net`: relay-core did not
   depend on the first two, and one crate's every file can name them.
5. **One lint table.** The workspace's holds `unsafe_code` and the denied
   clippy lints at `forbid`, and every member inherits it. relay-core's and
   relay-native's own tables go, with check-pins' code for them and the
   fixtures `core-lints`, `native-lints`, `hermit-lints` and `no-core`. Why:
   the exceptions were for the entry crates; tried on 2026-12-24, the relay,
   xtask and the init all compile with the nine and `unsafe_code` at `forbid`.
6. **No `unsafe` is left, and no way to allow one.** The scan's list of sites
   goes with its two entries, and with it the fixtures
   `unsafe-beside-adoption` and `unsafe-beside-packet-socket`. The reasoning
   Jeff gave for when `unsafe` is acceptable stays in `docs/invariants.md`, as
   what a proposal for one must meet.
7. **Host mode goes from the binary:** `--mode=host`, `--fd`, the frame
   socket, relay-core's `frames` module, its DHCP and DNS wiring, the claim's
   host-mode rule, `smoltcp`, and `deny.toml`'s `skip` for `bitflags` 1.3.2.
   `--fd` becomes an unknown argument, and `host` a mode the binary does not
   run. No special message for either (nothing launches them).
8. **The unikernel goes:** `crates/relay-hermit`, `xtask/src/unikernel.rs`,
   `pins.toml`'s two Hermit toolchains and three `[forks.*]`, the parts of
   `check-pins --online` that read the forks and Hermit's channel, the gate's
   `hermit` step, the Hermit fixtures and targets, the nightly installs in CI.
   Nothing with `cfg(target_os = "hermit")` is left. `check-pins --online` and
   CI's weekly `pins-online` job stay, for what is left of them: each file of
   the appliance kernel's source is where its pin says, with its sha256 (Jeff,
   q1). Why: a release links that source beside its GPLv2 offer, and only this
   check reports a link that dies between two moves of the Alpine pin.
9. **No MSRV of Hermit's.** `rust-version` and `incompatible_msrv` go, so the
   nine lints become eight, and so does the feature-gate scan for relay code:
   the pinned stable rejects one itself (E0554). The init's scan stays, and so
   does the `clippy::msrv` row, a suppression still.
10. **`relay-release-forms` loses host mode.** `--fd` leaves the launch
    interface, `host` leaves `modes`, FORM-43 is withdrawn (its number is not
    used again), and FORM-8, FORM-28, FORM-29, FORM-35 and the binary entries'
    example lose their host-mode clauses. Why: it specifies releases, and no
    release will carry the mode.
11. **The release check starts the binary in container mode** with
    `--build-if=lo`, on a loopback claim address, for its start and its
    refusals, which omit `build-if` where they omitted `fd`. Why: the interface
    is read at the claim (CLAIM-54), and these cases are never claimed, so it
    needs no frame socket, privilege or sandbox. The harness's sandboxed start
    of a release's binary goes, and with it `hostLink`; the sandbox stays for
    what `relay-shape-linux-vm` added, the boot of a release's image
    (`StartVM`, `RunVM`, `Declared.Boots`), which is unchanged.
14. **The release attachment's names say what they start:** `StartHost`,
    `RunHost` and `Declared.HostBinary` become `StartBinary`, `RunBinary` and
    `Declared.Binary`, the case `host-start` becomes `start`, and
    `attach.Omissions` is `mode`, `claim-addr`, `build-if`, `token`. Why: they
    no longer start host mode, and a name that says it would mislead.
12. **`relay-claim`, `relay-guest-api` and the harness's host-mode support
    stay.** Why: the Go relay serves vz in host mode until `vz-relay-vm`
    merges, and buildwarden runs their host-mode cases against it. The Go
    relay goes whole in the migration; these go in `host-mode-specs-removal`.
13. **`spike/` stays as it is,** the M0 record, outside the workspace.

## How it works

**buildwarden-specs** merges first: `relay-release-forms` (text, schema, cases,
`not-machine-checked.txt`, changelog), the harness's release launcher
(`conformance/launch/release.go`, `attach.Release`, `target.Declared`) and the
fixture relay. The launch cases apply where the manifest names a binary of
the harness's platform with the mode `container`. `relay-shape-linux-vm` and
its cases do not change. Then its development tags, which are Jeff's, and the
relay's two release suites' pins name them; its other suites' pins may stay.

**buildwarden-relay** in one PR, in commits that each pass the gate: the
unikernel; host mode; the merge into `crates/relay`, as renames so that history
follows; the lint table and the scans; the pins. Beyond the code named above:

- targets `relay-host.toml` and `relay-unikernel-*.toml`; parity's `go-host`
  and `rust-host` pair; bench's host-mode and unikernel rows;
- the release manifest's `modes` become `["container", "vm"]`;
- `release check`, its text in `CONTRIBUTING.md` and the release workflow's
  `verify` job: the binary's start needs neither root nor user namespaces,
  and the job still runs the check as root, which the image's boots need;
- `AGENTS.md`, `README.md`, `SECURITY.md`, `CONTRIBUTING.md`,
  `docs/running.md`, `docs/invariants.md`, `conformance/`, `bench/` and
  `parity/`'s READMEs say what is left.

A trial of the merge is `evidence/relay-simplify/trial-one-crate.diff` on the
`queue` branch: it is evidence, not the change (it leaves `args.rs` and the
tooling alone). It showed four unused items, which go: `Hasher::is_empty`,
`hash_block`, `Completion::done` and `tls::KEY_ALGORITHM`.

The program document's M3 row, Decisions 11 and 12, a3 and the wave 3 gate name
host mode and the unikernel. That text is `buildwarden-ai-workflow`'s and
Jeff's: a one-file change of its own after this item merges, the idea
`program-doc-relay-simplify`.

## What a user sees

Vm and container mode, the image and the VM image: nothing changes.

- Usage loses its `--mode=host` line.
- `relay: --mode is missing: give --mode=container or --mode=vm`
- `relay: --mode=host is not a mode this binary runs: give container or vm`
- `relay: unknown argument "--fd=3"`
- The four refusals that name `--fd` or host mode, the `fd <n>` start line, the
  `build environment MAC` line, the frame socket's exit 1 and `400 claim
  refused: build_link: host mode needs one` are gone.
- A release's manifest lists `container` and `vm` for each binary. The
  published v0.1.0-dev.2 keeps `host`.
- Contributors: `cargo xtask unikernel build` is gone; `check-pins --online`
  checks the appliance kernel's source alone; `relay-core` and `relay-native`
  are `relay`.
- The relay-release-forms suite: its case `host-start` is `start`; its launch
  cases are reported not applicable when the manifest names no binary of the
  harness's platform with the mode `container`; its failures say "in
  container mode" where they said "in host mode".

buildwarden's `live_claim_test.go` starts the published v0.1.0-dev.2 in host
mode. It keeps passing until its pin moves to a release without the mode; the
item that moves the pin changes the test.

## Defaults and fallbacks

None added. Gone: `unikernel build`'s default architecture.

## Security

Boundaries removed: the unikernel's, and the relay's own TCP/IP stack, which
parsed the build's raw frames. The refusal of private and local addresses
(GUEST-46) is vm mode's too and stays, with its tests. The checks get stricter:
no `unsafe` anywhere, one `forbid` table, no exception for an old crate. The one
rule restated is the socket rule (Decision 4). Dropped with nothing left to
hold: `incompatible_msrv` and the relay's feature-gate scan.

One posture moves (Decision 11): the release check's serving start of a
release's binary leaves the sandbox and runs, as its refusal starts already
do, as a process of the checker's host with the check's privileges, which
are root in the `verify` job and wherever the image's boots are run. It
listens on loopback only and is never claimed. What holds it: in the
workflow the binary is the one its own `build` job made, and an operator
runs `release check` only on a release they would run; `CONTRIBUTING.md`
says that the check runs the release's binary on this host. The image's
boot stays in the sandbox.

## Tests

- `cargo xtask gate` passes with only the pinned stable toolchain installed, and
  `lint-fixtures` still fails each remaining fixture with its own lint.
- New fixture cases: an `unsafe` block in a relay file; a socket opened outside
  the networking directory; an `allow` of each of the eight in the relay, E0453.
- The relay's tests that remain all pass: 167 in the trial. The tests that go
  are the frame path's, the unikernel's and host mode's, and the PR lists them.
- `args.rs`: `--mode=host` and `--fd` are refused with the lines above.
- The vm, container and OCI targets and both architectures' VM images pass the
  pinned suites in CI, with one `qualify` run linked in the PR; `parity`'s vm
  pair passes.
- `release check` passes on a dry-run release, both suites, on each
  architecture's runner: the relay-shape-linux-vm cases boot the image as
  before. On the fixture releases a binary that serves without `--build-if`
  fails it.
- The harness's `release_test.go`: the container-mode start serves on
  loopback, sandboxed and not; a VM still boots only when sandboxed.
- `git grep -iE 'hermit|unikernel|host[- ]mode|smoltcp|relay-core|relay-native'`
  outside `spike/` finds nothing.
