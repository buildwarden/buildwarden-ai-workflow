# The relay VM images move to a repository of their own

## What and why

Jeff, 2026-12-24: a kernel fix should not need a release of the relay's own software, so
the images may belong in their own repository. For down the line, not part of the drivers'
moves.

## Known so far

- Claude's view, asked for by him: later is fine. The shape `linux-vm/v1` does not say who
  publishes it. An image repository's release would carry the relay binary it embeds, so
  FORM-6 (at least one binary) holds and drivers read it as they do now. What changes for a
  driver is its default `relay_source`.
- A driver pins its default release, so a new image reaches users only with a new driver
  release or their own `relay_source`. Settle that here: five drivers would follow each
  kernel fix.
- The move takes `appliance/`, its `pins.toml` tables, the update workflows, the image's
  release job and the source offer.
