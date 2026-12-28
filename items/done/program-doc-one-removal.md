# The program document removes the old drivers and the Go relay in one item

## What and why

K3b becomes one item, `old-drivers-removal`, which takes the Go relay with it, in place of one step per
driver and a later step for the relay. PR 37 amends docs/program/componentization.md to say so.

## Decided by Jeff

- 2026-12-28: one item for every old driver and the Go relay, the executor fetching the Java truststore
  from the relay (his words are in old-drivers-removal's note).
- 2026-12-28 12:35 PT, on a card for PR 37: "Approve it, as a fix". The card said the ledger format's
  move becomes its own item; it is now `ledger-specs-move`.

## Decided without Jeff

- Waves 7 and 8 become one wave.
- The relay's rules but RELAY-05 move to buildwarden-relay in old-drivers-removal.
