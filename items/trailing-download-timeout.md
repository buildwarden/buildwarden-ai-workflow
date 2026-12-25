# How long the relay waits for downloads when a build completes

## What and why

When a build completes, the relay cuts off every recorded response still being sent, because the
ledger has ended. An operator whose builds leave downloads running at the end cannot have the relay
let them finish and record them.

## Decided by Jeff

- 2026-12-24, in words: "I'd actually have it configurable where the default is to cut off, but it can
  be configured to allow it to finish. Maybe something like a "trailing download timeout seconds"
  where the default is 0, but it can be set to -1 for wait until all closed."
- 2026-12-24 (card): the fix relay-close-lost-at-completion merges first, with the cut-off default;
  this item adds the setting as described to him: `[relay] trailing_download_timeout_seconds` in
  warden.toml, carried in the claim, sent only when it is not 0.

## For the designer

- `build_timeout_seconds` in relay-claim is the nearest precedent for the field.
- With -1 and no `--timeout`, a download that never ends holds the build open. Jeff was told so; the
  guide must say it.
- What `/exit` answers while the relay waits: GUEST-21 has it reply once the ledger has ended, so the
  build's executor waits too. Check that nothing between gives up earlier.

## Decided without Jeff

- The claim field is `trailing_download_timeout_seconds`, the setting's name, in a new CLAIM-57; on
  the wire 0 means the same as absent, and the values run to a signed 64-bit integer's maximum, what
  TOML holds, so warden needs no bound of its own.
- "Recorded exchanges in progress" are every exchange whose open the ledger holds and whose close it
  does not, artifact uploads and served inputs included: the brief's approach names recorded
  exchanges, and one rule is simpler than a list.
- The wait ends as soon as nothing is in progress, not at the limit, and what is left at the limit is
  cut off exactly as the default cuts it off.
- The relay keeps heartbeating while it waits (COLLIN-30, GUEST-20 amended): the executor stops its
  heartbeats before `/exit`, and the kit fails a build after 30 s of silence, which would end any
  longer wait, and every -1, before the relay does.
- A relay that refuses the field gets an error naming the setting, as `[vm] upstream_allow`'s does,
  and no second claim without it: the general "reinstall warden" fix is wrong for the Go relay, which
  never takes the field.
- Each build and `warden doctor` print one line when the key is not 0, as `[vm] upstream_allow`
  does; the relay logs the wait at the claim and at the completion.
- No `cmd/collector` flag and no driver-contract change: the field is the orchestrator's, and the
  brief names warden.toml only.

## Merge order

1. buildwarden/buildwarden-specs
2. buildwarden/buildwarden-relay
3. buildwarden/buildwarden
