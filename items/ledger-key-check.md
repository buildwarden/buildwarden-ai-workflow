# Check the ledger's key against the claim

## What and why

The relay reports its ledger key when it is claimed, and warden never compares it with
the ledger it receives. The check closes that, and the documentation says what the
ledger's signature does and does not show.

Brief: https://claude.ai/artifact/SgPA8xpriQeNSY1w8YXGiX ("The ledger")

## Decided by Jeff

- 2026-12-27: the signature shows that the records happened in that order, not who made
  the ledger. The specification is a standard that trusted or audited providers attest
  with, by signing the whole ledger themselves.
- 2026-12-27: a ledger may be cut short by design, so that a long build, check and test
  run can drop what follows the artifacts that matter.
- 2026-12-27: the brief, including this check and closing `ledger-pq-signature`.
- 2026-12-27: the draft design, as written. On resume it is checked against the code as it
  is then; only what changed goes back to him.

## Decided without Jeff

- Priority 31, that of `ledger-pq-signature`, which it replaces.
- It does not take in `guide-for-infrastructure-providers`, still an idea; whichever is
  built second reads the other's text.

## From `ledger-pq-signature`

Dropped by Jeff, 2026-12-27, superseding his 2026-12-10 choice of a composite signature on
every record. Its survey of how readers assume Ed25519 is in this branch's history at 819f5941,
should a second scheme be wanted; the format already names its scheme.
