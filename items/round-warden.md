# round-warden

## What and why

`warden` pinned its specifications at commits and at old pre-releases, from which no
release can be made. Every suite and the ledger's ten documents now name the tags
of the `-dev` round, no module replaces the harness, and the live tests run the
published relay `1.0.0-dev.2`. So `v0.7.0-dev.11` can be tagged at this item's
merge commit. What `warden` itself does is unchanged. The kit in `driver/`
refuses one thing more, below.

## Decided by Jeff

- q1 (2026-12-31 17:55 PT): "Released". Relay `v1.0.0-dev.2` is at buildwarden-relay
  `9119a6597ead132b93f4c8dab864f0e12cfa15bc`; he approved its tag on a card
  (2026-12-31 16:35 PT, "Approve both"). The live tests download that release. The 22
  specification tags are at buildwarden-specs
  `a19f3ca25d7d5d3fa65365b2c30ceefc7fe57bfd`; the pins name 19 of them: the harness, eight
  suites and the ledger's ten. The other three, the relay's shapes, are not pinned here.
- 2027-01-01 04:45 PT (card, "Approve warden's move to the new versions, and its tag v0.7.0-dev.11?", which named the
  refusal of relay releases before 1.0.0-dev.1): "Approve both".

## Decided without Jeff

- **The kit refuses the manifests of relay releases older than `1.0.0-dev.1`.** The
  kit embeds the manifest's schema of the pinned `relay-release-forms`, and since its
  `v0.1.0-dev.6` that has no mode `host`, which those releases name. The design does
  not say so; it follows from the pin, which `check-pins.sh` holds the schema to. It
  reaches a user with a driver built on this kit, from the drivers' `1.0.0-dev.2` on,
  whose `relay_source` is such a release. One binary of it still works. The guide
  says both, and a test holds the refusal.
- **The live tests on a Mac get their relay as one program.** They run the last
  relay with a program for macOS, of `0.1.0-dev.2`, whose manifest is now refused. They
  download that same file by itself, held to the digest the manifest states, so what
  they run and what they check is unchanged. Every host now downloads it, as
  CI has no Mac.
- **Two texts said what the old pins made true**, and are corrected: that the claim is
  ahead of the pinned `relay-claim` (the seams page), and that the other suites'
  harnesses are older than the role `client` (`conformance.sh`). No behaviour changes.
- **Left as they are:** `INTEGRATION_DRIVER` and the drivers' versions in the guide's
  examples are `round-proof`'s; what names the program branch is `program-land`'s.
