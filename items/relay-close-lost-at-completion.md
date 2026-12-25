# The close record lost when a build completes right after its last reply

## What and why

The ledger can lack the end of the last exchange a build received.

## What was seen

relay PR 24's CI, 2026-12-25, `conformance (ubuntu-24.04-arm)`, run 51692734646, job 159794876092:
relay-guest-api's case "an upstream the relay cannot reach is answered 502 ..." (GUEST-46, GUEST-49)
failed once against `relay-oci`: the ledger had no close for the last `502`, which the build had received.
The same case passed in the job's other targets. No other failure of it was seen in recent CI.

## Why, from reading the code (not reproduced on purpose)

- `own_reply` in relay-core's `proxy.rs` writes the reply to the build, then asks the writer for the
  close. `respond` does the same for a proxied response: the body first, then the close.
- `POST /exit` on another connection ends the ledger (`Writer::finish`). A close asked for after that
  is refused, so the ledger is finished and valid but lacks the status and body hash of what the
  build got last (GUEST-49).

## Decided by Jeff

- 2026-12-24: "Yes please fix that relay bug" (project chat), to be built next.
- 2026-12-24 (q1, and a card): a response still in progress when the build completes is cut off, by
  default: its close can no longer be recorded, so its end is not sent. Before, the build got all of
  it, unrecorded. A setting to wait for it is its own item, trailing-download-timeout, after this fix.

## Decided without Jeff

- The close is recorded before the response's last bytes are sent, not a completion that waits for the
  exchanges in progress: that needs a limit for a download that never ends, and could still lose a
  record at the limit. If the last bytes then fail to reach the build, the ledger says a little more
  than the build received, never less.
- `Exchange::end` is the one way a recorded response ends: it records the close, then sends the bytes
  that complete the response. An artifact's reply already came after its record, and is unchanged.
- A chunked response is held from its last chunk on until its trailers and final CRLF have come (f1):
  some clients, busybox wget among them, end at the last chunk. The chunk decoder itself leaves the
  last chunk until the body's end is whole, so a request's end goes upstream the same way.
- A response framed by the connection's close has no last byte to hold: its end is the close, which
  already came after the record. Its bytes are still sent as they arrive, so that a stream is not
  delayed, and if its close cannot be recorded the build sees the connection close as at a normal end.

## Merge order

- buildwarden-relay's PR stays a draft until minimal-vm-hyperv's round on windows-hyperv has passed:
  a merge into the trunk before then can force that round again.
