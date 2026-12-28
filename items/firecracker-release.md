# A tag releases the firecracker driver

## What and why

The firecracker driver had no release, so a registry had nothing to point to. A pushed tag now
publishes the driver's file, its registry entry and the licence texts, on the pattern of driver-release.
The file carries a Linux kernel and BusyBox, so the release links to their source and offers it in
writing for three years.
Brief: https://claude.ai/artifact/596G8AzWTJfKttwEDsS7SV.

## Decided by Jeff

- 2026-12-26 (card): the brief: driver-release's pattern, the relay's terms for the source, first tag
  `v1.0.0-dev.1`.
- From driver-release, and binding here too (2026-12-27): anyone with write access may push a pre-release
  tag, and `vX.Y.Z` is reserved by the repository's rule; utmps and skalibs come from Alpine's own copy,
  with no second source.

## Decided without Jeff

- One file, `linux/amd64`, the only host the driver runs on; so three files in a release, and no
  `tools/statement`: GitHub's machine runs the file and makes the entry from its `describe`.
- One job builds, checks and assembles, where qemu has two: there is one machine. It downloads the
  source first, so that a dead link stops it before the kernel is compiled.
- The kernel is not Alpine's: this repository compiles kernel.org's 6.1.191. Its source is that file,
  Firecracker's guest configuration, and our script and configuration, which the offer names at the
  release's tag. The first two are pinned by the SHA-256s `build-kernel.sh` already checks.
- `fetch-sources.sh` puts our script and configuration into the copy Jeff keeps, so that it is whole.
- The released kernel is compiled by the compiler of GitHub's Ubuntu 24.04, so it is not byte for byte
  one built elsewhere. AGENTS.md's new case 12 boots it.
- The guide says to put the driver beside `warden`, not anywhere on `PATH`: under `sudo` the `PATH` is
  another, and `warden` could run its old compiled-in copy. For the same reason the guide and the
  release notes give `sudo` the path, `sudo "$(command -v warden)" setup`: `install.sh` puts `warden`
  in `~/.local/bin`, where `sudo` does not look.
- The kit pin moves past driver-selection, whose `warden` refuses `--guest-os`: the driver's one refusal
  that named that flag now says `--guest`.
- `docs/installation.md` has one first-time setup, for a released driver and one built from source.
- The repository got the label `release`, as qemu's has.

## Needs Jeff

- After the merge: push the tag `v1.0.0-dev.1` on `program/componentization`.
- For each release: run `tools/firecracker-vm/fetch-sources.sh` and keep the copy for three years.
- Optional: GitHub's "immutable releases" setting on the repository.
