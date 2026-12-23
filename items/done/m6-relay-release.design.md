# M6: the relay's first release: design

## Decisions

1. **A tag makes a release.** Jeff pushes `vX.Y.Z-dev.N` or `vX.Y.Z-rc.N` on
   `program/componentization`; `.github/workflows/release.yml` builds, tests and
   publishes it as a GitHub pre-release, never marked latest. `vX.Y.Z` with no suffix
   must be on `main` and is published as a release. Any other tag, or one on neither
   branch, fails before anything is built. Why: buildwarden-specs' rule, so the two
   repositories release alike. The first tag is `v0.1.0-dev.2`; `v0.1.0-dev.1` exists
   from 2026-11-29, before the workflow, and tags are immutable.
2. **The version is the tag's.** The build gets it at compile time (`RELAY_VERSION`,
   read with `option_env!`), and the relay's start line gives it. A build without it
   says `dev`. `Cargo.toml` stays at `0.0.0`. Why: a release then needs no version pull
   request, and an unreleased build never claims a version.
3. **Three binaries, each a plain file**: `relay_linux_amd64`, `relay_linux_arm64`
   (static, musl; modes host, container, vm) and `relay_darwin_arm64` (host). Each is
   built once, on a runner of its own platform (`ubuntu-24.04`, `ubuntu-24.04-arm`,
   `macos-15`), with no cache restored.
4. **The bytes tested are the bytes published.** The build stages its binary where the
   conformance targets start it (`target/conformance/relay`), and that file is what is
   uploaded. No later job builds a relay.
5. **The manifest is derived, not written by hand.** `cargo xtask release manifest`
   reads the binaries' sizes and digests, and takes `specs` from the pins in
   `conformance/*/go.mod`. `relay` is `buildwarden-relay`; `version` is the tag without
   its `v`. `memory_mib` and `shapes` are left out: no least memory has been measured,
   and version 1 defines no shape.
6. **A release names released specifications.** On a tag, a pin at a commit (`INTERIM`)
   fails the run before the build, naming the pin. Off a tag the pinned version is
   written as it stands, which the manifest's schema allows, so that the dry run
   (Decision 9) works between specification tags.
7. **The relay-release-forms suite is pinned** in `conformance/relay-release-forms/`, as
   the other five are. It checks a release, not a running relay, so `conformance run`
   leaves it out and `cargo xtask release check` runs it on the assembled directory.
8. **Only the publish job can write.** Every other job has a read-only token. The publish
   job needs all of them, checks out no code and runs none from the repository: it takes
   the assembled files, makes a draft release, uploads them and then publishes it, so
   that nobody sees half a release. A tag that already has a published release is
   refused, never overwritten.
9. **A dry run on a pull request** labelled `release`: everything but the tag's checks
   and the publish job. This item's own pull request carries the label.

## How it works

    tag, or a PR labelled `release`
      check     the tag's form, its branch, and no interim pin (tag only)
      build x3  xtask conformance build, with RELAY_VERSION
                xtask conformance run: every suite, every target of this host
                upload the staged binary
      assemble  collect the three, write relay-release.json, upload the directory
      verify x2 (linux amd64, arm64)  xtask release check on that directory
      publish   draft, upload, publish (tag only)

On `macos-15` the job first adds the loopback addresses and the pf redirect that
buildwarden-specs' README gives for a Mac test machine. This has not been tried on a
hosted runner. If the suites cannot run there, the builder stops and asks: the Mac file
is not published untested on the builder's own word.

`qualification.yml` already runs on a `v*` tag. It tests the appliance and the unikernel,
which the release does not carry, so publishing does not wait for it.

**Order.** The build starts now, on the interim pins. Once m3-relay-unikernel has merged:

1. Jeff pushes the specification tags, one to a push, the harness's first:
   `conformance`, then `relay-claim`, `relay-guest-api`, `collector-outputs`,
   `collector-inputs`, `bootstrap-config` and `relay-release-forms`. The builder gives the
   exact names and commit when it asks for them.
2. The item's last commit moves the pins to those tags and removes `INTERIM`'s commits.
3. Its pull request merges, and Jeff pushes `v0.1.0-dev.2` at that merge.

## What a user sees

- A GitHub pre-release `v0.1.0-dev.2` with four files: the three binaries and
  `relay-release.json`. Its notes give the commit, the specifications it implements and
  how to verify a file against the manifest. The base location (FORM-1) is
  `https://github.com/buildwarden/buildwarden-relay/releases/download/<tag>/`.
- The relay's start line: `relay 0.1.0-dev.2 started: ...`, or `relay dev started: ...`
  for a build that is not a release. Today it says `0.0.0`.
- `cargo xtask release manifest <dir>` and `cargo xtask release check <dir>`, for an
  operator who publishes their own build.
- CONTRIBUTING.md gains "Releasing"; README.md says where releases are.

## Defaults and fallbacks

- `RELAY_VERSION` unset: the version is `dev`.
- No other. A platform that fails to build or test fails the release; there is no
  partial one.

## Security

The relay's own boundary is unchanged. What is new is a workflow that can publish: a
pull request can never reach the publish job, which runs only on a tag; the write token
is in one job that runs no repository code; the build restores no cache a pull request or trunk wrote. The
digests are information, not a trust root (GLOBAL-12, FORM-5).

Whoever can push a tag can publish. No tag can be moved or deleted, and only a `vX.Y.Z`
is reserved: the ruleset leaves `-dev.N` and `-rc.N` open to anyone with write access,
since the old loop pushed them. The loop's rule, not GitHub, keeps agents from making
one. This item changes no ruleset.

## Tests

- xtask unit tests: the manifest from fixture binaries and pins; a tag of each accepted
  and refused form; an interim pin refused on a tag and written off one.
- The dry run on this item's pull request: the three builds, every suite on each, and the
  relay-release-forms suite on both Linux architectures.
- After the first tag: the relay-release-forms suite run against the published https URL,
  which is what a driver will read. No native host.
