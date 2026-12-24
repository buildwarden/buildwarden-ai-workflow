# relay-linux-only: design

## Decisions

1. **The brief's approach, unchanged.** relay-native serves on Linux alone and
   elsewhere refuses to run. The Mac binary leaves the release workflow and the
   manifest's platforms, and the Mac-only code, launch refusals, host-mode
   target's darwin entry, tests and documents go. xtask and the harness still run
   on a Mac, to run the suites against an image, without building a relay there; a
   compile check of xtask for aarch64-apple-darwin on Linux, in the gate, guards
   that.
2. **On every system but Linux the relay does what it does on Windows today.** It
   reads its launch values first, with Linux's modes, refusals and usage (exit 2),
   and with good ones it says that it runs on Linux only (exit 1). One path for all
   other systems, and no special case for a Mac.
3. **The frame socket's `unsafe` site stays where it is**, in
   `crates/relay-native/src/unix/frames.rs`, with its exact tokens. The checks name
   that file, and nothing here needs them changed; so the module keeps its name.
4. **`conformance build` builds the relay only where a target of this system runs
   its binary** (launcher `exec` or `oci`). On Linux that is as today. On a Mac it
   builds the suites, builds no relay, and says so.
5. **The Mac keeps both of its image targets.** `relay-appliance-aarch64-frames`
   is the only place where the arm64 image runs all five suites on real hardware
   until minimal-vm-vz. `relay-unikernel-aarch64` goes with
   relay-unikernel-removal.
6. **`appliance build` and `unikernel build` still work on a Mac.** They build
   Linux and Hermit images, never a relay for the Mac, and the unikernel's Mac
   target has no other source. The image a Mac tests is still CI's, built on Linux.
7. **The gate's new step is
   `cargo check --locked -p xtask --all-targets --target aarch64-apple-darwin`**,
   and `rust-toolchain.toml` names the target, so `rustup toolchain install` brings
   it. `--all-targets` covers xtask's tests, which the Mac runs too. It passes from
   Linux at the trunk's head, in about 20 seconds from nothing.
8. **`deny.toml` keeps `aarch64-apple-darwin` in its graph.** xtask still builds
   for it, so dropping it would leave those crates unchecked. The comment and
   `docs/invariants.md` then say that the graph covers what the relay's forms and
   its tooling are built for.

## How it works

One PR, in buildwarden-relay.

- **relay-native**: the `macos` branches of `args.rs`, `main.rs`, `unix.rs` and
  `unix/net.rs` go, with the `linux` conditions inside `unix/` that they made
  necessary. The dependencies become one table, for Linux. The UDP dialer keeps its
  behaviour and its test; only their words about macOS go.
- **`release.yml`**: the `macos-15` entry goes, with the Mac's provisioning step,
  its unprivileged run and the conditions on `runner.os`. `assemble` lists two
  binaries and `publish` uploads two and the manifest. Nothing else changes in
  permissions, triggers or order.
- **`cargo xtask release`**: its platforms are linux/amd64 and linux/arm64.
- **`relay-host.toml`**: `os = ["linux"]`.
- **xtask's launch check** keeps Linux's and host mode's refusals and loses the
  Mac's.
- **What stays for a Mac in xtask**: the harness's name for the system (`darwin`),
  HVF, `shasum` and the `brew` hint.
- **Documents**: `README.md`, `AGENTS.md`, `SECURITY.md`, `CONTRIBUTING.md`,
  `docs/running.md`, `docs/invariants.md`, `conformance/targets/README.md` and the
  comments beside what changes. `CONTRIBUTING.md` says what a Mac is still for:
  testing the Linux-built image. The `lo0` and `pf` provisioning leaves this
  repository's text, since no target here needs it. `spike/` is a record and is not
  changed.

## What a user sees

The relay, on any system but Linux:

- with good launch values: `relay: runs on Linux only`, exit 1 (was
  `relay: runs on Linux and macOS only`, and on a Mac host mode ran);
- with bad ones: the refusals and the usage block of Linux, exit 2. The Mac's own
  usage block and its two `--mode` refusals (`give --mode=host`, `give host`) are
  gone.

A release:

- its files are `relay_linux_amd64`, `relay_linux_arm64` and `relay-release.json`,
  whose `binaries` has those two entries;
- `cargo xtask release manifest <dir>` refuses a directory that holds
  `relay_darwin_arm64`, with the message it has for any file that is not a
  release's.

Contributor commands:

- `cargo xtask gate` has the step `macos`, after `musl`. A missing target fails it
  and names `rustup target add aarch64-apple-darwin`.
- `cargo xtask conformance build`, where no target runs the binary:
  `conformance: no target for this system runs the relay's binary, so none is built`,
  exit 0.
- `cargo xtask conformance run` with no `-target` on a Mac now finds nothing to run
  and fails (exit 1), as it does today on a system with no target. The message gains
  its last clause: `no target in conformance/targets/ that needs no image declares
  os darwin, so no suite ran; a target of an image runs when named with -target`.
- `cargo xtask parity build` on a Mac is refused: `no relay target for the host's
  system macos on aarch64: the relay is staged on Linux (x86_64, aarch64)`.

## Defaults and fallbacks

None is added. Two that are relied on:

- `conformance build` leaves the relay out by the rule of decision 4, and prints it.
- `conformance run` with no flag still means every target that needs no image. On a
  Mac there is none, so it fails and does not pick an image's target instead.

## Security

- **No boundary moves.** What the relay serves, on which addresses, and its
  firewall in the image are untouched. Off Linux it opens no socket.
- **No invariant is relaxed.** The two `unsafe` sites, the bans, the lints and the
  dependency graph's targets stay as they are (decisions 3 and 8).
- **The release workflow loses code that ran as root** on a runner, and gains
  none. The published files are still the tested files, and `publish` is still the
  only job that can write.

## Tests

1. **No job waits for a Mac runner**: no workflow names a macOS runner. The PR is
   labelled `release` once, and the dry run passes: both Linux builds with their
   suites, `assemble`, and `verify` on both architectures.
2. **A release has the two Linux binaries**: the manifest's unit test covers them,
   and the refusal test gains `relay_darwin_arm64`.
3. **The relay off Linux**: the unit tests of the launch values run on every system,
   the usage and the modes included, on Windows in CI. The refusal to run is seen on
   the Mac, below.
4. **A Mac still tests the image**: unit tests cover decision 4's rule for Linux,
   for a Mac and for a system with no target, and the new clause of `conformance
   run`'s message. The gate's `macos` step runs in CI.
5. **On Linux nothing changed**: the gate, the conformance job, the images job and
   the parity run pass, with no test of Linux's behaviour removed. The one test
   removed is `macos_runs_host_mode_alone`, whose behaviour the brief removes.

**macos-qemu**, at the pushed head, unprivileged, with no Mac relay built first:

- take `appliance-aarch64` from CI's run at that head (`CONTRIBUTING.md`, "The
  appliance"), then `cargo xtask appliance check`;
- `cargo xtask conformance build` prints that it builds no relay, and
  `target/conformance/relay` is not there afterwards in a clean worktree;
- `target/debug/xtask conformance run -target relay-appliance-aarch64-frames`: all
  five suites, none failed, with the not-applicable cases of relay-minimal-vm's last
  round and no others;
- `target/debug/xtask conformance run` fails with the message above;
- `cargo test --locked -p xtask -p relay-native`;
- `cargo build --locked -p relay-native`, then the relay with good launch values,
  as `--mode=vm --claim-addr=127.0.0.1:8301 --build-if=eth0` and a token: exit 1 and
  `relay: runs on Linux only`; and with no arguments: exit 2 and Linux's usage.
