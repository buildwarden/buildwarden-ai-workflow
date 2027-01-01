# round-qemu

## What and why

The separate QEMU driver was built on a commit of `warden` and ran the relay of the
first pre-release. It is now built on the release `v0.7.0-dev.11`, and a build runs
relay `v1.0.0-dev.2` unless another is named. So the driver's `v1.0.0-dev.2` can be
tagged at this item's merge commit. No flag, key or exit code changes.

## Decided by Jeff

- q1 (2027-01-01 06:26 PT): "Released". `warden` `v0.7.0-dev.11` is at buildwarden
  `0eb38684c79a2889260d8792d2af1798e3d34b3b`; he approved its tag on a card (2027-01-01
  04:45 PT, "Approve both"). `go.mod` names that release, and Go resolves it to that commit.
- 2027-01-01 10:38 PT (card, "Approve the five separate drivers' move to the new versions, and their tags?"):
  "Approve all, with the tags".

## Decided without Jeff

- **Relay releases older than `1.0.0-dev.1` are refused in every build**, at their
  manifest. That comes with the pinned kit (`round-warden`'s note). The guide said that only
  a build with `trailing_download_timeout_seconds` stops, at the claim; it now says this.
- **The guides and the release's notes name the versions they need outright**, now that
  they are released: `warden` `v0.7.0-dev.10`, and for an image by name `v0.7.0-dev.11`
  with this driver at `v1.0.0-dev.2`. The guide named only `warden` for that. Until the
  tag, `v1.0.0-dev.2` in them names a release that is not there yet.
- **The test that refuses the kit's guest file lookups still names `Find` and `Bundled`**,
  which the kit no longer has, so that one that comes back is not used unseen. Its
  comment says so. Nothing it checks changed.
- **Left as they are:** what names the program branch, which is `program-land`'s, and
  `1.0.0-dev.1` in the tests of `describe`, where it is any version.

## Seen here

- On this Linux machine, without KVM: a direct-boot build passed with `warden`
  `v0.7.0-dev.11`, one with `v0.7.0-dev.10`, and one with relay `v1.0.0-dev.1` named in
  `relay_source`. Relays `v0.1.0-dev.2` and `v0.1.0-dev.3` were refused before any VM.
- `TestGenerateWindowsSeedFAT` fails on this machine when `mtools` is on `PATH`. The branch
  does not touch it or the code it tests, and the trunk fails it here too. The gates
  ran without `mtools`.
