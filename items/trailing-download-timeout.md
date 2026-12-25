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
