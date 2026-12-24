# The Hermit unikernel leaves the relay: design

One repository, `buildwarden/buildwarden-relay`, one PR on
`program/componentization`. `relay-minimal-vm` has merged, so nothing waits.

## Decisions

1. **The brief's approach, unchanged.** relay-hermit, the unikernel build,
   its targets, bench rows, CI jobs, lints, pins and documentation go, and
   with them each exception that only the unikernel needed, its unsafe
   function among them. Code in relay-core that only the unikernel used goes
   too. Git keeps it all, and the project keeps the patches. Why: no driver
   would use it, and it costs three forks, two nightlies and CI on every
   change.
2. **What goes, by place.** Why: the use case is a relay with no fork, no
   nightly and no unikernel job, and each of these is one of them.
   - `crates/relay-hermit/`, its workspace member and `xtask/src/unikernel.rs`
     with the `unikernel build` command.
   - `pins.toml`: `toolchains.hermit`, `toolchains.hermit-loader` and the
     three `[forks.*]` tables. `check-pins --online`, which checked only
     those, goes with its flag, and so does CI's `pins-online` job and its
     place in `ci-ok`'s `needs`.
   - The gate's `hermit` step, its channel check and its aarch64
     `+aes,+sha2` flags; the Hermit lint fixtures (`hermit-unwrap`,
     `hermit-path-exists`, `syntax-after-msrv`, `pins/hermit-lints`,
     `sources/unsafe-beside-packet-socket`, `sources/core-moved`) and the
     Hermit cases in every other `pins/*/pins.toml` fixture.
   - `deny.toml`: the two Hermit targets from the graph.
   - CI: the nightly installs in `gate`, `images` and `qualification.yml`;
     the `unikernel` matrix key and the unikernel build and run steps there.
   - `conformance/targets/relay-unikernel-*.toml` (three files), xtask's
     unikernel image kind, and the unikernel rows of `bench/`.
3. **No MSRV of Hermit's.** `rust-version` goes from the workspace and
   every member, and `incompatible_msrv` from every lint table: the nine
   denied lints become eight, at `forbid` in relay-core as before. Why: the
   bound was Hermit's nightly; the host channel is pinned exactly, so no
   bound is left for the lint to hold. (Decided without Jeff.)
4. **relay-core's feature-gate scan goes; the init's stays.** Why: it held
   relay-core to Hermit's nightly; the pinned stable rejects `#![feature]`
   (E0554) on its own. The init's row is the init's, not the unikernel's.
   (Decided without Jeff.)
5. **The `clippy::msrv` scan row stays,** reworded: the attribute still
   moves the version clippy's lints assume, which can silence some of them,
   so it is still a suppression. Its fixture stays.
6. **One `unsafe` site is left:** relay-native's `adopt`. relay-native's
   lint table stays the workspace's with `unsafe_code` at `deny`; every other
   member is at `forbid`; the scan allows that one block alone. Why: it is
   host mode's (Jeff, m3-relay-host-mode q3), which stays.
7. **relay-core keeps the frame path** (host mode uses it) and loses what
   only relay-hermit used: a public item with no user outside relay-core
   but relay-hermit becomes private, or goes when nothing uses it; comments
   that name the unikernel or Hermit's nightly are rewritten for what is
   left. Why: the brief, and no API kept for a form that is gone.
8. **No `cfg(target_os = "hermit")`** is left in `crates/`, `appliance/` or
   `xtask/`. Why: no gate compiles that branch any more, so clippy would
   never see it.
9. **`spike/` stays as it is.** Why: it is the M0 record, cited by path
   from the program and the forks, outside the workspace, and no job builds
   it. (Decided without Jeff.)
10. **The weekly `schedule` of `ci.yml` stays.** Why: it runs every job,
    cargo-deny's advisories among them, and not only `pins-online`.
    (Decided without Jeff.)

## How it works

Nothing the relay does changes: relay-native in vm, container and host mode,
its image and the minimal Linux VM run as today, on the same targets but the
three unikernel ones. `cargo xtask gate` runs on the host toolchain alone:
check-pins, lint-sources, lint-fixtures, fmt, clippy, cargo-deny, the tests,
the musl debug builds and xtask's compile check for a Mac, with no Hermit
step. `conformance run -smoke` runs the smoke set against the host
architecture's appliance only. `bench build` builds the static relay, the Go
relay and the appliance; `target/bench/versions` names no fork.

The documents say what is left and nothing of the unikernel: `AGENTS.md`,
`README.md`, `SECURITY.md` (the unikernel's boundary and the forks'
reporting line go), `CONTRIBUTING.md` (the toolchains, the test tiers,
"The unikernel"), `docs/running.md` ("The unikernel", its target example
and its mentions), `docs/invariants.md` ("Nothing newer than Hermit can
compile" goes; "No `unsafe`" names one site; the clippy and deny graphs name
no Hermit target; the forks' paragraph and table rows go),
`conformance/README.md`, `conformance/targets/README.md`, `bench/README.md`
(the groups are still compared within themselves; nothing relates the two
now), `lint-fixtures/sources/README.md`, `clippy.toml`'s and the manifests'
comments.

## What a user sees

The relay binary, its image and the appliance: none.

Removed:

- the unikernel itself, and `docs/running.md`, "The unikernel": its command
  line and console;
- `cargo xtask unikernel build [-arch x86_64|aarch64]`;
- `cargo xtask check-pins --online` (`check-pins` stays);
- the conformance targets `relay-unikernel-x86_64`,
  `relay-unikernel-x86_64-frames` and `relay-unikernel-aarch64`;
- the bench rows `unikernel` in both groups.

Changed, in `cargo xtask conformance run`:

- `leaving out <name>: -smoke runs only the appliance`
  (was "... the appliance and the unikernel");
- `no appliance target in conformance/targets/ is for this host (<host>,
  <arch>), so no smoke case ran` (was "no appliance or unikernel target");
- `<path>: its qemu.kernel is not under target/appliance/<arch>/`
  (was "... or target/unikernel/<arch>/");

and xtask's usage text loses the unikernel's lines, `[--online]` and its
line, and the Hermit channel from `gate`'s; `conformance`'s says "that
needs no appliance" and "the host architecture's appliance".

## Defaults and fallbacks

None added or changed. Gone with the unikernel: its default architecture
(the host's) for `unikernel build`.

## Security

The item removes a boundary, the unikernel's own (one address space, the
forks' kernel under the relay), and its exceptions: relay-hermit's `unsafe`
site, the Hermit lint pass and the forks' pins. What is left holds as
before: relay-core and relay-native under the same invariants, with one
`unsafe` site, the scan, the bans and cargo-deny over a graph narrower by two
targets. The one check dropped beside the Hermit ones is `incompatible_msrv`
(Decision 3), which bounded nothing once the toolchain is one pinned stable.
Every file it changes is under the profile's security paths, so the change
reaches Jeff.

## Tests

- **The use case:** with only the host toolchain and cargo-deny installed
  (no nightly in `rustup toolchain list`), `cargo xtask gate` passes, and
  `cargo xtask lint-fixtures` still fails each remaining fixture with its
  own lint; CI's `ci-ok` passes with no `pins-online` job and no unikernel
  step.
- `git grep -i -E 'hermit|unikernel'` outside `spike/` and `Cargo.lock`
  finds nothing, and `cfg(target_os = "hermit")` nowhere (Decision 8).
- check-pins: the existing `pins/native-lints` and `pins/workspace-lints`
  fixtures still fail; a lint table with `incompatible_msrv` is no longer
  required; `allow-forbidden` covers the eight.
- lint-sources: a second `unsafe` beside relay-native's site, and one in any
  other relay file, are still reported (`sources/unsafe-beside-adoption`,
  `sources/unsafe_keyword.rs`); `sources/clippy_msrv.rs` still is.
- xtask's conformance unit tests: the selection with appliance targets
  alone, the changed lines above, and a qemu target whose kernel is under
  `target/unikernel/` refused with the new message.
- The appliance and host mode keep passing the pinned suites: CI's
  `conformance` and `images` jobs, and one `qualify` run of
  `qualification.yml` linked in the PR.
- No host is named: the Mac's aarch64 target that goes was the unikernel's;
  `relay-appliance-aarch64-frames` is unchanged.
