# M1: the relay repository's foundation

## What and why

The relay's program trunk is an empty package with no enforced invariants and no loop
profile, so nothing gates relay items. M1 lays the foundation M2's real code needs: a
workspace (a core crate and entry-point crates), the relay's invariants enforced in the
build, hardened CI, a loop profile and real public docs. Image tooling waits for the
first real image. Scoped with Jeff on 2026-12-02. Prior art: the old loop's design,
`docs/design/m1-foundation.md` on `feat/m1-foundation` of buildwarden/buildwarden-relay
(last touched 2026-11-15, written against the old Loop Contract, never merged).

## Decided by Jeff

- 2026-12-02: going public is done already: Jeff made buildwarden/buildwarden-relay
  public so it can run GitHub Actions for free (confirmed: visibility public). M1 does
  not include it.
- 2026-12-02: approach A, foundation only. A workspace with a core crate holding the
  relay's logic and separate entry-point crates: one for the native CLI binary, one per
  unikernel variant. Reproducible image tooling moves to the milestone that first builds
  a real image (M2's appliance and OCI image), following seam 8; the umbrella's M1 row
  is amended to say so.
- 2026-12-02: toolchains: stable for the native entry point, hermit-rs's pinned nightly
  for the unikernel. The reason for the nightly pin was never to use features too new
  for Hermit to compile, so the core crate must stay compatible with both, and the
  build proves it on both.
- 2026-12-02: M1 removes `.entire/` and `flow18.yml` from the relay. Jeff removed the
  `sessions-private` required check from every program-trunk ruleset the same day.
- 2026-12-02: the brief, as written in the item file; kind scoped; title brought in line
  with it (no image tooling, going public done).
- 2026-12-03: the profile is named ahead of M1, not by it: the fix `relay-loop-profile`
  lands `loop-profile.yaml` with today's gate on the relay's program trunk, Jeff then
  names it in `config.yaml`, and M1 is `after` it, so M1 is gated. M1 rewrites that file
  for its workspace; wf reads the trunk's copy, so `config.yaml` is not touched again.
  (`config.yaml` cannot name a profile its trunk does not have yet, and is Jeff's edit
  alone, so it cannot be a step of this item.)
- 2026-12-03, q1 (asked by the tick's design): 1a, the umbrella's M1 row is in
  `docs/program/componentization.md` of buildwarden-ai-workflow, so that repository on
  `main` replaces buildwarden/buildwarden in the work; 2a, the relay's profile says
  `trunk: program/componentization` and `config.yaml` lists that trunk first for the relay
  when the profile is named (`relay-loop-profile` corrected to match); 3c, no
  CODE_OF_CONDUCT file, as in buildwarden, mirroring whatever the main repository decides
  later. Also agreed: the Hermit nightly is the carried fork's `nightly-2026-02-01`
  (tag `hermit-0.13.2-bw.1`), `rust-version` 1.94.
- 2026-12-03: M1's umbrella edit also carries the program changes of 2026-12-03 (the
  principle that a component-model change may ride the refactor when its design shows it
  does not meaningfully alter a security boundary; S2 folded into M5; `jks.go` removed
  at the Go relay's retirement; the Gains line on recording the truststore removed). The
  brief's approach says so; see `m5-truststore-endpoints.md` for the decisions themselves.
- 2026-12-09, q2 (f3): add the Hermit clippy step. On the Hermit channel, for each Hermit
  target, the gate builds relay-core and then runs clippy with `-D warnings` on relay-core and
  relay-hermit, in place of relay-hermit's check; clippy becomes a required component of
  that channel, and decision 12 is amended to list the step.
- 2026-12-09, q3 (f16): no build scripts in relay crates; check-pins fails on a `build.rs`
  beside a crate's Cargo.toml or a `package.build` key under `crates/`, with a pins fixture.
  In general a `build.rs` is a security-sensitive option: propose one only when it is
  clearly the correct best-practice way to accomplish the feature, with prior art and
  reasoning attached.
- 2026-12-09, q4 (after three failed reviews): fix f23 (check-pins fails when a crate under
  `crates/` depends on `xtask` or `lint-fixtures`), and hold the nine clippy bans at
  `forbid` in relay-core only; in the entry crates (relay-native, relay-hermit) they go back
  to `deny`, with the source scan checking their `allow` forms, so M2 can use clap's derive
  and the tokio macros there. Decision 7 is amended to say so.
- 2026-12-09, q5 (after four failed reviews): fix f27 (each of the nine held at least `deny`
  in the workspace table) and f28 (relay-core found by package name), then review again.
- 2026-12-10, q6 (after five failed reviews): fix f29 (lint-sources finds relay-core by
  package name; every place that identifies relay-core) and f30 (`unsafe_code` held at
  `forbid`). The next review fails only on f29 or f30 not closed, or on a regression this
  change introduces; a new route around the gate is a note. The open notes go to the idea
  `relay-gate-hardening`, to scope after M2 starts.

## Decided without Jeff

- Hermit's pinned nightly is `nightly-2026-02-01`, the one `hermit-rs`'s carried tag
  `hermit-0.13.2-bw.1` pins, so `rust-version` is 1.94: the trunk's `nightly-2026-11-04`
  came from the fork's `main`, which mirrors upstream and carries nothing of ours.
- relay-hermit gets no `hermit` dependency in M1: linking the kernel fork is image work,
  left to the first image by the brief; M1 checks it for both Hermit targets.
- The crates are empty stubs with no output, so "What a user sees" is none; xtask and the
  profile are contributor tooling, not a user surface.
- One gate, `cargo xtask gate`, is both the profile's fast gate and CI's; a missing tool
  fails it with the install command rather than skipping a step.
- The profile sits at the relay's root as `loop-profile.yaml`; its security trigger covers,
  beside `crates/`, everything that enforces the invariants (xtask, manifests, lock file,
  pins, clippy and deny configuration, workflows, SECURITY.md), so relaxing one reaches Jeff.
- The conformance hook pins the five suites buildwarden runs against its relay, at
  `v0.1.0`, in Go pin modules shaped like buildwarden's `tools/conformance/`.
- LICENSE and NOTICE stay as they are: the brief does not name them, and buildwarden's
  NOTICE is the same.
- The umbrella's follow-on edits: where the 2026-12-03 changes make another sentence
  untrue (the Costs line on recording the truststore, the TEST-08 paragraph, S2 named as
  the item in the rule-change, Bootstrap and Security tables), it is amended too, as
  earlier amendments did; the Archive summary, a record, is not.
- The relay's profile keeps `loop-profile.yaml` and the whole of `.github/` under
  `security`, as `relay-loop-profile` had them, so relaxing the profile reaches Jeff.
- Build: the profile's `security` list also has `.cargo/` (decision 13 did not list it):
  `.cargo/config.toml` holds the alias that says what `cargo xtask gate` runs.
- Build: relay-native and relay-hermit do not depend on relay-core yet: cargo's
  `unused_dependencies` lint warns on a dependency nothing uses; M2 adds it with code.
- Build: the host toolchain is 1.100.1 and cargo-deny 0.22.3, the newest releases;
  the fixtures for "newer than 1.94" are `u32::bit_width` (1.97) and `if let` guards.
- Build: the lint fixtures are a root member, `lint-fixtures/`, outside `crates/` so
  the source scan does not read them; beyond the design's cases they cover each other
  denied lint and the scan's `use` aliases, globs, cfg branches and macro input.
- Build: deny.toml sets `unused-allowed-license = "allow"`: the licence list is the
  policy, and a licence no crate uses yet is not a warning.
- Build: GitHub runs a schedule only from the default branch, `main`, so the weekly
  `check-pins --online` starts when the program lands; until then it runs on demand.
- Build: `cargo xtask conformance` fails when target files exist but none declares this
  host's OS, as buildwarden's hook does; with no target file it passes, as designed.
- Build, f7: S3's Amendments entry amended a bullet of the Archive summary, so this
  item's entry says "This entry does not amend the Archive summary" in place of decision
  19's "The Archive summary is a record and is not amended", which the two entries
  together would contradict.
- Build, use case 2: `loop-profile.yaml` parses with wf's `profile.Parse` and passes
  `CheckTrunk` for `program/componentization`, and `cargo xtask gate` exits 0 at the
  branch head.
- Build, q2: two lint fixtures, `hermit-unwrap` and `hermit-path-exists`, put their
  code under `cfg(target_os = "hermit")` and must fail clippy on the Hermit channel for
  both targets, so a nightly clippy that stopped reading clippy.toml would fail the gate.
- Build, q2: docs/invariants.md now says what is left: what clippy alone bans (`Path`'s
  filesystem methods, `std::env`'s, the panicking calls) is not checked in a cfg branch
  for a system the gate does not compile (`cfg(windows)`, `cfg(target_os = "macos")`).
- Build, f15: the source scan also reads `r#allow` and macro input; with q4 it is
  what holds the entry crates' `allow` and `expect` of the nine, and everywhere of
  clippy's groups and `warnings`.
- Build, f15: the scan also fails on a `cfg`/`cfg_attr` naming `clippy` (not in decision
  8b): such code is compiled into every build but never seen by clippy.
- Build, f16: `.cargo/config.toml` may hold the `xtask` alias alone (an allowlist, where
  the earlier check named two kinds of key); any other key can change what rustc or clippy enforces.
- Build, f17: Cargo.lock's path packages are matched to members by name and version,
  which cargo makes unique among path packages.
- Build, q3: the build-script check reads the members under `crates/`: a directory there
  that is no member is never built, and a path dependency on one already fails check-pins.
  The general rule is a section of its own in docs/invariants.md, "No build scripts".
- Build, q4: the scan still reads `crates/*/src/` alone (decision 8b), so what `deny`
  in the entry crates leaves open is named under "Not checked" in docs/invariants.md:
  there, an `allow` the scan does not read (one a proc macro builds, or one in a file
  reached by `#[path]`, `include!` or a manifest target path) lowers the nine too.
- Build, f25: check-pins fails on a legacy `rust-toolchain` file, which rustup reads
  in place of `rust-toolchain.toml`, and the profile's `security` list has it.
- Build, f27: lint-fixtures inherits the workspace's lints again, so its clippy cases
  test the table the entry crates use; the `allow-forbidden` case moved to
  `lint-fixtures/forbid`, a workspace of its own that xtask compiles under the table
  check-pins holds relay-core to.
- Build, f28: check-pins also fails when no member is named `relay-core`, so keying
  relay-core's forbid table on the package name cannot be dropped by a rename.
- Build, f29: lint-sources marks relay-core's files by the package name in each crate's
  `Cargo.toml`, as check-pins finds it; a directory under `crates/` with no `Cargo.toml`
  is no package, and one whose `Cargo.toml` does not parse fails the scan.
- Build, f30: check-pins fails when `[workspace.lints.rust]` sets `unsafe_code` to
  anything but `forbid`, and holds relay-core's table to `forbid` whatever the workspace
  says, as it does the nine.

## Merge order

1. buildwarden/buildwarden-relay, `feat/m1-relay-foundation` into `program/componentization`.
2. buildwarden/buildwarden-ai-workflow, `feat/m1-relay-foundation` into `main` (the umbrella).
