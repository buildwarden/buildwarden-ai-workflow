# round-firecracker

## What and why

The Firecracker driver pinned its kit at a commit and ran the relay `1.0.0-dev.1`. It now pins `warden`
`v0.7.0-dev.11` and runs the relay `1.0.0-dev.2` unless told otherwise, so that the driver's `v1.0.0-dev.2` can be
tagged at this item's merge commit. CI boots its VMs under the released `warden` `0.7.0-dev.11`. The guide, the
installation page and the release's notes follow. No code of the driver changes but the relay's address.

## Decided by Jeff

- q1 (2027-01-01 06:26 PT): "Released". `warden` `v0.7.0-dev.11` is at buildwarden
  `0eb38684c79a2889260d8792d2af1798e3d34b3b`; he approved its tag on a card (2027-01-01 04:45 PT, "Approve both").
  The relay's `v1.0.0-dev.2` is at buildwarden-relay `9119a6597ead132b93f4c8dab864f0e12cfa15bc`.
- 2027-01-01 10:38 PT (card, "Approve the five separate drivers' move to the new versions, and their tags?"):
  "Approve all, with the tags".

## Decided without Jeff

- **The guide says that a relay release older than `v1.0.0-dev.1` is refused.** It follows from the kit
  (`round-warden`): such a release's manifest names the mode `host`. Tried with the published `v0.1.0-dev.3`, which the
  driver took before. This driver runs no single binary, so nothing of such a release works with it.
- **CI's `vm-build` runs `warden` `0.7.0-dev.11`.** The design does not name that pin; it asks for released pins. The
  comment there no longer speaks of an old copy in `warden`, which that version has not. So no CI job runs
  `v0.7.0-dev.10` any more.
- **The documents still take `warden` `v0.7.0-dev.10`**, the oldest that accepts the driver, with its way to the
  registry and its warning of the old driver inside it. They name `v0.7.0-dev.11` as the first that downloads the driver.
- **`docs/releasing.md` shows the tag `v1.0.0-dev.2` in its example**, to be copied as it is.
- **Two comments said what is gone**, that buildwarden has a frozen copy of the driver, and are corrected. The
  test that forbids the kit's file lookups keeps all its names, two of which the kit no longer has.
- **Left as they are:** what names the program branch is `program-land`'s.
