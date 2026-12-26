# The container driver runs relay release v1.0.0-dev.1 by default

## Decided by Jeff

- 2026-12-26, in the project chat: "yes", to updating the container driver from relay v0.1.0-dev.2 to
  v1.0.0-dev.1 next, since the older release can miss the ledger's last records when a build ends and
  lacks his download timeout.

## For the builder

- driver-statement moves this driver's kit pin past v0.7.0-dev.8, the first kit that sends the trailing
  download timeout, so this item comes after it and moves only the relay.
- The released binary's entry (`binary:linux/native`) is in the new release too. Check what changed for a
  container relay between the two releases: its CA has an RSA key, it ends its ledger stream after the
  last records, and it takes `trailing_download_timeout_seconds`.
- buildwarden's pages say that the container driver's default is an older release that lacks the timeout.

## Merge order

buildwarden-driver-container first, then buildwarden, whose pages describe what the first changes.
