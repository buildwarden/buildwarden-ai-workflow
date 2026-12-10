# M1: the relay repository's foundation, design

## Decisions

1. **The brief's approach, unchanged.** A workspace replaces the root package:
   relay-core (a library holding the relay's logic), relay-native (the relay
   binary, on stable), relay-hermit (the unikernel entry, on Hermit's pinned
   nightly) and xtask. Lints and the no-filesystem/no-process ban are enforced
   by clippy configuration, a source scan and cargo-deny; pins.toml holds the
   toolchains and fork commits, with a check. relay-core stays
   Hermit-compatible: rust-version at the nightly's version with
   incompatible_msrv, no feature gates in the core, and CI builds the core on
   stable and for both Hermit targets on the nightly. CI is hardened, with
   ci-ok the one required check. A loop profile (fast gate, triggers),
   AGENTS.md, and a conformance hook inactive until M2 has a target. README,
   CONTRIBUTING, SECURITY and CODE_OF_CONDUCT made real; .entire/ and
   flow18.yml removed; the umbrella's M1 row amended to match. The same
   umbrella edit (docs/program/componentization.md in buildwarden-ai-workflow)
   also carries the program changes decided on 2026-12-03: the principle that
   a change to the component model may ride the refactor without a parity
   step in the Go code, provided its design shows plainly that it does not
   meaningfully alter a security boundary; S2 folded into M5 (the truststore
   specified first, then served by the Rust relay from relay-core,
   unrecorded, with keytool integration tests; the Go relay never serves it),
   with the S2 and M5 rows, the wave table and Decision 9 to match; the
   executor's jks.go removed with the Go relay's retirement at the end of M6;
   and the Gains line that said the truststore bytes are recorded removed.
2. **Hermit's pinned nightly is the one the carried fork pins.** The unikernel
   builds against `buildwarden/hermit-rs` at tag `hermit-0.13.2-bw.1` (commit
   `d73a481110ed6b3e8d233654fabf4cb77266eade`, branch `bw/hermit-0.13.2`),
   whose `rust-toolchain.toml` pins `nightly-2026-02-01` (rustc
   1.95.0-nightly). The trunk's `nightly-2026-11-04` is the fork's `main`,
   which mirrors upstream and carries none of BuildWarden's commits. Why: the
   relay links against the carried fork, so its compiler is the one that
   bounds relay-core.
3. **`rust-version = "1.94"`**, in `[workspace.package]`, inherited by every
   member: everything stable in 1.94 is stable in that nightly. It moves only
   when pins.toml's Hermit channel moves. Why: it is what `incompatible_msrv`
   checks against.
4. **The host toolchain is one exact stable release** (the newest when built),
   named in `rust-toolchain.toml` at the root and in pins.toml. Every command
   run at the root uses it; only xtask runs the Hermit nightly, by the channel
   pins.toml names, never a channel written anywhere else.
5. **Layout.** `crates/relay-core`, `crates/relay-native` (binary `relay`),
   `crates/relay-hermit`, `xtask/`, and a lint-fixtures member (below).
   Resolver 3, edition 2024, one `Cargo.lock`, `publish = false` in every
   member, and `[lints] workspace = true` in every member but relay-core and
   the lint fixtures, which write the workspace's table out with decision
   7's nine at forbid. `spike/` stays where it is,
   excluded from the workspace, unchanged. Why: one lock file so every form
   ships the same dependency versions; `spike/` is cited by path from the
   umbrella and the forks' `CARRIED.md`.
6. **The crates hold no behaviour.** relay-core is an empty library with its
   crate attributes; relay-native's and relay-hermit's `main` return at once,
   printing nothing. relay-hermit has no `hermit` dependency in M1: linking the
   kernel fork is image work, which the brief leaves to the first image. Why:
   "any relay behaviour" is out of scope.
7. **Workspace lints**, in the root `Cargo.toml`: `unsafe_code = "forbid"`
   (and `#![forbid(unsafe_code)]` at each relay crate's root); clippy `all`
   and `pedantic` warn; `incompatible_msrv`, `disallowed_types`,
   `disallowed_methods`, `unwrap_used`, `expect_used`, `panic`, `todo`,
   `unimplemented` and `dbg_macro` deny, tests allowed the panicking ones
   through `clippy.toml`. In relay-core those nine are `forbid` (Jeff, q4):
   an `allow` or `expect` of one there, however it is written or generated,
   is error E0453. Cargo cannot raise a workspace lint for one member, so
   relay-core's `[lints]` is the workspace's written out with the nine at
   `forbid`, and `check-pins` holds it to that. The entry crates
   (relay-native, relay-hermit) keep them at `deny`, so that a dependency's
   macro may allow one in its own expansion (clap's derive, tokio's
   attribute macros); there the source scan fails on an `allow` or `expect`
   of a clippy lint, `unsafe_code` or `warnings` written in the source, in
   an attribute, inside `cfg_attr` or in a macro's input. Clippy runs with
   `-D warnings`. A pedantic lint that proves noise is turned off by name in
   a PR that says why. Why: GLOBAL-03 and the brief's "no unsafe"; `forbid`
   where the relay's logic lives, `deny` where the entry points need common
   derives.
8. **No filesystem, no spawned process, three ways.** (a) `clippy.toml` lists
   `std::fs`'s types and free functions, the filesystem methods of
   `std::path::Path`, `std::env::{temp_dir,set_current_dir}`, and
   `std::process::{Command,Child,Stdio}`, each with a reason citing RELAY-07
   or the no-process rule; xtask has its own `clippy.toml` without them. (b)
   `cargo xtask lint-sources` scans every `.rs` under `crates/*/src/`
   syntactically, so every `cfg` branch, and fails on a path or `use` of
   `std::fs`, `std::process::{Command,Child,Stdio}`, `std::os::*::{fs,process}`,
   `tokio::{fs,process}`, `async_std::fs`, `async_process`,
   `smol::{fs,process}`, on the keyword `unsafe`, and on `#![feature` in
   relay-core, the crate whose `Cargo.toml` names that package, whatever its
   directory is called. `std::process::{exit,abort,id}` are allowed. (c) `deny.toml`
   bans `tokio`'s `fs`, `process` and `full` features. There is no
   suppression mechanism: an exception is a design change. No relay crate
   has a build script, which could point clippy at another configuration
   for its crate (`cargo::rustc-env=CLIPPY_CONF_DIR=...`): `check-pins`
   fails on a `build.rs` beside a crate's `Cargo.toml` or a `package.build`
   key under `crates/` (Jeff, q3). A build script is security-sensitive: one
   is proposed only where it is clearly the correct, best-practice way to
   build a feature, with prior art and reasoning attached, and adding one is
   a design change. `docs/invariants.md` states the rule.
9. **Dependencies are locked and admitted.** `Cargo.lock` committed; every
   cargo command passes `--locked`. `deny.toml` checks advisories (yanked
   denied), licences (Apache-2.0, MIT, BSD-2-Clause, BSD-3-Clause, ISC, 0BSD,
   Zlib, Unicode-3.0), bans (`multiple-versions` and `wildcards` denied, path
   wildcards of unpublished crates allowed; `openssl`, `openssl-sys`,
   `native-tls`, `cmake`, `bindgen`, `pkg-config` and `cc` denied) and
   sources (crates.io only; no git source is allowed in M1). Its graph covers
   the two musl Linux targets, both Hermit targets, `aarch64-apple-darwin` and
   `x86_64-pc-windows-msvc`. Why: the kickoff's pure-Rust rule as a check;
   the first image's design adds the fork's git source and `cc` under
   `hermit`.
10. **pins.toml** holds: the host channel; the Hermit channel; the three forks
    (`hermit-rs`, `hermit-kernel`, `hermit-loader`) by repository, tag and
    full commit (today `hermit-0.13.2-bw.1` `d73a4811…`, `v0.13.2-bw.1`
    `497bce24…`, `v0.5.7-bw.1` `47c70ab7…`); and the cargo-deny version.
    `cargo xtask check-pins` fails, naming the file and the fix, when
    `rust-toolchain.toml` differs from the host channel, when a workflow names
    a toolchain or tool version pins.toml does not, when a member lacks
    `[lints] workspace = true` (relay-core and the lint fixtures: the table
    decision 7 gives) or `publish.workspace = true`, or when a crate under
    `crates/` depends on `xtask` or the lint fixtures, read from Cargo.lock's
    dependency lists by name and version (Jeff, q4). With `--online`
    it also checks each tag still points at its commit and that the hermit-rs
    commit's `rust-toolchain.toml` names the Hermit channel.
11. **The lints are tested.** A workspace member (the builder names it) that
    has relay-core's lint table and `clippy.toml` holds one case per
    forbidden thing behind one cargo feature each, and compiles to nothing
    with none, so workspace-wide commands pass over it. Each case must fail
    with its own lint named. Why: a lint that stops firing after a toolchain
    bump becomes a failure, not a silence.
12. **One gate, `cargo xtask gate`**, runs in order: `check-pins`,
    `cargo fmt --all --check`, clippy on the workspace, `lint-sources`, the
    lint fixtures, `cargo deny check`, `cargo test --workspace`, and on the
    Hermit channel: for each of `x86_64-unknown-hermit` and
    `aarch64-unknown-hermit`, relay-core built (`-Zbuild-std`) and then
    `cargo clippy --locked -p relay-core -p relay-hermit
    -Zbuild-std=std,panic_abort -- -D warnings` for that target, in place of
    relay-hermit's check (Jeff, q2); and relay-core's tests on the host. It
    stops at the first failure and says which step failed. A missing tool
    (the Hermit channel or its `rust-src` or clippy, cargo-deny at its pinned
    version) is a failure that names the install command (for clippy,
    `rustup component add clippy --toolchain nightly-2026-02-01`), never a
    skip. Why: the profile's fast gate and CI run the same checks; clippy on
    the Hermit channel holds code compiled only for Hermit, where M2 puts
    unikernel code, to the bans the host's clippy cannot see (q2).
13. **The profile is `loop-profile.yaml` at the relay's root**:
    ```yaml
    version: 1
    trunk: program/componentization
    fast_gate:
      - [cargo, xtask, gate]
    toolchain_check: [cargo, --version]
    triggers:
      seam: [conformance/]
      security: [crates/, xtask/, Cargo.toml, Cargo.lock, rust-toolchain.toml,
                 pins.toml, clippy.toml, deny.toml, .github/, SECURITY.md,
                 loop-profile.yaml]
    ```
    It replaces the file `relay-loop-profile` put there; the trunk stays
    `program/componentization` until the program lands (Jeff, q1).
    No platform gate (it is Go's), no native hosts, no surface paths. Why:
    the brief's crates → security and conformance → seam; the rest of the
    security list is what enforces the invariants, so relaxing it is a
    posture change.
14. **M1 does not touch config.yaml.** Naming the profile is Jeff's edit
    after `relay-loop-profile`, with `program/componentization` listed first
    for the relay; `wf` then reads the trunk's copy, which M1's merge
    replaces. Why: Jeff's decision of 2026-12-03 and q1's 2a.
15. **The conformance hook mirrors buildwarden's.** `conformance/<directory>/go.mod`
    per pinned suite, requiring that specification's module and naming its
    `bw-conformance-<directory>` command in a `tool` directive, written from
    nothing at a release; `conformance/targets/` for target files in S1's
    format (none in M1). M1 pins the five suites buildwarden runs against its
    relay: `relay-claim`, `relay-guest-api`, `collector-outputs`,
    `collector-inputs` and `bootstrap-config`, each at `v0.1.0`. `cargo xtask
    conformance` builds each pinned command with `GOWORK=off`, then runs every
    suite against each target file; with none it says so and exits 0. It
    fails on a pin that names a commit or carries a `replace` line. Go is
    needed only for this hook, which is not in the gate.
16. **CI** (`ci.yml`, workflow `ci`), on pull requests and pushes to `main`
    and `program/**`, weekly and on demand: jobs `gate` (Linux: `cargo xtask
    gate`), `test` (`cargo test --workspace --locked` on ubuntu x86_64,
    ubuntu arm64, macOS and Windows), `conformance` (the hook), the weekly
    `check-pins --online`, and `ci-ok`, which needs all of them and passes
    when each succeeded or was skipped. Hardening: workflow-level
    `permissions: contents: read` and no job adds any; every action pinned by
    full commit SHA, its version in a comment; no `pull_request_target`; no
    secret used; `persist-credentials: false` on every checkout; caches
    written only by pushes to a trunk, restored by pull requests; a timeout
    on every job; concurrency cancelling superseded PR runs. `flow18.yml` and
    `.entire/` are removed; no ruleset changes (ci-ok is already the one
    required check).
17. **Public documents.** README: what the relay is, that it holds no relay
    behaviour yet, how to build and run the gate, links to BuildWarden and
    the umbrella. CONTRIBUTING: setup (rustup, the pins, Go for the hook),
    `cargo xtask gate`, the invariants, the PR flow on `program/componentization`,
    licensing under Apache-2.0. SECURITY.md: buildwarden's reporting route and
    timeline, scoped to the relay. CODE_OF_CONDUCT.md is removed, as
    buildwarden has none; the relay follows whatever buildwarden decides
    later (Jeff, q1). AGENTS.md: a
    map in the form of the other repositories' — where the standards are
    (buildwarden's `docs/development/`, GLOBAL- and RELAY- rules, until M6
    moves them), `docs/invariants.md`, the profile, the loop's LOOP.md — and
    CLAUDE.md importing it. `docs/invariants.md`: each relay invariant and the
    check that enforces it. LICENSE and NOTICE unchanged.
18. **The umbrella's M1 row** (`docs/program/componentization.md` in
    `buildwarden/buildwarden-ai-workflow`, Track R) becomes: "Workspace
    (relay-core, relay-native, relay-hermit, xtask), the relay's invariants
    enforced, hardened CI, a loop profile and a conformance hook.
    Reproducible image tooling moves to the milestone that first builds a
    real image, following seam 8. The repository went public on
    2026-12-02."
19. **The umbrella carries the program changes of 2026-12-03**, in place, in
    the style of its earlier amendments:
    - a Decision 20, introduced as Jeff's of 2026-12-03: a change to the
      component model may ride the refactor without a parity step in the Go
      code, provided its design shows plainly that it does not meaningfully
      alter a security boundary;
    - Decision 9: the relay serves JKS and PKCS12 from relay-core, unrecorded
      like `/ca.pem`; the Go relay never serves them; the executor writes
      `certs.jks` until the Go relay is retired at the end of M6; marked
      *Amended 2026-12-03 (`m1-relay-foundation`)* with Jeff's reason;
    - the S2 row says it is folded into M5; the M5 row: the truststore
      endpoints (JKS and PKCS12) specified first in buildwarden-specs, then
      served by relay-core, unrecorded, with keytool integration tests; the
      M6 row adds that `cmd/warden-io/jks.go` goes with the Go relay;
    - the wave table: S2 leaves wave 2;
    - the Gains bullet saying the truststore bytes are recorded goes, and so
      do what follows from it: the Costs bullet "The record gains the
      truststore bytes", and in the Security note's TEST-08 paragraph the
      ledger recording them (it checks they are not recorded);
    - S2 named as the item elsewhere (the GLOBAL-08 and BOOT-05 rows of the
      rule-change table, the BOOT-05 row of the Bootstrap comparison, the
      Security note's truststore bullet) becomes M5;
    - an **Amendments** entry, "2026-12-03, by `m1-relay-foundation`",
      listing what was amended in place, the prior wording being in git
      history. The Archive summary is a record and is not amended.
    Why: the brief; the decisions are in `m5-truststore-endpoints.md`.

## How it works

**buildwarden-relay**, branch `feat/m1-relay-foundation` to
`program/componentization`: the workspace and its crates, the lint and deny
configuration, pins.toml, xtask (`gate`, `check-pins`, `lint-sources`,
`conformance`), the lint fixtures, the conformance pins, `ci.yml`, the profile,
the documents; `.entire/`, `flow18.yml`, the root `src/` and package removed.

A contributor or the loop runs `cargo xtask gate` at the root; CI runs the same
gate plus the other platforms' tests and the hook; `ci-ok` sums it.

**buildwarden-ai-workflow**, branch `feat/m1-relay-foundation` to `main`:
`docs/program/componentization.md` only, by decisions 18 and 19.

**Merge order**: the relay PR first, then the umbrella's, so the umbrella
never describes an M1 that has not landed.

## What a user sees

None. The relay binaries are stubs with no flags and no output; xtask and the
profile are contributor tooling.

## Defaults and fallbacks

- `cargo xtask conformance` with no target file: prints that there is no
  target in `conformance/targets/` and exits 0. This is the hook's inactive
  state until M2 adds a target.
- The gate's missing tool: no fallback; it fails naming the install command.
- The root `rust-toolchain.toml` selects the host stable for every cargo
  command at the root; the Hermit channel is used only through xtask.
- The profile lists no surface paths and no platform gate: `wf` reports that
  only an agent's word raises `surface` for the relay.

## Security

The item puts the relay's invariants into the build: no `unsafe`, no
filesystem or process API in relay code, dependencies only from crates.io,
locked, licence- and ban-checked. Nothing is relaxed; with no relay code there
is nothing to exempt. CI runs untrusted PR code with a read-only token, no
secret, no persisted credential and actions pinned by commit; a PR cannot
write a cache a trunk run restores. Removing `flow18.yml` follows Jeff's
decision, with its required check already removed from the rulesets. The
profile makes the crates and everything that enforces the invariants raise
`security`, so a later relaxation reaches Jeff.

The umbrella edit changes no code. It records Jeff's truststore decisions:
the keystores are public data derived only from the CA certificate the relay
already serves unrecorded, so serving them unrecorded from relay-core alters
no boundary; the Go relay's and executor's posture is unchanged until M6.

## Tests

- **Use case 1, the gate catches each invariant**: one lint-fixture case per
  forbidden thing, each run in CI and required to fail with its own lint:
  `unsafe`; a `std::fs` read; `std::process::Command`; a `tokio::fs` path
  (source scan); `unwrap`; `#![feature]` in relay-core, and, scanned as a
  tree, in relay-core moved to `crates/core` (source scan); a std API stabilized
  after 1.94 (`incompatible_msrv`); syntax stabilized after 1.94 (the Hermit
  channel build); a banned crate, a git source and a disallowed licence
  (`cargo deny` on a fixture manifest with the real `deny.toml`); a
  `rust-toolchain.toml` that disagrees with pins.toml, a build script
  in a relay crate, by `build.rs` and by `package.build`, relay-core
  (found by its package name) without the nine at forbid, no member named
  relay-core, the workspace's `[workspace.lints.clippy]` with one of the
  nine missing or below deny, `unsafe_code` below forbid in
  `[workspace.lints.rust]` and in relay-core's table, and a relay crate that
  depends on `xtask` or the lint fixtures (`check-pins`). The clippy cases compile under the
  workspace's lints, the table the entry crates inherit; an `allow` of each
  of the nine must be E0453 under the table `check-pins` holds relay-core
  to. The clean workspace passes `cargo xtask gate`.
- **Use case 2, the loop runs it**: the profile parses with `wf`'s profile
  reader and its trunk check, and its fast gate exits 0 at the branch head;
  the builder records both in the note. After Jeff's config.yaml edit, the
  next relay item's build mark is the live proof.
- **Use case 3, the hook**: `cargo xtask conformance` builds all five pinned
  commands and reports no target; a pin module given a pseudo-version or a
  `replace` line fails it.
- **Use case 4, the documents**: review reads them; no template text, AWS
  address or broken relative link remains.
- **The umbrella**: buildwarden-ai-workflow's fast gate (`make test`,
  `make lint`) passes; review checks each place of decision 19 against
  `m5-truststore-endpoints.md` and that no sentence still says the
  truststore is recorded or served by the Go relay, or names S2 as live.
- No host is named; there is no native case.
