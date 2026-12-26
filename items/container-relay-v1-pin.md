# The container driver runs relay release v1.0.0-dev.1 by default

## What and why

The container driver ran relay release v0.1.0-dev.2 by default, while every VM driver runs v1.0.0-dev.1. The
older one can lose the ledger's last records when a build ends and does not take `[relay]
trailing_download_timeout_seconds`. The default is now v1.0.0-dev.1, and the driver's guide and buildwarden's
configuration and CLI pages say so.

## Decided by Jeff

- 2026-12-26, in the project chat: "yes", to updating the container driver from relay v0.1.0-dev.2 to
  v1.0.0-dev.1 next, since the older release can miss the ledger's last records when a build ends and
  lacks his download timeout.

The new release also makes each build's CA key RSA 2048, where v0.1.0-dev.2 used ECDSA.

## Decided without Jeff

- Nothing but the pinned URL changes in the driver's code: the new release has the same entry
  (`binary:linux/native`) and takes the same container launch arguments. In container mode it still refuses no
  address, so the driver's own rules for the relay's namespace stand as they are.
- The guide's example image name is the one an amd64 host makes, as before: the hash of the driver's
  Containerfile and `relay_linux_amd64`, whose digest was checked against the release's manifest.
- The guide's sentence that no `ghcr.io/buildwarden/relay` image is supported is left to its own idea,
  `container-guide-relay-package-image`.
- `driver/relaysource`'s live test in buildwarden keeps v0.1.0-dev.2: it tests the kit's download, not the
  driver's default, and its Mac case needs the Mac binary, which v1.0.0-dev.1 does not have.

## What each native host runs

The change is the relay's default release alone, so runtime selection, the interruptions and the comparison with
the frozen copy are not reached.

- `macos-any`: its two commands, `make build` and `make test`, in the driver's repository; in buildwarden, whose
  change is two documentation pages, the commands of testing.md, "macOS".
- `macos-finch`, `container-any` and `linux-any` (docker and podman, each rootful and rootless), each runtime:
  - the relay's case 1 of the driver's AGENTS.md: two default builds with no relay kept, over HTTP and HTTPS and
    with an artifact; `relay.log` names 1.0.0-dev.1 and `warden inspect` finds every signature valid;
  - one build with `trailing_download_timeout_seconds = 30` whose script leaves a download of a few seconds
    running in the background: it passes, `relay.log` has `wait at completion: up to 30s`, and the ledger holds
    the download whole;
  - the same with `relay_source` naming v0.1.0-dev.2: it stops at the claim with the error of buildwarden's
    configuration page;
  - `make driver-conformance` with the host's flags.
  A host that is both `macos-finch` and `container-any` with the same finch runs these once.

## Merge order

buildwarden-driver-container first, then buildwarden, whose pages describe what the first changes.
