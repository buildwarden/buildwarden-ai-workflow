# One command on Jeff's Mac releases the vz driver

## What and why

The vz driver has no release, so a registry has nothing to point to, and GitHub's Mac runners are not
used. A pushed tag now makes a draft release on GitHub; `make release TAG=<tag>` on an Apple Silicon
Mac then builds and signs the driver, uploads it with its registry entry, and publishes.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV.

## Decided by Jeff

- 2026-12-26 (card): the brief: driver-release's pattern, built on his Mac, no notarizing, first tag
  `v1.0.0-dev.1`.
- From driver-release, and binding here too (2026-12-27): anyone with write access may push a
  pre-release tag, and `vX.Y.Z` is reserved by the repository's rule.

## Decided without Jeff

- The command builds a new clone of the tag from GitHub, not the Mac's checkout, so nothing uncommitted
  can be released. It also stops unless the file itself names the tag's commit, with nothing changed.
- It must be run from a checkout whose `release.sh` is the tag's own.
- To run it again after a failure is the same command: until its last step the release is a draft. A
  published release is refused, as in the other drivers.
- It publishes only when the draft has exactly three files and GitHub's digests are those of the files
  it checked.
- GitHub's Linux makes the licence texts and the notes, so the pull request's dry run tries these. The
  Mac's half has its own, `make release-dry-run`.
- The driver embeds no program under the GPL: its own code, `warden-io` and their modules are Apache,
  MIT and BSD, and the relay and macOS are downloaded. So qemu's source pins, offer and kept copy are
  left out: three files, not seven.
- The signature is ad hoc unless `CODESIGN_IDENTITY` names a certificate, as `make build` has it.
- The guide has the installation, in place of a new page, and tells this driver from the old copy that
  a `warden` built from source has beside it under the same name.
- Every command that builds, signs or checks the driver runs under `env -i` with `PATH`, `HOME`,
  `TMPDIR`, `CODESIGN_IDENTITY` and the proxies alone, not with known names unset: no setting of the
  shell's or of `make -i` changes the file or skips a check. So a `GOPATH` or `GOPROXY` of the shell's
  is not used either; `gh` keeps the shell's environment, for its login.
- The kit pin is buildwarden's trunk at 63ff63c1. Its `warden` has `--guest` in place of
  `--guest-os`; the guide says that this needs one later than v0.7.0-dev.9, with which the driver works.

## Native round, macos-vz

The whole suite, as the profile has no list for the host. No case needs Jeff but AGENTS.md's case 3,
image prepare with `sudo`, as always. New is case 14, a release's file, without `sudo`: `make
release-dry-run`, the file's checks, and a build with that file alone. What only the Mac shows: the cgo
build with `-trimpath` and a version, that its signature holds once renamed and copied, that the file
holds no path of the builder's, and `release.sh` under macOS's own shell and tools. Of these, that the
build under `env -i` finds Go, clang and the SDK, and signs: ad hoc, and with a certificate of the login
keychain where the Mac has one; and that `CC`, `GOFLAGS` and `make -i` do not reach it (case 14). Give `make release`
no tag that exists: it would publish. The upload and the publishing are first proved by the first
release; `make test` runs them against stand-ins.

## Needs Jeff

- After the merge: push the tag `v1.0.0-dev.1` on `program/componentization`, wait for its `release`
  run, then on the Mac, with the tag checked out, `make release TAG=v1.0.0-dev.1`. It needs `gh`
  signed in with write access.
