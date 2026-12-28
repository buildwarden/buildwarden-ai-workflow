# A tag releases the vz driver by itself, on a GitHub Mac runner

## What and why

A tag made a draft release, and Jeff ran `make release` on his Mac to build, sign, upload and publish the
driver. Now the tag is enough, from the release after `v1.0.0-dev.1`: the `release` workflow does it all, with
its build on GitHub's Apple silicon Mac, as the other drivers' releases do on their own platforms.

## Decided by Jeff

- 2026-12-28: a Mac runner explicitly just for the release is fine for now. The release workflow alone uses it,
  its dry run included; CI and tests stay off GitHub's Macs.
- 2026-12-28 (the brief): unchanged are the files a release holds, the checks before publishing, and ad hoc
  signing unless a certificate is configured; GitHub is given no certificate.
- From driver-release, binding here too (2026-12-27): anyone with write access may push a pre-release tag, and
  `vX.Y.Z` is reserved by the repository's rule.
- Final design review approved (card, 2026-12-28): a pre-release tag alone releases the driver from a GitHub Mac runner, `make release` goes, and the three lost release tests come back.

## Decided without Jeff

- One way to release: `make release`, `make release-dry-run` and `tools/release/release.sh` go. A second way
  would give a second file for the same version, and the workflow's build is `make build`, which any Mac runs.
  The dry run is the workflow's, on a pull request labelled `release`.
- The runner is `macos-26`: Apple silicon, macOS 26.7.3, Xcode 26.6 with the macOS 26.5 SDK today
  (`actions/runner-images`). It names the macOS, where `macos-latest` moves by itself; `xcode-27` comes with
  beta SDKs. GitHub updates what is on it, so each run prints it.
- The file now says that it is for macOS 13 or later, as the notes and README already did, and a release stops
  if it does not. Nothing set this before: `v1.0.0-dev.1` states macOS 27.2, the version of the Mac that built
  it. `make build` sets it, so every build of the driver has it. No run on macOS 13 is claimed.
- So the bytes differ from what `make release` gave: the SDK is 26.5, not 27.2, and the oldest macOS 13.0, not
  27.2. Alike are Go 1.26.3, Go's flags, the ad hoc signature, the entitlement and the statement; the licence
  texts are the same file as `v1.0.0-dev.1`'s.
- Each check of `release.sh` is a step of the workflow, GitHub's digests before publishing included. Its
  `env -i` is not kept: it kept a person's shell out of the build, and no shell of a person's is there. For
  the same reason case 14 of `macos-vz` no longer tries `CC`, `GOFLAGS`, `make -i`, `CODESIGN_IDENTITY` and
  `make release TAG=v0.0.0`.
- `tools/release/release_test.go` keeps its cases, but now runs the workflow's own steps, taken from the file,
  with stand-ins. The cases that went have nothing left to test: another Mac or commit's script, the shell's
  settings, a missing or second draft (the run makes its own), a tag GitHub has not. A refused
  tag, a failed `make test-assets` and a failed static tier are tested as before: each stops the release. A
  new test holds that no other job uses a Mac.
- The build job can only read, runs this repository's code and has no secret. The publish job alone can write;
  it runs on Linux, on a tag only, and runs nothing of the repository.
- A failed run is run again with "Re-run failed jobs": it replaces a draft and refuses a published release.

## Native round, macos-vz

The whole suite, as the profile has no list for the host and the `Makefile` changes the build. Case 3 alone
needs Jeff, for `sudo`, as always; all else can run unattended. What this change can reach:

- Case 1: `make build` with the oldest macOS stated, its signature, and no new warning of clang's or the linker's.
- Cases 2 to 13: real builds with a driver built so. The oldest macOS a file states can change how clang and
  the linker make it.
- Case 14, rewritten, runs only when the pull request has the label `release`, as in the qemu and hyperv
  drivers; it ran in every round before. Without the label, cases 1 and 13 still hold the signature, the
  entitlement and the one file alone in a build. No case then looks at the oldest macOS stated, which each
  release checks itself, or for the builder's paths in the file. It takes the dry run's file at the pushed head, from the artifact `release`. GitHub's Mac cannot
  start a VM, so this is the only proof that a driver built there, with the older SDK, boots a real build. It
  needs `gh` signed in, and no `sudo`.

The upload and the publishing are first proved by the next release's tag; `make test` on Linux runs their steps
with stand-ins.

## Needs Jeff

- After the merge, for the next release: push its tag, `v1.0.0-dev.2`, on `program/componentization`. Nothing
  else is run by hand.
