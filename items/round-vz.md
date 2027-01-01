# round-vz

## What and why

The driver pinned its kit at a commit and ran an old relay. It is now built on `warden`
`v0.7.0-dev.11` and runs the relay `1.0.0-dev.2` by default, so that `v1.0.0-dev.2` can be
tagged at this item's merge commit. The driver's own code is unchanged but for the
relay's address and two comments.

## Decided by Jeff

- q1 (2027-01-01 06:26 PT): "Released". `warden` `v0.7.0-dev.11` is at buildwarden
  `0eb38684c79a2889260d8792d2af1798e3d34b3b`; he approved its tag on a card (2027-01-01
  04:45 PT, "Approve both"). `go.mod` pins that tag, and the default relay is
  `v1.0.0-dev.2`, at buildwarden-relay `9119a6597ead132b93f4c8dab864f0e12cfa15bc`.
- 2027-01-01 10:38 PT (card, "Approve the five separate drivers' move to the new versions, and their tags?"):
  "Approve all, with the tags".

## What the new versions bring to a user of this driver

- `relay_source` takes no release of the relay older than `1.0.0-dev.1`, whose manifest the
  new kit refuses. The guide says so. Jeff approved that refusal with warden's tag.
- `image prepare` installs the new `warden-io`, which stops a build in which macOS does not trust
  the relay's certificate. So an image prepared by this driver does not work with driver
  `1.0.0-dev.1`, which does not make it trusted. The guide says so; the other way round works.

## Decided without Jeff

- **The release's notes no longer speak of an old copy** of the driver beside a `warden`
  built from source: `v0.7.0-dev.11` has none. They still describe the install by hand
  alone: the rest is the idea `driver-release-notes-warden-installs`.
- **Native case 5 runs the suite from this repository.** It said to use a checkout of
  buildwarden until the kit pin has DRV-92, which it now has. Case 13 uses this tree's
  `warden-io` for the same reason. What each checks is unchanged.
- **`describe` still prints `containerfile`**, which the contract dropped: `warden`
  `v0.7.0-dev.9`, which the guide allows, refuses a driver without it. A comment says so.
- **Left to `program-land`:** `docs/releasing.md` says a pre-release's tag is on the program
  branch. The new `driver-release` also accepts one on `main`, and the page changes at the landing.

## Before the tag

- The tag's check, `driver-release check-tag`, at the new pin accepts the tag
  `v1.0.0-dev.1` of this repository, run by hand. The commit tagged must be on the program
  branch, which the merge commit is.
- The dry run of this pull request (label `release`) runs the whole build job on GitHub's Mac.
- The `publish` job has never run in its present form on a tag: `1.0.0-dev.1` was released
  before the build moved to GitHub's Mac. Its steps are tested with stand-ins. A failure there
  publishes nothing, and "Re-run failed jobs" replaces the draft.
