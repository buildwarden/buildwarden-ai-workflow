# The close record lost when a build completes right after its last reply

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

## For the scoping

A completion could wait for the exchanges whose response is being sent, within a limit. For the
relay's own replies the close could also be recorded before the last write. Found by the thread
that builds relay-shape-linux-vm; it is not from that item's change.
